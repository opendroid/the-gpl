package chapter5

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/opendroid/the-gpl/chapter1/channels"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"
)

// TestE51FindLinks tests Exercise 5.1 recursive version: links in page order,
// resolved, de-duplicated and without javascript: links.
//
//	go test -run TestE51FindLinks -v ./chapter5
func TestE51FindLinks(t *testing.T) {
	srv := newPageServer(t)
	aRefs, err := fetchLinkAndApply(srv.URL+pagePath, E51FindLinks)
	require.NoError(t, err)
	assert.Equal(t, []string{"https://example.com/b", srv.URL + "/docs"}, aRefs)
}

// TestExpand tests Expand
//
//	go test -run TestExpand -v
func TestExpand(t *testing.T) {
	prices := map[string]struct {
		dollars, cents int
	}{
		"apple":   {dollars: 5, cents: 20},
		"oranges": {dollars: 10, cents: 50},
		"bananas": {dollars: 0, cents: 49},
		"milk":    {dollars: 5, cents: 98},
	}
	// Price func
	price := func(s string) string {
		if v, ok := prices[s]; ok {
			return fmt.Sprintf("$%d dollars and %d cents,", v.dollars, v.cents)
		}
		return "$0.0"
	}
	// Test data
	bag := []struct {
		text, expanded string
	}{
		{
			text:     "Apples are $apple per lbs; oranges cost $oranges per lbs. Let me know if I can help you",
			expanded: "Apples are $5 dollars and 20 cents, per lbs; oranges cost $10 dollars and 50 cents, per lbs. Let me know if I can help you",
		},
		{
			text:     "Cost of bananas is $bananas milk costs $milk How can I help",
			expanded: "Cost of bananas is $0 dollars and 49 cents, milk costs $5 dollars and 98 cents, How can I help",
		},
	}
	for i, b := range bag {
		t.Run(fmt.Sprintf("String %d", i), func(t *testing.T) {
			ex := Expand(b.text, price)
			t.Logf("Text: %s\nExpected: %s\nExpanded: %s\n", b.text, b.expanded, ex)
			if ex != b.expanded {
				t.Fail()
			}
		})
	}
}

// --------- Helper methods for testing
// fetchLinkAndApply returns all full path unique href links of a website pointed to by url.
func fetchLinkAndApply(url string, apply func([]string, *html.Node) []string) ([]string, error) {
	page, err := channels.FetchSite(url) // Fetch site
	if err != nil {
		return nil, err
	}

	r := strings.NewReader(page)
	doc, err := html.Parse(r) // Parse HTML
	if err != nil {
		return nil, err
	}
	if apply != nil {
		hrefs := apply(nil, doc)                 // Apply method
		hrefs, err = resolveFullPath(hrefs, url) // Make all links full path
		if err != nil {
			return nil, err
		}
		hrefs = removeDuplicates(hrefs) // De-dup links
		return hrefs, nil
	}

	return nil, fmt.Errorf("invalid apply methid")
}

// prettySample has one of each kind of node E57PrettyPrint handles: a doctype,
// a comment, escaped text and attributes, raw script and style text, void,
// empty and SVG elements, and a namespaced attribute.
const prettySample = `<!DOCTYPE html>
<html lang="en">
<head>
<title>Tom &amp; Jerry</title>
<meta charset="utf-8">
<script>if (a < b && c) { go(); }</script>
<style>p > a { color: red; }</style>
</head>
<body>
<!-- a comment -->
<p class="x" title='say "hi"'>One
two <b>bold</b></p>
<div></div>
<br>
<input type="checkbox" checked>
<p>1 &lt; 2</p>
<svg><circle r="4"/><use xlink:href="#c"/></svg>
</body>
</html>`

// pretty parses src and returns it pretty-printed.
func pretty(t *testing.T, src string) string {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(src))
	require.NoError(t, err)
	var b strings.Builder
	require.NoError(t, E57PrettyPrint(&b, doc))
	return b.String()
}

// TestE57PrettyPrint tests Exercise 5.7 on each kind of node.
//
//	go test -run TestE57PrettyPrint -v ./chapter5
func TestE57PrettyPrint(t *testing.T) {
	want := `<!DOCTYPE html>
<html lang="en">
  <head>
    <title>
      Tom &amp; Jerry
    </title>
    <meta charset="utf-8"/>
    <script>
      if (a < b && c) { go(); }
    </script>
    <style>
      p > a { color: red; }
    </style>
  </head>
  <body>
    <!-- a comment -->
    <p class="x" title="say &#34;hi&#34;">
      One
      two
      <b>
        bold
      </b>
    </p>
    <div></div>
    <br/>
    <input type="checkbox" checked=""/>
    <p>
      1 &lt; 2
    </p>
    <svg>
      <circle r="4"/>
      <use xlink:href="#c"/>
    </svg>
  </body>
</html>
`
	assert.Equal(t, want, pretty(t, prettySample))
}

// TestE57PrettyPrint_parses is the test Exercise 5.7 asks for: the output parses
// back to the same tree, so printing it again gives the same text.
func TestE57PrettyPrint_parses(t *testing.T) {
	page, err := os.ReadFile("testdata/page.html")
	require.NoError(t, err)
	for name, src := range map[string]string{"sample": prettySample, "page.html": string(page)} {
		t.Run(name, func(t *testing.T) {
			once := pretty(t, src)
			assert.Equal(t, once, pretty(t, once))
		})
	}
}

// TestE57PrettyPrint_writeError checks a failed write is returned, not lost.
func TestE57PrettyPrint_writeError(t *testing.T) {
	doc, err := html.Parse(strings.NewReader("<p>hi</p>"))
	require.NoError(t, err)
	assert.ErrorIs(t, E57PrettyPrint(failingWriter{}, doc), errWrite)
}

var errWrite = errors.New("write failed")

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errWrite }

// TestPrettyHTML fetches a page and pretty-prints it; a missing page is an error.
func TestPrettyHTML(t *testing.T) {
	srv := newPageServer(t)
	var b strings.Builder
	require.NoError(t, PrettyHTML(&b, srv.URL+pagePath))
	assert.True(t, strings.HasPrefix(b.String(), "<!DOCTYPE html>\n<html>\n  <head>\n"), b.String())
	assert.Contains(t, b.String(), "\n    <img src=\"/img/logo.png\"/>\n")

	assert.Error(t, PrettyHTML(&b, srv.URL+"/missing"))
}
