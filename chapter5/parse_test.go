package chapter5

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pagePath is where newPageServer serves testdata/page.html. The page sits below
// the root so that relative links resolve against /site/, not /.
const pagePath = "/site/index.html"

// newPageServer serves testdata/page.html at pagePath and 404 everywhere else,
// so the parse tests check exact results and need no network.
func newPageServer(t *testing.T) *httptest.Server {
	t.Helper()
	page, err := os.ReadFile("testdata/page.html")
	require.NoError(t, err)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != pagePath {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestParseOutlineCount tests Exercise 5.2, ParseOutlineCount.
//
//	go test -run TestParseOutlineCount -v ./chapter5
func TestParseOutlineCount(t *testing.T) {
	srv := newPageServer(t)
	got, err := ParseOutlineCount(srv.URL + pagePath)
	require.NoError(t, err)
	assert.Equal(t, map[string]int{
		"html": 1, "head": 1, "title": 1, "link": 1, "script": 1, "style": 1,
		"body": 1, "h1": 1, "p": 1, "a": 4, "img": 3,
	}, got)
}

// TestParseText tests Exercise 5.3, ParseText: text nodes, without script and style.
//
//	go test -run TestParseText -v ./chapter5
func TestParseText(t *testing.T) {
	srv := newPageServer(t)
	texts, err := ParseText(srv.URL + pagePath)
	require.NoError(t, err)

	// The indentation between tags comes back as text nodes too; drop those.
	var got []string
	for _, s := range texts {
		if strings.TrimSpace(s) != "" {
			got = append(got, s)
		}
	}
	assert.Equal(t, []string{
		"Fixture page", "Links", "See ", "example", " or ", "the docs", ".", "again", "skip",
	}, got)
}

// TestParseOutline tests ParseOutline: every element as its path from the root.
//
//	go test -run TestParseOutline -v ./chapter5
func TestParseOutline(t *testing.T) {
	srv := newPageServer(t)
	t.Run("page", func(t *testing.T) {
		got, err := ParseOutline(srv.URL + pagePath)
		require.NoError(t, err)
		assert.Equal(t, []string{
			"html",
			"html.head", "html.head.title", "html.head.link", "html.head.script", "html.head.style",
			"html.body", "html.body.h1", "html.body.p", "html.body.p.a", "html.body.p.a",
			"html.body.a", "html.body.a", "html.body.img", "html.body.img", "html.body.img",
		}, got)
	})
	t.Run("404", func(t *testing.T) {
		_, err := ParseOutline(srv.URL + "/missing")
		assert.EqualError(t, err, "invalid status: 404 Not Found")
	})
}

// TestParseLinks tests ParseLinks: links resolved, de-duplicated, javascript: dropped,
// and sorted ignoring the scheme.
//
//	go test -run TestParseLinks -v ./chapter5
func TestParseLinks(t *testing.T) {
	srv := newPageServer(t)
	got, err := ParseLinks(srv.URL + pagePath)
	require.NoError(t, err)
	// The server's address starts with a digit, so it sorts before example.com
	// once the schemes are stripped.
	assert.Equal(t, []string{srv.URL + "/docs", "https://example.com/b"}, got)
}

// TestParseImages tests ParseImages: a relative src resolves against the page's directory.
//
//	go test -run TestParseImages -v ./chapter5
func TestParseImages(t *testing.T) {
	srv := newPageServer(t)
	got, err := ParseImages(srv.URL + pagePath)
	require.NoError(t, err)
	assert.Equal(t, []string{srv.URL + "/img/logo.png", srv.URL + "/site/img/photo.jpg"}, got)
}

// TestParseScriptsAndCss tests ParseScripts and ParseCss.
//
//	go test -run TestParseScriptsAndCss -v ./chapter5
func TestParseScriptsAndCss(t *testing.T) {
	srv := newPageServer(t)
	scripts, err := ParseScripts(srv.URL + pagePath)
	require.NoError(t, err)
	assert.Equal(t, []string{srv.URL + "/site/js/app.js"}, scripts)

	css, err := ParseCss(srv.URL + pagePath)
	require.NoError(t, err)
	assert.Equal(t, []string{srv.URL + "/css/site.css"}, css)
}
