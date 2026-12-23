package web

import (
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"
)

// headTags is what a page's <head> says about it: its titles, and the content
// of each meta tag and the href of each canonical link, by name.
type headTags struct {
	titles []string
	meta   map[string][]string // "description", "og:title", "twitter:card", ...
	canon  []string
}

// readHead parses a page and collects its head tags.
func readHead(t *testing.T, body string) headTags {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(body))
	require.NoError(t, err)
	h := headTags{meta: map[string][]string{}}
	var walk func(*html.Node, bool)
	walk = func(n *html.Node, inHead bool) {
		if n.Type == html.ElementNode {
			attr := map[string]string{}
			for _, a := range n.Attr {
				attr[a.Key] = a.Val
			}
			switch {
			case n.Data == "head":
				inHead = true
			case n.Data == "title" && inHead:
				text := ""
				if n.FirstChild != nil {
					text = n.FirstChild.Data
				}
				h.titles = append(h.titles, text)
			case n.Data == "meta" && inHead:
				name := attr["property"]
				if name == "" {
					name = attr["name"]
				}
				if name != "" {
					h.meta[name] = append(h.meta[name], attr["content"])
				}
			case n.Data == "link" && inHead && attr["rel"] == "canonical":
				h.canon = append(h.canon, attr["href"])
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, inHead)
		}
	}
	walk(doc, false)
	return h
}

// one returns the single value of a meta tag, failing if there is not exactly one.
func (h headTags) one(t *testing.T, page, name string) string {
	t.Helper()
	require.Len(t, h.meta[name], 1, "%s: meta %s", page, name)
	return h.meta[name][0]
}

// metaPages are the pages that pass a PageMeta: every page in sitemapPaths, and
// the Mandelbrot demos, which are reachable but not listed.
func metaPages() []string {
	return append(append([]string{}, sitemapPaths...), mandelPath.String(), mandelBWPath.String())
}

// Test_pageMeta_pages renders every page that passes a PageMeta and checks that
// its title, description, canonical link and link-preview tags agree and name
// a picture that exists at the size they state.
func Test_pageMeta_pages(t *testing.T) {
	withRealTemplates(t)
	mux := http.NewServeMux()
	for k, v := range handlers {
		mux.HandleFunc(k, v)
	}
	for _, path := range metaPages() {
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequest("GET", path, nil))
		require.Equal(t, http.StatusOK, rr.Code, path)
		h := readHead(t, rr.Body.String())

		require.Len(t, h.titles, 1, "%s: titles", path)
		title := h.titles[0]
		named := strings.HasSuffix(title, " — "+siteName) || strings.HasPrefix(title, siteName+" — ")
		assert.True(t, named, "%s: title %q names the site at neither end", path, title)

		desc := h.one(t, path, "description")
		assert.NotEmpty(t, strings.TrimSpace(desc), path)
		assert.Equal(t, desc, h.one(t, path, "og:description"), path)

		require.Len(t, h.canon, 1, "%s: canonical links", path)
		assert.Equal(t, siteURL+path, h.canon[0], path)
		assert.Equal(t, siteURL+path, h.one(t, path, "og:url"), path)

		assert.Equal(t, "website", h.one(t, path, "og:type"), path)
		assert.Equal(t, siteName, h.one(t, path, "og:site_name"), path)
		ogTitle := h.one(t, path, "og:title")
		assert.NotContains(t, ogTitle, siteName, path)
		assert.Contains(t, title, ogTitle, path)
		assert.Equal(t, "summary_large_image", h.one(t, path, "twitter:card"), path)
		assert.NotEmpty(t, h.one(t, path, "og:image:alt"), path)

		img := h.one(t, path, "og:image")
		require.True(t, strings.HasPrefix(img, siteURL+"/public/images/og/"), "%s: og:image %q", path, img)
		w, hgt := pngSize(t, strings.TrimPrefix(img, siteURL))
		assert.Equal(t, strconv.Itoa(w), h.one(t, path, "og:image:width"), path)
		assert.Equal(t, strconv.Itoa(hgt), h.one(t, path, "og:image:height"), path)
	}
}

// pngSize decodes the PNG served at a /public/images/ path from the repo's
// public folder and returns its size.
func pngSize(t *testing.T, served string) (int, int) {
	t.Helper()
	f, err := os.Open("../.." + served)
	require.NoError(t, err, served)
	defer func() { _ = f.Close() }()
	cfg, err := png.DecodeConfig(f)
	require.NoError(t, err, served)
	return cfg.Width, cfg.Height
}

// Test_previewImages checks every picture a page may name: a 1200 × 630 PNG
// that exists, matches its stated size and has alt text.
func Test_previewImages(t *testing.T) {
	require.Contains(t, previewImages, "", "the site's own picture")
	for name, p := range previewImages {
		assert.Equal(t, 1200, p.Width, name)
		assert.Equal(t, 630, p.Height, name)
		w, h := pngSize(t, p.Path)
		assert.Equal(t, p.Width, w, name)
		assert.Equal(t, p.Height, h, name)
		assert.NotEmpty(t, p.Alt, name)
	}
}

// Test_pageMeta_unindexed checks that a page left out of the index keeps its
// own title and no link-preview tags.
func Test_pageMeta_unindexed(t *testing.T) {
	withRealTemplates(t)
	rr := httptest.NewRecorder()
	indexHandler(rr, httptest.NewRequest("GET", "/post", nil))
	require.Equal(t, http.StatusOK, rr.Code)
	h := readHead(t, rr.Body.String())
	assert.Len(t, h.titles, 1)
	assert.Empty(t, h.canon)
	for name := range h.meta {
		assert.False(t, strings.HasPrefix(name, "og:") || strings.HasPrefix(name, "twitter:"), name)
	}
}

func Test_pageMeta(t *testing.T) {
	m, err := pageMeta("/time-layout", "Go time layouts — The GPL", "What a layout prints.", "time-layout")
	require.NoError(t, err)
	assert.Equal(t, "https://the-gpl.com/time-layout", m.URL())
	assert.Equal(t, "Go time layouts", m.PreviewTitle())
	assert.Equal(t, previewImages["time-layout"], m.Preview)

	m, err = pageMeta("/", "The GPL — updated", "About the site.")
	require.NoError(t, err)
	assert.Equal(t, "updated", m.PreviewTitle())
	assert.Equal(t, previewImages[""], m.Preview, "no image names the site's own")
	assert.Equal(t, "https://the-gpl.com/", m.URL())

	for name, args := range map[string][]string{
		"relative path":  {"modern", "T — The GPL", "D"},
		"no title":       {"/modern", " ", "D"},
		"no description": {"/modern", "T — The GPL", ""},
		"unknown image":  {"/modern", "T — The GPL", "D", "nope"},
		"two images":     {"/modern", "T — The GPL", "D", "", "time-layout"},
	} {
		_, err := pageMeta(args[0], args[1], args[2], args[3:]...)
		assert.ErrorIs(t, err, errPageMeta, name)
	}
}

// Test_chapterPageDescription checks that a chapter page's description counts
// what the page shows, and leaves out drills when there are none.
func Test_chapterPageDescription(t *testing.T) {
	pages, err := chapterPagesData()
	require.NoError(t, err)
	for n, p := range pages {
		assert.Equal(t, chapterPagePath(n), p.Path())
		d := p.Description()
		assert.Contains(t, d, "chapter "+strconv.Itoa(n)+" of The Go Programming Language, "+p.Title+": ")
		assert.Contains(t, d, strconv.Itoa(len(p.Changes))+" changes in Go since the book")
		if len(p.Drills) > 0 {
			assert.Contains(t, d, ", "+strconv.Itoa(len(p.Drills))+" drills with checked output")
		} else {
			assert.NotContains(t, d, "drills", n)
		}
	}
}
