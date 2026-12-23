package web

import (
	"errors"
	"fmt"
	"strings"
)

// siteName is the name link previews show for the site (og:site_name), and the
// suffix of page titles.
const siteName = "The GPL"

// previewImage is a picture link previews show for a page: a 1200 × 630 PNG
// under public/images/og/, rendered from the HTML in tools/ogimage.
type previewImage struct {
	Path   string // served path, such as "/public/images/og/the-gpl.png"
	Alt    string // what the picture shows, for og:image:alt
	Width  int
	Height int
}

// URL is the picture's absolute URL.
func (p previewImage) URL() string { return siteURL + p.Path }

// previewImages are the pictures a page may name; "" is the site's own.
var previewImages = map[string]previewImage{
	"": {
		Path:   "/public/images/og/the-gpl.png",
		Alt:    "The GPL: The Go Programming Language, updated for modern Go. A counting loop as written in Go 1.5, and as for i := range n in Go 1.22 and later.",
		Width:  1200,
		Height: 630,
	},
	"time-layout": {
		Path:   "/public/images/og/time-layout.png",
		Alt:    "Go time layouts, explained. The layout yyyy-MM-dd prints yyyy-MM-dd as it is; 2006-01-02 prints 2026-03-07.",
		Width:  1200,
		Height: 630,
	},
}

// PageMeta describes a page to search engines and link previews. The shared
// head template renders it as the page's <title>, meta description, canonical
// link, Open Graph tags and Twitter card, so a page can't have one without the
// others. Every page in sitemapPaths passes one (Test_pageMeta_pages).
type PageMeta struct {
	Path        string // the page's path, such as "/modern"
	Title       string // the whole <title>, which names the site at its start or end
	Description string // the meta description, also og:description
	Preview     previewImage
}

// URL is the page's canonical URL, also og:url.
func (m PageMeta) URL() string { return siteURL + m.Path }

// PreviewTitle is the title without the site's name, which og:site_name
// carries, for og:title: a title ending in " — The GPL" loses that ending, and
// the home page's "The GPL — ..." loses its start.
func (m PageMeta) PreviewTitle() string {
	t := strings.TrimSuffix(m.Title, " — "+siteName)
	return strings.TrimPrefix(t, siteName+" — ")
}

// errPageMeta reports a page that passes incomplete metadata.
var errPageMeta = errors.New("page meta")

// pageMeta is the template func "meta": meta PATH TITLE DESCRIPTION [IMAGE],
// where IMAGE names one of previewImages. It fails the page's render on a
// missing field or an unknown image, so a mistake shows in tests, not in a
// preview card.
func pageMeta(path, title, description string, image ...string) (PageMeta, error) {
	switch {
	case !strings.HasPrefix(path, "/"):
		return PageMeta{}, fmt.Errorf("%w: path %q must start with /", errPageMeta, path)
	case strings.TrimSpace(title) == "":
		return PageMeta{}, fmt.Errorf("%w: %s has no title", errPageMeta, path)
	case strings.TrimSpace(description) == "":
		return PageMeta{}, fmt.Errorf("%w: %s has no description", errPageMeta, path)
	case len(image) > 1:
		return PageMeta{}, fmt.Errorf("%w: %s names %d images", errPageMeta, path, len(image))
	}
	name := ""
	if len(image) == 1 {
		name = image[0]
	}
	img, ok := previewImages[name]
	if !ok {
		return PageMeta{}, fmt.Errorf("%w: %s names unknown image %q", errPageMeta, path, name)
	}
	return PageMeta{Path: path, Title: title, Description: description, Preview: img}, nil
}

// Path is the chapter page's path, such as "/chapters/8".
func (d *ChapterPageData) Path() string { return chapterPagePath(d.Number) }

// Description is the chapter page's meta description, counted from what the
// page shows.
func (d *ChapterPageData) Description() string {
	drills := ""
	if n := len(d.Drills); n > 0 {
		drills = fmt.Sprintf(", %d drills with checked output", n)
	}
	return fmt.Sprintf("A companion to chapter %d of The Go Programming Language, %s: %d changes in Go since the book%s, and programs from the repo to run.",
		d.Number, d.Title, len(d.Changes), drills)
}
