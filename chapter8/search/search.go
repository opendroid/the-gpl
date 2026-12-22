// Package search serves a web search with a deadline: the handler half of the
// pattern in the Go blog's "Go Concurrency Patterns: Context".
package search

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/opendroid/the-gpl/chapter8/search/wikipedia"
)

// Bounds on the "timeout" form value. Every search gets a deadline: the
// upstream HTTP client has none of its own, so without one a stalled upstream
// would hold the handler forever.
const (
	defaultTimeout = 5 * time.Second
	maxTimeout     = 30 * time.Second
)

// searchFn runs the search. It is a variable so tests can replace it.
var searchFn = wikipedia.Search

// page is what resultsTemplate shows.
type page struct {
	Query            string
	Timeout, Elapsed time.Duration
	MaxQuery         int
	Message          string // why there are no results, if a search was refused or failed
	Done             bool   // the search finished, with or without results
	Results          wikipedia.Results
}

// Query searches Wikipedia for the form value "q" within the form value
// "timeout", such as /search?q=goroutine&timeout=3s. With no "q" it shows the
// search form. See the Go blog's [Go Concurrency Patterns: Context].
//
// [Go Concurrency Patterns: Context]: https://go.dev/blog/context
func Query(w http.ResponseWriter, req *http.Request) {
	// Each query makes a page of its own; none is worth indexing.
	w.Header().Set("X-Robots-Tag", "noindex")
	timeout := requestTimeout(req.FormValue("timeout"))
	p := page{
		Query:    strings.TrimSpace(req.FormValue("q")),
		Timeout:  timeout,
		MaxQuery: wikipedia.MaxQueryRunes,
	}
	if p.Query == "" {
		render(w, http.StatusOK, p)
		return
	}
	if n := len([]rune(p.Query)); n > wikipedia.MaxQueryRunes {
		p.Message = fmt.Sprintf("The search is %d characters long. The limit is %d.", n, wikipedia.MaxQueryRunes)
		render(w, http.StatusBadRequest, p)
		return
	}

	// Derive from the request's context, so a client that hangs up (or a
	// proxy that times the request out) cancels the upstream call too.
	ctx, cancel := context.WithTimeout(req.Context(), timeout)
	defer cancel()
	start := time.Now()
	results, err := searchFn(ctx, p.Query)
	p.Elapsed = time.Since(start).Round(time.Millisecond)

	switch {
	case err == nil:
		p.Done, p.Results = true, results
		render(w, http.StatusOK, p)
	case errors.Is(err, context.DeadlineExceeded):
		p.Message = fmt.Sprintf("Wikipedia didn't answer within the %s timeout, so the search was cancelled.", timeout)
		render(w, http.StatusGatewayTimeout, p)
	default:
		// A client that hung up is not a failure worth logging.
		if req.Context().Err() == nil {
			slog.Error("search: failed", "q", p.Query, "err", err)
		}
		p.Message = "The search failed. Try again in a minute."
		render(w, http.StatusBadGateway, p)
	}
}

// render writes p with resultsTemplate and the given status.
func render(w http.ResponseWriter, status int, p page) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := resultsTemplate.Execute(w, p); err != nil {
		slog.Error("search: render", "q", p.Query, "err", err)
	}
}

// resultsTemplate shows the search form and, after a search, its outcome.
var resultsTemplate = template.Must(template.New("results").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{with .Query}}{{.}} · {{end}}Search with a deadline · the-gpl</title>
<style>
body { font-family: Helvetica, Arial, sans-serif; max-width: 42rem; margin: 2rem auto; padding: 0 1rem; line-height: 1.5; }
input { font: inherit; padding: .25rem; }
code { font-family: "JetBrains Mono", monospace; }
.message { border-left: 3px solid #c33; padding-left: .75rem; }
</style>
</head>
<body>
<h1>Search with a deadline</h1>
<p>This page searches Wikipedia, and gives the search a deadline with a <code>context</code>:
when the timeout passes, the request to Wikipedia is cancelled. From
<a href="/chapters/8">chapter 8</a>. Set the timeout to <code>1ms</code> to see the deadline cut a search off.</p>
<form action="/search" method="get">
<p><label>Search <input type="search" name="q" value="{{.Query}}" maxlength="{{.MaxQuery}}" required></label>
<label>Timeout <input type="text" name="timeout" value="{{.Timeout}}" size="6"></label>
<button type="submit">Search</button></p>
</form>
{{with .Message}}<p class="message" role="alert">{{.}}</p>{{end}}
{{if .Done}}<p>Wikipedia answered in {{.Elapsed}}, within the {{.Timeout}} timeout.</p>
{{if .Results}}<ol>
{{range .Results}}<li><a href="{{.URL}}">{{.Title}}</a></li>
{{end}}</ol>
{{else}}<p>No articles matched.</p>
{{end}}<p>Results from <a href="https://en.wikipedia.org/">Wikipedia</a>.</p>
{{end}}<p><a href="https://github.com/opendroid/the-gpl/tree/master/chapter8/search">Source code</a> · <a href="/">the-gpl.com</a></p>
</body>
</html>
`))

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
