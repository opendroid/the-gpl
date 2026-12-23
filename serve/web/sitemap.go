package web

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// siteURL is the site's canonical origin. The sitemap and the feed need
// absolute URLs.
const siteURL = "https://the-gpl.com"

// sitemapPaths are the pages search engines should index. Each must be a key of
// handlers; Test_sitemapPaths_registered checks. The request inspector (/post,
// /index) is left out on purpose and is served with X-Robots-Tag: noindex.
//
// There is no lastmod, changefreq or priority: Google ignores the last two and
// uses lastmod only when it is consistently accurate, and the site does not
// track when each page last changed.
var sitemapPaths = []string{
	"/",
	"/chapters",
	"/chapters/1",
	"/chapters/2",
	"/chapters/3",
	"/chapters/4",
	"/chapters/5",
	"/chapters/6",
	"/chapters/7",
	"/chapters/8",
	"/chapters/9",
	"/modern",
	"/time-layout",
	"/ask-page",
	"/demos",
	"/lis",
	"/sinc",
	"/egg",
	"/valley",
	"/sq",
	"/about",
}

// sitemapURLSet is the <urlset> root of a sitemap (sitemaps.org protocol 0.9).
type sitemapURLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc string `xml:"loc"`
}

// renderSitemap returns the sitemap document listing paths under siteURL.
func renderSitemap(paths []string) ([]byte, error) {
	set := sitemapURLSet{Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	for _, p := range paths {
		set.URLs = append(set.URLs, sitemapURL{Loc: siteURL + p})
	}
	return marshalXML(set)
}

// sitemapHandler serves /sitemap.xml.
func sitemapHandler(w http.ResponseWriter, r *http.Request) {
	body, err := renderSitemap(sitemapPaths)
	if err != nil {
		slog.Error("sitemapHandler: render failed", "err", err)
		http.Error(w, "sitemap unavailable", http.StatusInternalServerError)
		return
	}
	serveXML(w, r, "application/xml; charset=utf-8", time.Time{}, body)
}

// marshalXML encodes v as an indented XML document with the XML declaration.
func marshalXML(v any) ([]byte, error) {
	out, err := xml.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal xml: %w", err)
	}
	return append([]byte(xml.Header), append(out, '\n')...), nil
}

// serveXML writes body with contentType. http.ServeContent handles HEAD, Range
// and, when modified is not zero, Last-Modified and If-Modified-Since (304).
func serveXML(w http.ResponseWriter, r *http.Request, contentType string, modified time.Time, body []byte) {
	w.Header().Set("Content-Type", contentType)
	setCacheControl(w, maxAgeSiteFiles)
	http.ServeContent(w, r, "", modified, bytes.NewReader(body))
}
