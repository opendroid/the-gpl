package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// The Go Playground runs the drills on the chapter pages when a reader presses
// Run. Its About text welcomes other sites, and asks them to contact the Go team
// first and to send a User-Agent that identifies them. A browser can't set its
// User-Agent, so the page sends the program to the-gpl.com and the server calls
// the Playground with ours. The program runs on the Playground, never on our
// servers.

const (
	// PlayMaxBytes caps the program text sent to the Playground.
	PlayMaxBytes = 16 << 10

	// playCompileURL is the Playground's endpoint that builds and runs a
	// program. It allows other origins and caches results itself.
	playCompileURL = "https://play.golang.org/compile"

	// playMaxReply caps how much of the Playground's reply is read.
	playMaxReply = 1 << 20
)

// PlayEvent is one piece of a program's output, in the order it was written.
type PlayEvent struct {
	Message string
	Kind    string        // "stdout" or "stderr"
	Delay   time.Duration // in the program's time, which the Playground fakes
}

// PlayResult is what the Playground reports for one run.
type PlayResult struct {
	// Errors holds build errors, or a timeout message. It is empty when the
	// program built and ran to the end.
	Errors string
	Events []PlayEvent
	Status int // the program's exit status
}

// Output returns the program's output, stdout and stderr in the order written.
func (r PlayResult) Output() string {
	var b strings.Builder
	for _, e := range r.Events {
		b.WriteString(e.Message)
	}
	return b.String()
}

// GoPlayground runs Go programs on the Go Playground.
//
//go:generate go tool mockgen -destination=../mocks/clients/mock_playground.go -package=mocks -source=playground.go GoPlayground
type GoPlayground interface {
	// Run builds and runs src, a main package or a txtar archive of files
	// (see PlaySource), and returns what the program printed.
	Run(ctx context.Context, src string) (PlayResult, error)
}

// NewPlayground returns a GoPlayground that calls the Go Playground.
func NewPlayground() GoPlayground {
	return newPlayground(&http.Client{}, playCompileURL)
}

// newPlayground returns a client that posts to endpoint; tests pass a local
// server's.
func newPlayground(client *http.Client, endpoint string) *playground {
	return &playground{client: client, endpoint: endpoint}
}

// playground is the GoPlayground behind NewPlayground.
type playground struct {
	client   *http.Client
	endpoint string
}

// playRequest is the body /compile reads.
type playRequest struct {
	Body    string
	WithVet bool
}

// playReply is the part of /compile's reply that Run uses.
type playReply struct {
	Errors string
	Events []PlayEvent
	Status int
}

// Run implements GoPlayground. The request is made with ctx, so its deadline
// stops a slow build or run.
func (p *playground) Run(ctx context.Context, src string) (PlayResult, error) {
	if len(src) > PlayMaxBytes+playSourceOverhead {
		return PlayResult{}, fmt.Errorf("playground: program is %d bytes, over the limit", len(src))
	}
	body, err := json.Marshal(playRequest{Body: src})
	if err != nil {
		return PlayResult{}, fmt.Errorf("playground: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, bytes.NewReader(body))
	if err != nil {
		return PlayResult{}, fmt.Errorf("playground: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", siteUserAgent)

	resp, err := p.client.Do(req)
	if err != nil {
		return PlayResult{}, playErr(ctx, err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, playMaxReply+1))
	if err != nil {
		return PlayResult{}, playErr(ctx, fmt.Errorf("reading the reply: %w", err))
	}
	if resp.StatusCode != http.StatusOK {
		return PlayResult{}, fmt.Errorf("playground: %s", resp.Status)
	}
	if len(data) > playMaxReply {
		return PlayResult{}, errors.New("playground: the reply is too long")
	}
	var r playReply
	if err := json.Unmarshal(data, &r); err != nil {
		return PlayResult{}, fmt.Errorf("playground: decoding the reply: %w", err)
	}
	return PlayResult(r), nil
}

// playErr reports ctx's error when ctx is done, since a cancelled request
// surfaces as a transport error that hides the cause.
func playErr(ctx context.Context, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return fmt.Errorf("playground: %w", ctxErr)
	}
	return fmt.Errorf("playground: %w", err)
}

// playSourceOverhead is the most PlaySource adds to a program.
const playSourceOverhead = 64

// PlaySource returns what to send the Playground to run code with the given go
// line in its go.mod, such as "1.21". With no go line the Playground writes a
// go.mod of its own, and the program gets the semantics of the Go it runs.
// Otherwise it is a txtar archive, the Playground's form for several files: the
// program first, then the go.mod.
func PlaySource(code, goLine string) string {
	if goLine == "" {
		return code
	}
	if !strings.HasSuffix(code, "\n") {
		code += "\n"
	}
	return code + "-- go.mod --\nmodule play\n\ngo " + goLine + "\n"
}
