package search

import (
	"bytes"
	"context"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendroid/the-gpl/clients"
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

// searchFunc lets a function serve as a Searcher.
type searchFunc func(context.Context, string) ([]clients.WikiResult, error)

func (f searchFunc) Search(ctx context.Context, q string) ([]clients.WikiResult, error) {
	return f(ctx, q)
}

// stubSite returns templates that stand in for the site's head, navigation and
// footer, with the search page added. serve/web's tests render it with the
// real ones.
func stubSite(t *testing.T) *template.Template {
	t.Helper()
	site := template.Must(template.New("site").Parse(
		`{{define "head"}}<meta name="stub-head">{{end}}{{define "navflex"}}<nav data-active="{{.}}"></nav>{{end}}{{define "footer"}}<footer></footer>{{end}}`))
	require.NoError(t, AddTemplate(site))
	return site
}

// get serves target with a handler that searches with s.
func get(t *testing.T, s Searcher, target string) *httptest.ResponseRecorder {
	t.Helper()
	return serve(t, s, httptest.NewRequest(http.MethodGet, target, nil))
}

// serve serves req with a handler that searches with s.
func serve(t *testing.T, s Searcher, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	site := stubSite(t)
	rec := httptest.NewRecorder()
	Handler(s, func() *template.Template { return site })(rec, req)
	return rec
}

// captureLogs sends slog's default logger to a buffer, at every level, for the
// rest of the test.
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(old) })
	return &buf
}

// noSearch fails the test if the handler searches.
func noSearch(t *testing.T) Searcher {
	return searchFunc(func(context.Context, string) ([]clients.WikiResult, error) {
		t.Error("searched when it should not have")
		return nil, nil
	})
}

// TestHandlerHonoursRequestContext checks that the upstream call is tied to
// the incoming request. With the request's context already cancelled, as when
// the client has hung up, the search must fail fast, and quietly: a client
// that left is not a failure to log (#85). It uses the real Gateway and
// Wikipedia client; the HTTP transport refuses a cancelled request before
// dialing, so the test needs no network.
func TestHandlerHonoursRequestContext(t *testing.T) {
	logs := captureLogs(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "/search?q=golang", nil).WithContext(ctx)

	start := time.Now()
	rec := serve(t, clients.NewGateway(nil, nil, clients.NewWikiSearch(), nil), req)

	assert.Equal(t, http.StatusBadGateway, rec.Code)
	assert.Contains(t, rec.Body.String(), "The search failed.")
	assert.Less(t, time.Since(start), time.Second)
	assert.NotContains(t, logs.String(), `"level":"ERROR"`)
}

// TestHandlerShowsForm: with no query there is no search, only the form, in
// the site's layout with "search" as the active navigation item.
func TestHandlerShowsForm(t *testing.T) {
	for _, target := range []string{"/search", "/search?q=", "/search?q=%20%20"} {
		rec := get(t, noSearch(t), target)
		assert.Equal(t, http.StatusOK, rec.Code, target)
		assert.Equal(t, "noindex", rec.Header().Get("X-Robots-Tag"), target)
		assert.Equal(t, "text/html; charset=utf-8", rec.Header().Get("Content-Type"), target)
		body := rec.Body.String()
		assert.Contains(t, body, `<form class="search-form" action="/search" method="get" role="search">`, target)
		assert.Contains(t, body, `name="timeout" value="5s"`, target)
		assert.Contains(t, body, `<meta name="stub-head">`, target)
		assert.Contains(t, body, `<nav data-active="search"></nav>`, target)
		assert.Contains(t, body, `<footer></footer>`, target)
		assert.NotContains(t, body, "Wikipedia answered", target)
	}
}

func TestHandlerShowsResults(t *testing.T) {
	var gotQuery string
	var gotDeadline time.Duration
	s := searchFunc(func(ctx context.Context, q string) ([]clients.WikiResult, error) {
		gotQuery = q
		dl, ok := ctx.Deadline()
		require.True(t, ok, "search has no deadline")
		gotDeadline = time.Until(dl)
		return []clients.WikiResult{
			{Title: "Go (programming language)", URL: clients.WikiArticleURL("Go (programming language)")},
			{Title: "<script>alert(1)</script>", URL: clients.WikiArticleURL("<script>")},
		}, nil
	})

	rec := get(t, s, "/search?q=+goroutine+&timeout=3s")

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "goroutine", gotQuery)
	assert.InDelta(t, 3*time.Second, gotDeadline, float64(time.Second))
	body := rec.Body.String()
	assert.Contains(t, body, `<li><a href="https://en.wikipedia.org/wiki/Go_%28programming_language%29" rel="noopener">Go (programming language)</a></li>`)
	assert.Contains(t, body, "&lt;script&gt;alert(1)&lt;/script&gt;")
	assert.NotContains(t, body, "<script>")
	assert.Contains(t, body, "within the 3s timeout")
	assert.Contains(t, body, `value="goroutine"`)
	assert.Contains(t, body, "<title>goroutine · Search with a deadline — The GPL</title>")
}

func TestHandlerNoResults(t *testing.T) {
	s := searchFunc(func(context.Context, string) ([]clients.WikiResult, error) { return nil, nil })
	rec := get(t, s, "/search?q=zzqxj")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "No articles matched.")
}

// TestHandlerDeadline checks the point of the page: a search that outlasts its
// timeout is cancelled, and the page says so.
func TestHandlerDeadline(t *testing.T) {
	s := searchFunc(func(ctx context.Context, _ string) ([]clients.WikiResult, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	})

	start := time.Now()
	rec := get(t, s, "/search?q=golang&timeout=20ms")

	assert.Less(t, time.Since(start), time.Second)
	assert.Equal(t, http.StatusGatewayTimeout, rec.Code)
	assert.Contains(t, rec.Body.String(), "didn&#39;t answer within the 20ms timeout")
}

// TestHandlerUpstreamError: a failed search gets 502 and a generic message;
// the error itself is logged with the query, not shown (#85).
func TestHandlerUpstreamError(t *testing.T) {
	logs := captureLogs(t)
	s := searchFunc(func(context.Context, string) ([]clients.WikiResult, error) {
		return nil, errors.New("wikipedia: 503 Service Unavailable")
	})

	rec := get(t, s, "/search?q=golang")

	assert.Equal(t, http.StatusBadGateway, rec.Code)
	body := rec.Body.String()
	assert.Contains(t, body, "The search failed.")
	assert.NotContains(t, body, "503", "the upstream error is logged, not shown")
	out := logs.String()
	assert.Contains(t, out, `"level":"ERROR"`)
	assert.Contains(t, out, `"msg":"search: failed"`)
	assert.Contains(t, out, `"q":"golang"`)
	assert.Contains(t, out, `"err":"wikipedia: 503 Service Unavailable"`)
}

func TestHandlerTooLong(t *testing.T) {
	rec := get(t, noSearch(t), "/search?q="+strings.Repeat("a", clients.WikiMaxQueryRunes+1))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, rec.Body.String(), "The search is 301 characters long. The limit is 300.")
}

// TestGatewayIsASearcher: the site passes a *clients.Gateway to Handler.
func TestGatewayIsASearcher(t *testing.T) {
	var _ Searcher = (*clients.Gateway)(nil)
}
