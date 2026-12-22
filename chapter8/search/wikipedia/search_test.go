package wikipedia

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// useServer points Search at srv for the rest of the test.
func useServer(t *testing.T, srv *httptest.Server) {
	t.Helper()
	old := searchURL
	searchURL = srv.URL + "/w/api.php"
	t.Cleanup(func() { searchURL = old })
}

// captureLogs sends slog's default logger to a buffer, at every level, for the
// rest of the test. Search's handler runs on httpDo's goroutine, but httpDo
// waits for it, so the buffer is safe to read once Search returns.
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(old) })
	return &buf
}

// TestSearchParsesResults checks the request Search sends and how it reads a
// reply shaped like MediaWiki's list=search with formatversion=2.
func TestSearchParsesResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/w/api.php", r.URL.Path)
		q := r.URL.Query()
		assert.Equal(t, "query", q.Get("action"))
		assert.Equal(t, "search", q.Get("list"))
		assert.Equal(t, "goroutine leak", q.Get("srsearch"))
		assert.Equal(t, "10", q.Get("srlimit"))
		assert.Equal(t, "json", q.Get("format"))
		assert.Equal(t, "2", q.Get("formatversion"))
		assert.Equal(t, userAgent, r.Header.Get("User-Agent"))
		_, _ = w.Write([]byte(`{"batchcomplete":true,"continue":{"sroffset":10,"continue":"-||"},
			"query":{"searchinfo":{"totalhits":2},"search":[
			{"ns":0,"title":"Go (programming language)","pageid":25039021,"snippet":"<span>Go</span>"},
			{"ns":0,"title":"Coroutine","pageid":243800}]}}`))
	}))
	defer srv.Close()
	useServer(t, srv)

	results, err := Search(context.Background(), "goroutine leak")

	require.NoError(t, err)
	assert.Equal(t, Results{
		{Title: "Go (programming language)", URL: "https://en.wikipedia.org/wiki/Go_%28programming_language%29"},
		{Title: "Coroutine", URL: "https://en.wikipedia.org/wiki/Coroutine"},
	}, results)
}

// TestSearchNoResults checks that a search with no hits is not an error.
func TestSearchNoResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"batchcomplete":true,"query":{"searchinfo":{"totalhits":0},"search":[]}}`))
	}))
	defer srv.Close()
	useServer(t, srv)

	results, err := Search(context.Background(), "zzqxj")

	require.NoError(t, err)
	assert.Empty(t, results)
}

// TestSearchUpstreamErrors checks the two ways Wikipedia says no: an HTTP
// error status, and status 200 with an "error" object.
func TestSearchUpstreamErrors(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{"http status", http.StatusServiceUnavailable, `busy`, "wikipedia: 503 Service Unavailable"},
		{"api error", http.StatusOK, `{"error":{"code":"maxlag","info":"Waiting for a database server"}}`,
			"wikipedia: maxlag: Waiting for a database server"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()
			useServer(t, srv)

			_, err := Search(context.Background(), "golang")

			assert.EqualError(t, err, tt.wantErr)
		})
	}
}

// TestSearchRejectsBadQueries checks that an empty or over-long query is
// refused before any request is sent, and that a query at the limit is sent.
// The limit counts characters, not bytes: "é" is two bytes.
func TestSearchRejectsBadQueries(t *testing.T) {
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.URL.Query().Get("srsearch"))
		_, _ = w.Write([]byte(`{"query":{"search":[]}}`))
	}))
	defer srv.Close()
	useServer(t, srv)

	_, err := Search(context.Background(), "")
	assert.EqualError(t, err, "wikipedia: empty query")
	_, err = Search(context.Background(), strings.Repeat("é", MaxQueryRunes+1))
	assert.EqualError(t, err, "wikipedia: query is 301 characters, over 300")
	atLimit := strings.Repeat("é", MaxQueryRunes)
	_, err = Search(context.Background(), atLimit)
	assert.NoError(t, err)
	assert.Equal(t, []string{atLimit}, got)
}

func TestArticleURL(t *testing.T) {
	for title, want := range map[string]string{
		"Go (programming language)": "https://en.wikipedia.org/wiki/Go_%28programming_language%29",
		"C++":                       "https://en.wikipedia.org/wiki/C++",
		"AC/DC":                     "https://en.wikipedia.org/wiki/AC/DC",
		"What? (film)":              "https://en.wikipedia.org/wiki/What%3F_%28film%29",
		"C#":                        "https://en.wikipedia.org/wiki/C%23",
		"Gödel":                     "https://en.wikipedia.org/wiki/G%C3%B6del",
	} {
		assert.Equal(t, want, ArticleURL(title), title)
	}
}

// TestSearchDecodeErrorLog covers #85 part 1: a malformed body, such as an
// HTML error page, is logged with the error and the query.
func TestSearchDecodeErrorLog(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html>gone</html>`))
	}))
	defer srv.Close()
	useServer(t, srv)
	logs := captureLogs(t)

	_, err := Search(context.Background(), "golang")

	require.Error(t, err)
	out := logs.String()
	assert.Contains(t, out, `"level":"ERROR"`)
	assert.Contains(t, out, `"msg":"Search error"`)
	assert.Contains(t, out, `"query":"golang"`)
	assert.Contains(t, out, `"err":"invalid character '<'`)
}

// TestSearchCancelMidBodyNotLoggedAsError covers #85 part 2: a deadline or
// cancel that lands while the body is being decoded is expected, so it must
// not produce an Error-level log.
func TestSearchCancelMidBodyNotLoggedAsError(t *testing.T) {
	tests := []struct {
		name string
		ctx  func(sent <-chan struct{}) (context.Context, context.CancelFunc)
		want error
	}{
		{
			name: "deadline",
			ctx: func(<-chan struct{}) (context.Context, context.CancelFunc) {
				return context.WithTimeout(context.Background(), 200*time.Millisecond)
			},
			want: context.DeadlineExceeded,
		},
		{
			name: "cancel",
			ctx: func(sent <-chan struct{}) (context.Context, context.CancelFunc) {
				ctx, cancel := context.WithCancel(context.Background())
				go func() {
					<-sent
					// Give Search time to get the headers and block in Decode.
					time.Sleep(100 * time.Millisecond)
					cancel()
				}()
				return ctx, cancel
			},
			want: context.Canceled,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sent := make(chan struct{})
			// Send headers and the start of the body, then stall until the
			// client goes away, so Search is mid-Decode when ctx ends.
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`{"query":{"search":[`))
				w.(http.Flusher).Flush()
				close(sent)
				select {
				case <-r.Context().Done():
				case <-time.After(5 * time.Second):
				}
			}))
			defer srv.Close()
			useServer(t, srv)
			logs := captureLogs(t)
			ctx, cancel := tt.ctx(sent)
			defer cancel()

			_, err := Search(ctx, "golang")

			assert.ErrorIs(t, err, tt.want)
			assert.NotContains(t, logs.String(), `"level":"ERROR"`)
		})
	}
}
