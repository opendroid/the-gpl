// Package google implements a web search using the deprecated Google AJAX Search API.
// Demonstrates context propagation, HTTP cancellation, and goroutine-based fan-out
// as shown in Chapter 8 of The Go Programming Language.
package google

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/opendroid/the-gpl/chapter8/search/userip" // Local import group

	"net/http"
)

// Result holds the title and URL of a single web search result.
type Result struct {
	Title, URL string
}

// Results is a slice of Result values returned by Search.
type Results []Result

// searchURL is the search endpoint. It is a variable so tests can point
// Search at a local server.
var searchURL = "https://ajax.googleapis.com/ajax/services/search/web?v=1.0"

// Search sends a query to Google API along with userIP and returns result.
//
//	DEPRECATED API
func Search(ctx context.Context, query string) (Results, error) {
	// Prep search API request
	req, err := http.NewRequest("GET", searchURL, nil)
	if err != nil {
		return nil, err
	}
	q := req.URL.Query()
	q.Set("q", query)
	// Pass the user IP address from request to server.
	if userIP, ok := userip.FromContext(ctx); ok {
		q.Set("userip", userIP.String())
	}
	req.URL.RawQuery = q.Encode()
	// Issue the HTTP request and handle the Response.
	//   http.Do cancels request if ctx.Done is closed.
	var results Results
	resultHandler := func(resp *http.Response, err error) error {
		if err != nil {
			return err
		}
		defer func() { _ = resp.Body.Close() }()
		var data struct {
			ResponseData struct {
				Results []struct {
					TitleNoFormatting string
					URL               string
				}
			}
		}
		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			// A deadline or cancel that lands mid-body is expected, not an
			// error; httpDo reports it. Log the query, never q: q also holds
			// the end user's IP address.
			if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
				slog.Error("Search error", "query", query, "err", err)
			}
			return err
		}
		for _, res := range data.ResponseData.Results {
			results = append(results, Result{Title: res.TitleNoFormatting, URL: res.URL})
		}
		return nil
	}
	err = httpDo(ctx, req, resultHandler)

	// Safe to read results as httpDo waits for closure `resultHandler` to finish
	return results, err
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
