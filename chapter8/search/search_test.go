package search

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/opendroid/the-gpl/chapter8/search/wikipedia"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequestTimeout(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want time.Duration
	}{
		{"missing", "", defaultTimeout},
		{"unparsable", "soon", defaultTimeout},
		{"zero", "0s", defaultTimeout},
		{"negative", "-2s", defaultTimeout},
		{"valid", "3s", 3 * time.Second},
		{"at cap", "30s", maxTimeout},
		{"above cap", "1h", maxTimeout},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, requestTimeout(tt.in))
		})
	}
}

// TestQueryHonoursRequestContext checks that the upstream call is tied to the
// incoming request. With the request's context already cancelled, as when the
// client has hung up, Query must fail fast; the real client's HTTP transport
// refuses a cancelled request before dialing, so the test needs no network.
func TestQueryHonoursRequestContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "/search?q=golang", nil).WithContext(ctx)
	rec := httptest.NewRecorder()

	start := time.Now()
	Query(rec, req)

	assert.Equal(t, http.StatusBadGateway, rec.Code)
	assert.Contains(t, rec.Body.String(), "The search failed.")
	assert.Less(t, time.Since(start), time.Second)
}

// useSearch replaces searchFn with f for the rest of the test.
func useSearch(t *testing.T, f func(context.Context, string) (wikipedia.Results, error)) {
	t.Helper()
	old := searchFn
	searchFn = f
	t.Cleanup(func() { searchFn = old })
}

// get runs Query on target and returns the response.
func get(target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	Query(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestQueryShowsFormWithoutQuery(t *testing.T) {
	useSearch(t, func(context.Context, string) (wikipedia.Results, error) {
		t.Error("searched with no query")
		return nil, nil
	})
	for _, target := range []string{"/search", "/search?q=", "/search?q=%20%20"} {
		rec := get(target)
		assert.Equal(t, http.StatusOK, rec.Code, target)
		assert.Equal(t, "noindex", rec.Header().Get("X-Robots-Tag"), target)
		assert.Equal(t, "text/html; charset=utf-8", rec.Header().Get("Content-Type"), target)
		body := rec.Body.String()
		assert.Contains(t, body, `<form action="/search" method="get">`, target)
		assert.Contains(t, body, `name="timeout" value="5s"`, target)
		assert.NotContains(t, body, "Wikipedia answered", target)
	}
}

func TestQueryShowsResults(t *testing.T) {
	var gotQuery string
	var gotDeadline time.Duration
	useSearch(t, func(ctx context.Context, q string) (wikipedia.Results, error) {
		gotQuery = q
		dl, ok := ctx.Deadline()
		require.True(t, ok, "search has no deadline")
		gotDeadline = time.Until(dl)
		return wikipedia.Results{
			{Title: "Go (programming language)", URL: wikipedia.ArticleURL("Go (programming language)")},
			{Title: "<script>alert(1)</script>", URL: wikipedia.ArticleURL("<script>")},
		}, nil
	})

	rec := get("/search?q=+goroutine+&timeout=3s")

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "goroutine", gotQuery)
	assert.InDelta(t, 3*time.Second, gotDeadline, float64(time.Second))
	body := rec.Body.String()
	assert.Contains(t, body, `<li><a href="https://en.wikipedia.org/wiki/Go_%28programming_language%29">Go (programming language)</a></li>`)
	assert.Contains(t, body, "&lt;script&gt;alert(1)&lt;/script&gt;")
	assert.NotContains(t, body, "<script>")
	assert.Contains(t, body, "within the 3s timeout")
	assert.Contains(t, body, `value="goroutine"`)
}

func TestQueryNoResults(t *testing.T) {
	useSearch(t, func(context.Context, string) (wikipedia.Results, error) { return nil, nil })

	rec := get("/search?q=zzqxj")

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "No articles matched.")
}

// TestQueryDeadline checks the point of the page: a search that outlasts its
// timeout is cancelled, and the page says so.
func TestQueryDeadline(t *testing.T) {
	useSearch(t, func(ctx context.Context, _ string) (wikipedia.Results, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	})

	start := time.Now()
	rec := get("/search?q=golang&timeout=20ms")

	assert.Less(t, time.Since(start), time.Second)
	assert.Equal(t, http.StatusGatewayTimeout, rec.Code)
	assert.Contains(t, rec.Body.String(), "didn&#39;t answer within the 20ms timeout")
}

func TestQueryUpstreamError(t *testing.T) {
	useSearch(t, func(context.Context, string) (wikipedia.Results, error) {
		return nil, errors.New("wikipedia: 503 Service Unavailable")
	})

	rec := get("/search?q=golang")

	assert.Equal(t, http.StatusBadGateway, rec.Code)
	body := rec.Body.String()
	assert.Contains(t, body, "The search failed.")
	assert.NotContains(t, body, "503", "the upstream error is logged, not shown")
}

func TestQueryTooLong(t *testing.T) {
	useSearch(t, func(context.Context, string) (wikipedia.Results, error) {
		t.Error("searched with an over-long query")
		return nil, nil
	})

	rec := get("/search?q=" + strings.Repeat("a", wikipedia.MaxQueryRunes+1))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, rec.Body.String(), "The search is 301 characters long. The limit is 300.")
}
