package web

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/opendroid/the-gpl/clients"
	"github.com/opendroid/the-gpl/drills"
)

// Drill runs. A chapter page's Run button posts the drill, as the reader left
// it, to playRunPath; the server sends it to the Go Playground through the
// Gateway and returns what it printed. The program runs on the Playground,
// never on our servers. Results are cached per instance, so an unchanged drill
// seldom reaches the Playground twice, and only calls that do reach it count
// against the limits below.
const (
	// playRunPath is the endpoint the Run buttons post to.
	playRunPath = "/play/run"

	// dailyPlayRuns caps calls to the Playground per UTC day across all
	// instances, counted in Firestore (see clients.NewPlayBudget). When that
	// count can't be read or updated, runs are refused, not counted per
	// instance.
	dailyPlayRuns = 1000

	// playBudgetTimeout bounds the Firestore call that counts a run, so a
	// database that hangs refuses the run quickly instead of holding it.
	playBudgetTimeout = 5 * time.Second

	// playClientEvery and playClientBurst bound runs per client: a burst of
	// 10, then one every 6 seconds (10 a minute sustained).
	playClientEvery = 6 * time.Second
	playClientBurst = 10

	// playGlobalEvery and playGlobalBurst bound runs across all clients of
	// one instance: a burst of 20, then one a second.
	playGlobalEvery = time.Second
	playGlobalBurst = 20

	// playRunTimeout bounds one call. The Playground allows 10 seconds to
	// build and 5 to run.
	playRunTimeout = 20 * time.Second

	// maxPlayRequest caps the request body. JSON escaping can make a program
	// of clients.PlayMaxBytes several times longer.
	maxPlayRequest = 4 * clients.PlayMaxBytes

	// playCacheSize bounds the per-instance cache of results.
	playCacheSize = 512
)

// Runner runs a program on the Go Playground. *clients.Gateway satisfies it.
type Runner interface {
	Run(ctx context.Context, src string) (clients.PlayResult, error)
}

// playRunRequest is the body a Run button posts.
type playRunRequest struct {
	Code string `json:"code"`
	Go   string `json:"go"` // the go line for go.mod, such as "1.21"; "" for the Playground's own Go
}

// playRunOutput is a stretch of output written to one stream.
type playRunOutput struct {
	Text string `json:"text"`
	Kind string `json:"kind"` // "stdout" or "stderr"
}

// playRunResponse is what playRunPath returns.
type playRunResponse struct {
	Errors string          `json:"errors,omitempty"` // build errors or a timeout, from the Playground
	Output []playRunOutput `json:"output,omitempty"`
	Status int             `json:"status"` // the program's exit status
	Cached bool            `json:"cached"`
	Error  string          `json:"error,omitempty"` // why the site could not run it
}

// playRun serves playRunPath.
type playRun struct {
	runner  Runner
	lim     *callLimiter
	budget  func() clients.DailyBudget // built on first use; it may probe Firestore
	goLines func() map[string]bool     // the go lines a reader may pick
	cache   *playCache
	now     func() time.Time
}

// newPlayRun returns the handler for playRunPath. The go lines a reader may
// pick are the older ones the drills compare against; "" is always allowed.
func newPlayRun(runner Runner, lim *callLimiter, budget func() clients.DailyBudget) *playRun {
	return &playRun{
		runner:  runner,
		lim:     lim,
		budget:  budget,
		goLines: drillGoLines,
		cache:   newPlayCache(playCacheSize),
		now:     time.Now,
	}
}

// newPlayLimiter returns a callLimiter with the drill-run limits.
func newPlayLimiter() *callLimiter {
	return newCallLimiter(playClientEvery, playClientBurst, playGlobalEvery, playGlobalBurst)
}

// playBudget returns the shared daily budget for drill runs, creating it on
// first call, so neither the CLI nor a server that serves no run ever probes
// Firestore for it.
var playBudget = sync.OnceValue(func() clients.DailyBudget {
	b, backend := clients.NewPlayBudget(context.Background(), dailyPlayRuns)
	slog.Info("playRun: budget initialised", "backend", backend, "dailyPlayRuns", dailyPlayRuns)
	return b
})

// drillGoLines returns the older go lines the drills are checked under, such
// as "1.21". A reader running a drill may pick one of them, or "" for latest.
var drillGoLines = sync.OnceValue(func() map[string]bool {
	lines := map[string]bool{"": true}
	ds, err := drills.Load()
	if err != nil {
		slog.Error("playRun: drills", "err", err)
		return lines
	}
	for _, d := range ds {
		for _, v := range d.Older {
			lines[v] = true
		}
	}
	return lines
})

// ServeHTTP runs one program. Requests must be same-origin JSON posts from a
// page on this site; anything else is refused before the Playground is called.
func (p *playRun) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writePlayError(w, http.StatusMethodNotAllowed, "Use POST.")
		return
	}
	if !sameOrigin(r) {
		writePlayError(w, http.StatusForbidden, "Runs are only for this site's pages.")
		return
	}
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		writePlayError(w, http.StatusUnsupportedMediaType, "Send JSON.")
		return
	}

	tooLong := "The program is too long to run here: keep it under " + strconv.Itoa(clients.PlayMaxBytes>>10) + " KB."
	var req playRunRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxPlayRequest)).Decode(&req); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			writePlayError(w, http.StatusRequestEntityTooLarge, tooLong)
			return
		}
		writePlayError(w, http.StatusBadRequest, "The request is not valid JSON.")
		return
	}
	switch {
	case strings.TrimSpace(req.Code) == "":
		writePlayError(w, http.StatusBadRequest, "There is no program to run.")
		return
	case len(req.Code) > clients.PlayMaxBytes:
		writePlayError(w, http.StatusRequestEntityTooLarge, tooLong)
		return
	case !p.goLines()[req.Go]:
		writePlayError(w, http.StatusBadRequest, "That Go version can't be picked here.")
		return
	}

	key := playCacheKey(req)
	if resp, ok := p.cache.get(key); ok {
		slog.Info("playRun: cache hit", "go", req.Go)
		resp.Cached = true
		_ = json.NewEncoder(w).Encode(resp)
		return
	}
	if !p.lim.allow(clientIP(r)) {
		slog.Warn("playRun: rate-limited")
		w.Header().Set("Retry-After", "60")
		writePlayError(w, http.StatusTooManyRequests, "Too many runs from here. Wait a minute, then try again.")
		return
	}
	bctx, bcancel := context.WithTimeout(r.Context(), playBudgetTimeout)
	ok, err := p.budget().Take(bctx)
	bcancel()
	if err != nil {
		slog.Error("playRun: budget unreachable, run refused", "err", err)
		writePlayError(w, http.StatusServiceUnavailable, "Runs are unavailable right now. Please try again later.")
		return
	}
	if !ok {
		slog.Warn("playRun: daily cap reached", "dailyPlayRuns", dailyPlayRuns)
		w.Header().Set("Retry-After", strconv.Itoa(secondsUntilUTCMidnight(p.now())))
		writePlayError(w, http.StatusTooManyRequests,
			"This site has used today's runs on the Go Playground. They open again at 00:00 UTC. The checked output is under Show the answer.")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), playRunTimeout)
	defer cancel()
	start := p.now()
	res, err := p.runner.Run(ctx, clients.PlaySource(req.Code, req.Go))
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		slog.Warn("playRun: playground timed out", "err", err)
		writePlayError(w, http.StatusGatewayTimeout, "The Go Playground did not answer in time. Please try again.")
		return
	case err != nil:
		slog.Error("playRun: playground error", "err", err)
		writePlayError(w, http.StatusBadGateway, "The Go Playground could not run the program right now. Please try again later.")
		return
	}
	slog.Info("playRun: ran", "go", req.Go, "bytes", len(req.Code), "built", res.Errors == "",
		"status", res.Status, "ms", p.now().Sub(start).Milliseconds())

	resp := playRunResponse{Errors: res.Errors, Output: mergeEvents(res.Events), Status: res.Status}
	// A timeout depends on how busy the Playground was, so it may not recur.
	if !strings.Contains(res.Errors, "timeout") {
		p.cache.put(key, resp)
	}
	_ = json.NewEncoder(w).Encode(resp)
}

// writePlayError writes status and a JSON error body for playRunPath.
func writePlayError(w http.ResponseWriter, status int, msg string) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(playRunResponse{Error: msg})
}

// sameOrigin reports whether r was sent by a page on the host it was sent to.
// Browsers send Origin with every POST, so a page on another site can't run
// programs through this one. It is not a lock against scripts, which can send
// any Origin; the rate limits and the daily cap are what bound them.
func sameOrigin(r *http.Request) bool {
	u, err := url.Parse(r.Header.Get("Origin"))
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" && u.Host == r.Host
}

// mergeEvents joins consecutive events written to the same stream. The
// Playground's delays are dropped: the page shows the output at once.
func mergeEvents(events []clients.PlayEvent) []playRunOutput {
	var out []playRunOutput
	for _, e := range events {
		if n := len(out); n > 0 && out[n-1].Kind == e.Kind {
			out[n-1].Text += e.Message
			continue
		}
		out = append(out, playRunOutput{Text: e.Message, Kind: e.Kind})
	}
	return out
}

// playCacheKey is the cache key for a run: the go line and the program.
func playCacheKey(req playRunRequest) string {
	sum := sha256.Sum256([]byte(req.Go + "\n" + req.Code))
	return hex.EncodeToString(sum[:])
}

// playCache holds recent results in memory, up to size of them. When it is full
// an arbitrary entry makes room: the drills' own programs are few, and they are
// what is run most.
type playCache struct {
	mu   sync.Mutex
	m    map[string]playRunResponse
	size int
}

// newPlayCache returns an empty cache that holds up to size results.
func newPlayCache(size int) *playCache {
	return &playCache{m: make(map[string]playRunResponse), size: size}
}

// get returns the result stored under key.
func (c *playCache) get(key string) (playRunResponse, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.m[key]
	return v, ok
}

// put stores v under key.
func (c *playCache) put(key string, v playRunResponse) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.m[key]; !ok && len(c.m) >= c.size {
		for k := range c.m {
			delete(c.m, k)
			break
		}
	}
	c.m[key] = v
}
