package channels

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newServer answers every path with body, except /missing, which gets 404.
// The fetch tests use it so they need no network.
func newServer(t *testing.T, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestFetch tests FetchTimeInfo, run as goroutines that report on one channel.
//
//	go test -run TestFetch -v ./chapter1/channels
func TestFetch(t *testing.T) {
	const body = "hello, fetch"
	srv := newServer(t, body)

	tests := []struct {
		name string
		urls []string
	}{
		{"distinct URLs", []string{srv.URL + "/a", srv.URL + "/b", srv.URL + "/c"}},
		{"same URL twice", []string{srv.URL + "/a", srv.URL + "/a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ch := make(chan string, len(tt.urls))
			for _, u := range tt.urls {
				go FetchTimeInfo(u, ch)
			}
			// Each report reads "<seconds>s,  <bytes> bytes  <url>", in whatever
			// order the fetches finish.
			sep := fmt.Sprintf("%7d bytes  ", len(body))
			var got []string
			for range tt.urls {
				msg := <-ch
				_, u, ok := strings.Cut(msg, sep)
				require.True(t, ok, "report %q lacks %q", msg, sep)
				got = append(got, u)
			}
			assert.ElementsMatch(t, tt.urls, got)
		})
	}

	t.Run("unreachable", func(t *testing.T) {
		// Close a server at once to get an address with nothing listening.
		closed := httptest.NewServer(http.NotFoundHandler())
		closed.Close()
		ch := make(chan string, 1)
		go FetchTimeInfo(closed.URL, ch)
		assert.True(t, strings.HasPrefix(<-ch, "err: "))
	})
}

// TestGithubReposOfUser fetches GitHub repos of a user from api.github.com.
//
//	go test -run TestGithubReposOfUser -v ./chapter1/channels
func TestGithubReposOfUser(t *testing.T) {
	apiOutput := make(chan GithubUserInfo)
	go GithubReposOfUser("opendroid", apiOutput)

	// Print the JSON form the struct, unmarshal it and be done
	uInfo, _ := json.MarshalIndent(<-apiOutput, "", "  ")
	t.Logf("UserInfo:\n%s\n", uInfo)
}

// TestFetchSite tests FetchSite: the body on 200, an error otherwise.
//
//	go test -run TestFetchSite -v ./chapter1/channels
func TestFetchSite(t *testing.T) {
	const body = "<html><body>hello</body></html>"
	srv := newServer(t, body)

	t.Run("200", func(t *testing.T) {
		got, err := FetchSite(srv.URL + "/page")
		require.NoError(t, err)
		assert.Equal(t, body, got)
	})
	t.Run("404", func(t *testing.T) {
		_, err := FetchSite(srv.URL + "/missing")
		assert.EqualError(t, err, "invalid status: 404 Not Found")
	})
}
