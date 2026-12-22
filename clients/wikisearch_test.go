package clients

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// localWiki returns a WikiSearcher that sends its requests to a local server
// running handler, so no test reaches Wikipedia.
func localWiki(t *testing.T, handler http.HandlerFunc) *wikiSearch {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return newWikiSearch(srv.Client(), srv.URL+"/w/api.php")
}

// TestWikiSearch_parsesResults checks the request Search sends and how it reads
// a reply shaped like MediaWiki's list=search with formatversion=2.
func TestWikiSearch_parsesResults(t *testing.T) {
	wiki := localWiki(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/w/api.php", r.URL.Path)
		q := r.URL.Query()
		assert.Equal(t, "query", q.Get("action"))
		assert.Equal(t, "search", q.Get("list"))
		assert.Equal(t, "goroutine leak", q.Get("srsearch"))
		assert.Equal(t, "10", q.Get("srlimit"))
		assert.Equal(t, "json", q.Get("format"))
		assert.Equal(t, "2", q.Get("formatversion"))
		assert.Equal(t, siteUserAgent, r.Header.Get("User-Agent"))
		_, _ = w.Write([]byte(`{"batchcomplete":true,"continue":{"sroffset":10,"continue":"-||"},
			"query":{"searchinfo":{"totalhits":2},"search":[
			{"ns":0,"title":"Go (programming language)","pageid":25039021,"snippet":"<span>Go</span>"},
			{"ns":0,"title":"Coroutine","pageid":243800}]}}`))
	})

	results, err := wiki.Search(context.Background(), "goroutine leak")

	require.NoError(t, err)
	assert.Equal(t, []WikiResult{
		{Title: "Go (programming language)", URL: "https://en.wikipedia.org/wiki/Go_%28programming_language%29"},
		{Title: "Coroutine", URL: "https://en.wikipedia.org/wiki/Coroutine"},
	}, results)
}

// TestWikiSearch_noResults: a search with no hits is not an error.
func TestWikiSearch_noResults(t *testing.T) {
	wiki := localWiki(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"batchcomplete":true,"query":{"searchinfo":{"totalhits":0},"search":[]}}`))
	})
	results, err := wiki.Search(context.Background(), "zzqxj")
	require.NoError(t, err)
	assert.Empty(t, results)
}

// TestWikiSearch_upstreamErrors checks the ways a reply can fail: an HTTP error
// status, status 200 with MediaWiki's "error" object, and a body that isn't
// JSON, such as an HTML error page.
func TestWikiSearch_upstreamErrors(t *testing.T) {
	for _, tt := range []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{"http status", http.StatusServiceUnavailable, `busy`, "wikipedia: 503 Service Unavailable"},
		{"api error", http.StatusOK, `{"error":{"code":"maxlag","info":"Waiting for a database server"}}`,
			"wikipedia: maxlag: Waiting for a database server"},
		{"not json", http.StatusOK, `<html>oops</html>`,
			"wikipedia: reading the reply: invalid character '<' looking for beginning of value"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			wiki := localWiki(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			})
			_, err := wiki.Search(context.Background(), "golang")
			assert.EqualError(t, err, tt.wantErr)
		})
	}
}

// TestWikiSearch_rejectsBadQueries: an empty or over-long query is refused
// before any request is sent, and a query at the limit is sent. The limit
// counts characters, not bytes: "é" is two bytes.
func TestWikiSearch_rejectsBadQueries(t *testing.T) {
	var got []string
	wiki := localWiki(t, func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.URL.Query().Get("srsearch"))
		_, _ = w.Write([]byte(`{"query":{"search":[]}}`))
	})

	_, err := wiki.Search(context.Background(), "")
	assert.EqualError(t, err, "wikipedia: empty query")
	_, err = wiki.Search(context.Background(), strings.Repeat("é", WikiMaxQueryRunes+1))
	assert.EqualError(t, err, "wikipedia: query is 301 characters, over 300")
	atLimit := strings.Repeat("é", WikiMaxQueryRunes)
	_, err = wiki.Search(context.Background(), atLimit)
	assert.NoError(t, err)
	assert.Equal(t, []string{atLimit}, got)
}

// TestWikiSearch_contextEnds: a deadline or cancel stops the request, whether
// it lands before the reply starts or while the body is being read, and Search
// returns the context's own error, so a caller can tell a deadline from a
// failure (#85). The server stalls until the client goes away.
func TestWikiSearch_contextEnds(t *testing.T) {
	for _, tt := range []struct {
		name      string
		startBody bool // send headers and the start of the body before stalling
		cancel    bool // cancel instead of letting a deadline pass
		want      error
	}{
		{"deadline before reply", false, false, context.DeadlineExceeded},
		{"deadline mid-body", true, false, context.DeadlineExceeded},
		{"cancel mid-body", true, true, context.Canceled},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sent := make(chan struct{})
			wiki := localWiki(t, func(w http.ResponseWriter, r *http.Request) {
				if tt.startBody {
					_, _ = w.Write([]byte(`{"query":{"search":[`))
					w.(http.Flusher).Flush()
				}
				close(sent)
				select {
				case <-r.Context().Done():
				case <-time.After(5 * time.Second):
				}
			})
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()
			if tt.cancel {
				ctx, cancel = context.WithCancel(context.Background())
				defer cancel()
				go func() {
					<-sent
					time.Sleep(100 * time.Millisecond) // let Search block reading the body
					cancel()
				}()
			}

			start := time.Now()
			_, err := wiki.Search(ctx, "golang")

			assert.ErrorIs(t, err, tt.want)
			assert.Less(t, time.Since(start), 2*time.Second, "Search waited for the server")
		})
	}
}

func TestWikiArticleURL(t *testing.T) {
	for title, want := range map[string]string{
		"Go (programming language)": "https://en.wikipedia.org/wiki/Go_%28programming_language%29",
		"C++":                       "https://en.wikipedia.org/wiki/C++",
		"AC/DC":                     "https://en.wikipedia.org/wiki/AC/DC",
		"What? (film)":              "https://en.wikipedia.org/wiki/What%3F_%28film%29",
		"C#":                        "https://en.wikipedia.org/wiki/C%23",
		"Gödel":                     "https://en.wikipedia.org/wiki/G%C3%B6del",
	} {
		assert.Equal(t, want, WikiArticleURL(title), title)
	}
}
