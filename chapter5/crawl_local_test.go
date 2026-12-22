package chapter5

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCrawl_savesPages crawls a local server and checks that each page on the
// same host is saved under dir/<host>/, a directory Crawl must create itself
// (Exercise 5.13, #137), and that a link to another host is not fetched.
func TestCrawl_savesPages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch r.URL.Path {
		case "/":
			_, _ = fmt.Fprintf(w, `<html><body>
<a href="/a.html">a</a> <a href="/b/c">c</a> <a href="https://other.example/x">x</a>
</body></html>`)
		case "/a.html":
			_, _ = fmt.Fprint(w, "page a")
		case "/b/c":
			_, _ = fmt.Fprint(w, "page c")
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	dir := t.TempDir()
	n, err := Crawl(srv.URL+"/", dir)
	require.NoError(t, err)
	assert.Equal(t, 2, n)

	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	for file, want := range map[string]string{"a.html": "page a", "b.c.html": "page c"} {
		path := filepath.Join(dir, u.Host, file)
		got, err := os.ReadFile(path)
		require.NoError(t, err, path)
		assert.Equal(t, want, string(got))
		info, err := os.Stat(path)
		require.NoError(t, err)
		// 0o644, not 0o777: no execute bits, and no write for group or others,
		// whatever the umask.
		assert.Zero(t, info.Mode().Perm()&0o133, "%s has mode %v", path, info.Mode())
	}
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, entries, 1, "only the crawled host gets a directory")
}
