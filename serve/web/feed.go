package web

import (
	"encoding/xml"
	"log/slog"
	"net/http"
	"time"
)

// FeedItem is one entry in the site's RSS feed at /feed.xml.
type FeedItem struct {
	Title       string
	Path        string // site-relative link, such as "/ask-page"
	Description string
	Published   time.Time
}

// feedItems are site updates, newest first; Test_feedItems checks the order.
// Add one when a page or feature that readers would care about ships, dated
// after every item already served: the feed's Last-Modified is the newest
// date, so an item that shares it never reaches a reader who already got it.
// Each item's guid is its link plus its date, so a page can be announced again later.
var feedItems = []FeedItem{
	{
		Title:       "Chapter pages for chapters 5, 8 and 9",
		Path:        "/chapters",
		Description: "Pages for Functions, Goroutines and Channels, and Concurrency with Shared Variables: what changed in Go since the book, drills whose output is checked by running them, the repo's programs with commands to run them, and questions to ask the tutor.",
		Published:   feedDate(2026, time.December, 23),
	},
	{
		Title:       "Modern Go: what changed since the book",
		Path:        "/modern",
		Description: "46 changes to Go since the book's Go 1.5, filed under its chapters. Each names the release that brought it and comes with an example that go test runs.",
		Published:   feedDate(2026, time.December, 22),
	},
	{
		Title:       "The AI tutor covers chapter 4",
		Path:        "/ask-page",
		Description: "Pick Chapter 4 on the tutor page to ask about arrays, slices, maps, structs and JSON, with suggested questions to start from.",
		Published:   feedDate(2026, time.December, 21),
	},
	{
		Title:       "Chapter-aware suggestions on the tutor page",
		Path:        "/ask-page",
		Description: "Choose a chapter and the tutor page suggests questions about it. A question asked before is answered straight from the cache.",
		Published:   feedDate(2026, time.August, 2),
	},
	{
		Title:       "A new look, with Home and Demos pages",
		Path:        "/demos",
		Description: "The site has a lighter design. The Demos page collects the book's graphics programs: the Lissajous figure from chapter 1 and the 3-D surfaces from chapter 3.",
		Published:   feedDate(2026, time.July, 22),
	},
	{
		Title:       "Chapters page and an AI tutor for the book",
		Path:        "/chapters",
		Description: "The Chapters page lists the book's nine chapters with links to this repository's code for each. The AI tutor answers Go questions the way the book teaches them.",
		Published:   feedDate(2026, time.July, 20),
	},
}

// feedDate is midnight UTC on the given day. Feed items carry a date, not a time.
func feedDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// rssDoc is an RSS 2.0 document, with the Atom self link feed validators ask for.
type rssDoc struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	AtomNS  string     `xml:"xmlns:atom,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title         string    `xml:"title"`
	Link          string    `xml:"link"`
	Description   string    `xml:"description"`
	Language      string    `xml:"language"`
	LastBuildDate string    `xml:"lastBuildDate,omitempty"`
	AtomLink      atomLink  `xml:"atom:link"`
	Items         []rssItem `xml:"item"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
}

type rssItem struct {
	Title       string  `xml:"title"`
	Link        string  `xml:"link"`
	GUID        rssGUID `xml:"guid"`
	PubDate     string  `xml:"pubDate"`
	Description string  `xml:"description"`
}

type rssGUID struct {
	IsPermaLink string `xml:"isPermaLink,attr"`
	Value       string `xml:",chardata"`
}

// feedGUID identifies an item: its link plus its publication date.
func feedGUID(it FeedItem) string {
	return siteURL + it.Path + "#" + it.Published.UTC().Format("2006-01-02")
}

// renderFeed returns the RSS document for items, which must be newest first.
func renderFeed(items []FeedItem) ([]byte, error) {
	ch := rssChannel{
		Title:       "the-gpl.com",
		Link:        siteURL + "/",
		Description: "Updates to the-gpl.com, a companion to The Go Programming Language by Donovan and Kernighan.",
		Language:    "en",
		AtomLink:    atomLink{Href: siteURL + feedXML, Rel: "self", Type: "application/rss+xml"},
	}
	if len(items) > 0 {
		ch.LastBuildDate = items[0].Published.UTC().Format(time.RFC1123Z)
	}
	for _, it := range items {
		ch.Items = append(ch.Items, rssItem{
			Title:       it.Title,
			Link:        siteURL + it.Path,
			GUID:        rssGUID{IsPermaLink: "false", Value: feedGUID(it)},
			PubDate:     it.Published.UTC().Format(time.RFC1123Z),
			Description: it.Description,
		})
	}
	return marshalXML(rssDoc{Version: "2.0", AtomNS: "http://www.w3.org/2005/Atom", Channel: ch})
}

// feedHandler serves /feed.xml. Last-Modified is the newest item's date, so a
// reader that sends If-Modified-Since gets 304 until a new item ships.
func feedHandler(w http.ResponseWriter, r *http.Request) {
	body, err := renderFeed(feedItems)
	if err != nil {
		slog.Error("feedHandler: render failed", "err", err)
		http.Error(w, "feed unavailable", http.StatusInternalServerError)
		return
	}
	var modified time.Time
	if len(feedItems) > 0 {
		modified = feedItems[0].Published
	}
	serveXML(w, r, "application/rss+xml; charset=utf-8", modified, body)
}
