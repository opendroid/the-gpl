// Package search serves a web search with a deadline: the handler half of the
// pattern in the Go blog's "Go Concurrency Patterns: Context". The handler
// derives a deadline from the request's context and passes it to the search,
// which a Searcher such as *clients.Gateway runs against Wikipedia.
package search

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/opendroid/the-gpl/clients"
)

// Bounds on the "timeout" form value. Every search gets a deadline: the
// Wikipedia client has none of its own, so without one a stalled upstream
// would hold the handler forever.
const (
	defaultTimeout = 5 * time.Second
	maxTimeout     = 30 * time.Second
)

// PageTemplate is the search page's name among the site's templates.
const PageTemplate = "search.gohtml"

// resultsTemplate is the search page: the form and, after a search, its
// outcome. It uses the site's "head", "navflex" and "footer" templates, so
// AddTemplate parses it in among them.
//
//go:embed results.gohtml
var resultsTemplate string

// AddTemplate parses the search page into site, the site's page templates, as
// PageTemplate. site must define the "head", "navflex" and "footer" templates
// the page calls.
func AddTemplate(site *template.Template) error {
	if _, err := site.New(PageTemplate).Parse(resultsTemplate); err != nil {
		return fmt.Errorf("search: parsing %s: %w", PageTemplate, err)
	}
	return nil
}

// Searcher finds Wikipedia articles that match query. *clients.Gateway
// satisfies it, so tests can pass a fake.
type Searcher interface {
	Search(ctx context.Context, query string) ([]clients.WikiResult, error)
}

// active is the navigation item the page highlights.
const active = "search"

// page is what resultsTemplate shows.
type page struct {
	Active           string // the navigation item to highlight
	Query            string
	Timeout, Elapsed time.Duration
	MaxQuery         int
	Message          string // why there are no results, if a search was refused or failed
	Done             bool   // the search finished, with or without results
	Results          []clients.WikiResult
}

// Handler returns the handler for /search, such as /search?q=goroutine&timeout=3s:
// it searches for the form value "q" within the form value "timeout". With no
// "q" it shows the search form. s runs the searches. templates returns the
// site's templates with the search page added by AddTemplate; the handler calls
// it on each request, because the server parses its templates when it starts,
// after its handlers are made. See the Go blog's [Go Concurrency Patterns: Context].
//
// [Go Concurrency Patterns: Context]: https://go.dev/blog/context
func Handler(s Searcher, templates func() *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		// Each query makes a page of its own; none is worth indexing.
		w.Header().Set("X-Robots-Tag", "noindex")
		timeout := requestTimeout(req.FormValue("timeout"))
		p := page{
			Active:   active,
			Query:    strings.TrimSpace(req.FormValue("q")),
			Timeout:  timeout,
			MaxQuery: clients.WikiMaxQueryRunes,
		}
		render := func(status int) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(status)
			if err := templates().ExecuteTemplate(w, PageTemplate, p); err != nil {
				slog.Error("search: render", "q", p.Query, "err", err)
			}
		}
		if p.Query == "" {
			render(http.StatusOK)
			return
		}
		if n := len([]rune(p.Query)); n > clients.WikiMaxQueryRunes {
			p.Message = fmt.Sprintf("The search is %d characters long. The limit is %d.", n, clients.WikiMaxQueryRunes)
			render(http.StatusBadRequest)
			return
		}

		// Derive from the request's context, so a client that hangs up (or a
		// proxy that times the request out) cancels the upstream call too.
		ctx, cancel := context.WithTimeout(req.Context(), timeout)
		defer cancel()
		start := time.Now()
		results, err := s.Search(ctx, p.Query)
		p.Elapsed = time.Since(start).Round(time.Millisecond)

		switch {
		case err == nil:
			p.Done, p.Results = true, results
			render(http.StatusOK)
		case errors.Is(err, context.DeadlineExceeded):
			p.Message = fmt.Sprintf("Wikipedia didn't answer within the %s timeout, so the search was cancelled.", timeout)
			render(http.StatusGatewayTimeout)
		default:
			// A client that hung up is not a failure worth logging.
			if req.Context().Err() == nil {
				slog.Error("search: failed", "q", p.Query, "err", err)
			}
			p.Message = "The search failed. Try again in a minute."
			render(http.StatusBadGateway)
		}
	}
}

// requestTimeout returns the search timeout asked for in v, a time.Duration
// string such as "3s". A missing, unparsable or non-positive value gets
// defaultTimeout; anything above maxTimeout is capped to it.
func requestTimeout(v string) time.Duration {
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return defaultTimeout
	}
	return min(d, maxTimeout)
}
