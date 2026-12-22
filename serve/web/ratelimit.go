package web

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/opendroid/the-gpl/clients"
)

// Tutor limits. Only model calls (cache misses) are limited: cache hits cost
// nothing and are always served.
//
// The per-minute limits below live in each instance's memory, and Cloud Run may
// run several instances (maxScale is 20), so they smooth traffic rather than
// bound it. dailyModelCalls is the hard ceiling on spend: it is counted in
// Firestore across all instances (see clients.NewDailyBudget).
const (
	// dailyModelCalls caps model calls per UTC day across all instances.
	dailyModelCalls = 500

	// maxQuestionRunes caps the length of a tutor question.
	maxQuestionRunes = 500

	// clientEvery and clientBurst bound model calls per client: a burst of 5,
	// then one every 12 seconds (5 a minute sustained).
	clientEvery = 12 * time.Second
	clientBurst = 5

	// globalEvery and globalBurst bound model calls across all clients of one
	// instance: a burst of 20, then one every 3 seconds (20 a minute sustained).
	globalEvery = 3 * time.Second
	globalBurst = 20

	// clientIdleTTL is how long an idle client's limiter is kept, and
	// maxTrackedClients bounds the map that holds them.
	clientIdleTTL     = 10 * time.Minute
	maxTrackedClients = 10000
)

// Search limits, for /search requests that carry a query (the bare form is
// free). Searches cost nothing, but each one is a request to Wikipedia, so these
// keep the site from being used to flood it. Like the tutor's per-minute limits,
// they live in each instance's memory.
const (
	// searchClientEvery and searchClientBurst bound searches per client: a
	// burst of 10, then one every 6 seconds (10 a minute sustained).
	searchClientEvery = 6 * time.Second
	searchClientBurst = 10

	// searchGlobalEvery and searchGlobalBurst bound searches across all
	// clients of one instance: a burst of 20, then one a second.
	searchGlobalEvery = time.Second
	searchGlobalBurst = 20
)

// Errors returned by limitedAsker when it refuses a model call.
var (
	errRateLimited = errors.New("tutor: rate limit exceeded")
	errDailyCap    = errors.New("tutor: daily model-call budget spent")
)

// clientKey is the context key under which askHandler stores the client id.
type clientKey struct{}

// withClient returns ctx carrying the client id used for per-client limits.
func withClient(ctx context.Context, client string) context.Context {
	return context.WithValue(ctx, clientKey{}, client)
}

// clientFrom returns the client id stored by withClient, or "" if none.
func clientFrom(ctx context.Context) string {
	s, _ := ctx.Value(clientKey{}).(string)
	return s
}

// clientIP returns the client id for r: the right-most X-Forwarded-For entry
// when present, else the host part of RemoteAddr.
//
// On the-gpl.com (a Cloud Run domain mapping, no load balancer) Google's front
// end keeps whatever X-Forwarded-For the client sent and appends exactly one
// entry, the address it saw: a client sending "1.2.3.4" arrives as
// "1.2.3.4,<real ip>". The right-most entry therefore cannot be spoofed. This
// was checked against the live site on 2026-12-21 through the /post header
// echo. If a load balancer is ever put in front, it appends hops of its own and
// this must change.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		entries := strings.Split(xff, ",")
		for i := len(entries) - 1; i >= 0; i-- {
			if ip := strings.TrimSpace(entries[i]); ip != "" {
				return ip
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// clientLimiter is one client's token bucket and when it was last used.
type clientLimiter struct {
	lim  *rate.Limiter
	seen time.Time
}

// callLimiter decides whether a call to an upstream service (the model, or
// Wikipedia's search) may proceed, enforcing both a per-client and a global
// token bucket. Safe for concurrent use.
type callLimiter struct {
	mu          sync.Mutex
	global      *rate.Limiter
	clientEvery time.Duration
	clientBurst int
	clients     map[string]*clientLimiter
	lastSweep   time.Time
	now         func() time.Time // replaced in tests
}

// newCallLimiter returns a callLimiter that allows each client a burst of
// clientBurst calls, then one every clientEvery, and all clients together a
// burst of globalBurst, then one every globalEvery.
func newCallLimiter(clientEvery time.Duration, clientBurst int, globalEvery time.Duration, globalBurst int) *callLimiter {
	return &callLimiter{
		global:      rate.NewLimiter(rate.Every(globalEvery), globalBurst),
		clientEvery: clientEvery,
		clientBurst: clientBurst,
		clients:     make(map[string]*clientLimiter),
		now:         time.Now,
	}
}

// newModelLimiter returns a callLimiter with the tutor's limits.
func newModelLimiter() *callLimiter {
	return newCallLimiter(clientEvery, clientBurst, globalEvery, globalBurst)
}

// newSearchLimiter returns a callLimiter with the search limits.
func newSearchLimiter() *callLimiter {
	return newCallLimiter(searchClientEvery, searchClientBurst, searchGlobalEvery, searchGlobalBurst)
}

// allow reports whether client may make one call now. A call counts
// against both limits only when both allow it, so a global refusal does not
// use up the client's allowance.
func (m *callLimiter) allow(client string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := m.now()
	m.sweep(now)
	c, ok := m.clients[client]
	if !ok {
		c = &clientLimiter{lim: rate.NewLimiter(rate.Every(m.clientEvery), m.clientBurst)}
		m.clients[client] = c
	}
	c.seen = now

	cr := c.lim.ReserveN(now, 1)
	if !cr.OK() || cr.DelayFrom(now) > 0 {
		cr.CancelAt(now)
		return false
	}
	gr := m.global.ReserveN(now, 1)
	if !gr.OK() || gr.DelayFrom(now) > 0 {
		gr.CancelAt(now)
		cr.CancelAt(now)
		return false
	}
	return true
}

// sweep drops clients idle for longer than clientIdleTTL, at most once a minute
// or whenever the map is full. If the map is still full afterwards (many active
// clients at once), it is reset: per-client fairness is lost for a while, but
// memory stays bounded and the global limit still caps spend.
// The caller must hold m.mu.
func (m *callLimiter) sweep(now time.Time) {
	if len(m.clients) < maxTrackedClients && now.Sub(m.lastSweep) < time.Minute {
		return
	}
	m.lastSweep = now
	for k, c := range m.clients {
		if now.Sub(c.seen) > clientIdleTTL {
			delete(m.clients, k)
		}
	}
	if len(m.clients) >= maxTrackedClients {
		m.clients = make(map[string]*clientLimiter)
	}
}

// limitedAsker is a clients.Asker that applies callLimiter and the daily
// budget before forwarding to inner. It sits between CachingAsker and the
// model, so cache hits never reach it and are never limited.
type limitedAsker struct {
	inner  clients.Asker
	lim    *callLimiter
	budget clients.DailyBudget
}

// Ask forwards to inner if the client in ctx is within its rate limits and
// today's budget has a call left. It returns errRateLimited or errDailyCap
// otherwise. The budget is checked last, so a call refused by a rate limit
// does not use it up.
func (a *limitedAsker) Ask(ctx context.Context, question, chapterContext string) (string, error) {
	if !a.lim.allow(clientFrom(ctx)) {
		return "", errRateLimited
	}
	ok, err := a.budget.Take(ctx)
	if err != nil {
		return "", fmt.Errorf("tutor budget: %w", err)
	}
	if !ok {
		return "", errDailyCap
	}
	return a.inner.Ask(ctx, question, chapterContext)
}

// limitSearches applies lim to next, the /search handler. Only a request with
// a query counts: showing the bare form makes no call to Wikipedia. A refused
// search gets 429 with Retry-After.
func limitSearches(lim *callLimiter, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.TrimSpace(r.FormValue("q")) != "" && !lim.allow(clientIP(r)) {
			slog.Warn("search: rate-limited")
			w.Header().Set("Retry-After", strconv.Itoa(int(searchClientEvery/time.Second)))
			http.Error(w, "Too many searches. Try again in a few seconds.", http.StatusTooManyRequests)
			return
		}
		next(w, r)
	}
}
