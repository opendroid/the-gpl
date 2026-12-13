// Package search composes a search request with user IP and user query.
package search

import (
	"context"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"time"

	"github.com/opendroid/the-gpl/chapter8/search/google"
	"github.com/opendroid/the-gpl/chapter8/search/userip"
)

// Bounds on the "timeout" form value. Every search gets a deadline: the
// upstream HTTP client has none of its own, so without one a stalled upstream
// would hold the handler forever.
const (
	defaultTimeout = 5 * time.Second
	maxTimeout     = 30 * time.Second
)

// Query searches a "q" within a timeout at Google.com
// search?q=golang&timeout=3s
// See Blog by: Sameer Amani: [Go Concurrency Patterns: Context]
//
// [Go Concurrency Patterns: Context]: https://blog.golang.org/context
func Query(w http.ResponseWriter, req *http.Request) {
	// Derive from the request's context, so a client that hangs up (or a
	// proxy that times the request out) cancels the upstream call too.
	timeout := requestTimeout(req.FormValue("timeout"))
	ctx, cancel := context.WithTimeout(req.Context(), timeout)
	defer cancel() // Cancel context when done

	// Check search query
	q := req.FormValue("q")
	if q == "" {
		http.Error(w, "no query", http.StatusBadRequest)
		return
	}

	// Need UserIP to make a call. Store it in context value
	userIP, err := userip.FromRequest(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ctx = userip.NewContext(ctx, userIP)

	// Now call the search API.
	start := time.Now()
	results, err := google.Search(ctx, q)
	if err != nil {
		errMessage := fmt.Errorf("google search API is deprecated: %w", err)
		http.Error(w, errMessage.Error(), http.StatusInternalServerError)
		return
	}
	elapsed := time.Since(start)
	if err := resultsTemplate.Execute(w, struct {
		Results          google.Results
		Timeout, Elapsed time.Duration
	}{
		Results: results,
		Timeout: timeout,
		Elapsed: elapsed,
	}); err != nil {
		slog.Error("Query error", "q", q, "err", err)
	}
}

// resultsTemplate displays data in HTML
var resultsTemplate = template.Must(template.New("results").Parse(
	`
<html>
	<head>Results from Google</head>
	<body>
		<ol>
			{{range .Results}}
			<li>{{.Title}} - <a href="{{.URL}}">{{.URL}}</a></li>
			{{end}}
		</ol>
		<p>{{len .Results}} result in {{.Elapsed}}, timeout {{.Timeout}}</p>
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
