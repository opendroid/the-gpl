// Package wikipedia searches English Wikipedia through the MediaWiki action API.
//
// It is the client half of the pattern in the Go blog's "Go Concurrency
// Patterns: Context": the caller's context carries a deadline to the upstream
// request, and the request stops when the deadline passes or the caller goes
// away. The blog's example called Google's AJAX search API, which Google has
// shut down, so this calls Wikipedia instead. It needs no key.
package wikipedia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

// MaxQueryRunes is the longest query Search sends. Wikipedia's search refuses
// much longer queries; this limit is ours, and keeps well inside its.
const MaxQueryRunes = 300

// userAgent names this client to Wikimedia, whose User-Agent policy asks every
// client to identify itself with a way to reach its operator.
const userAgent = "the-gpl/1.0 (https://the-gpl.com)"

// Result holds the title and URL of a single search result.
type Result struct {
	Title, URL string
}

// Results is a slice of Result values returned by Search.
type Results []Result

// searchURL is the MediaWiki action API endpoint. It is a variable so tests
// can point Search at a local server.
var searchURL = "https://en.wikipedia.org/w/api.php"

// Search sends query to Wikipedia's search and returns up to 10 articles, best
// match first. It stops when ctx is done, and then returns ctx.Err().
func Search(ctx context.Context, query string) (Results, error) {
	if query == "" {
		return nil, errors.New("wikipedia: empty query")
	}
	if n := len([]rune(query)); n > MaxQueryRunes {
		return nil, fmt.Errorf("wikipedia: query is %d characters, over %d", n, MaxQueryRunes)
	}
	req, err := http.NewRequest(http.MethodGet, searchURL, nil)
	if err != nil {
		return nil, err
	}
	req.URL.RawQuery = url.Values{
		"action":        {"query"},
		"list":          {"search"},
		"srsearch":      {query},
		"srlimit":       {"10"},
		"format":        {"json"},
		"formatversion": {"2"},
	}.Encode()
	req.Header.Set("User-Agent", userAgent)

	// Issue the HTTP request and handle the Response.
	//   httpDo cancels the request if ctx.Done is closed.
	var results Results
	resultHandler := func(resp *http.Response, err error) error {
		if err != nil {
			return err
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("wikipedia: %s", resp.Status)
		}
		// MediaWiki reports a bad request with status 200 and an "error" object.
		var data struct {
			Error *struct {
				Code string `json:"code"`
				Info string `json:"info"`
			} `json:"error"`
			Query struct {
				Search []struct {
					Title string `json:"title"`
				} `json:"search"`
			} `json:"query"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			// A deadline or cancel that lands mid-body is expected, not an
			// error; httpDo reports it.
			if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
				slog.Error("Search error", "query", query, "err", err)
			}
			return err
		}
		if data.Error != nil {
			return fmt.Errorf("wikipedia: %s: %s", data.Error.Code, data.Error.Info)
		}
		for _, res := range data.Query.Search {
			results = append(results, Result{Title: res.Title, URL: ArticleURL(res.Title)})
		}
		return nil
	}
	err = httpDo(ctx, req, resultHandler)

	// Safe to read results as httpDo waits for closure `resultHandler` to finish
	return results, err
}

// ArticleURL returns the address of the English Wikipedia article titled title.
// Spaces become underscores, as in Wikipedia's own links, and characters that
// can't appear in a URL path, such as "?" and "#", are escaped.
func ArticleURL(title string) string {
	u := url.URL{Scheme: "https", Host: "en.wikipedia.org", Path: "/wiki/" + strings.ReplaceAll(title, " ", "_")}
	return u.String()
}

// httpDo issues HTTP request and calls f with a Response.
//
//	If ctx.Done is closed while req. or f is running, http.Do cancels request and waits for f to exit.
//	It then returns nil if f succeeded anyway, otherwise ctx.Err().
//	Otherwise, http.Do returns f's error
func httpDo(ctx context.Context, req *http.Request, f func(*http.Response, error) error) error {
	// Run HTTP req in go routine and pass result to f
	c := make(chan error, 1)
	req = req.WithContext(ctx)
	go func() { c <- f(http.DefaultClient.Do(req)) }()
	select {
	case <-ctx.Done():
		// Wait for f to be done. If ctx.Done and c were ready together,
		// select picked this case at random, so f may have succeeded: then
		// the cancellation came too late to matter and its result stands.
		err := <-c
		if err == nil {
			return nil
		}
		// Otherwise return ctx.Err(), which says why the request stopped.
		// f's error is usually the cancellation echoed back, so it goes to
		// debug level, which main.go's Info-level logger drops.
		slog.Debug("httpDo: request ended after cancellation", "err", err)
		return ctx.Err()
	case err := <-c:
		return err
	}
}
