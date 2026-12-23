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
// Add one when a page or feature that readers would care about ships. Date it
// with feedTime, at about the time you commit it, and later than every item
// already served: the feed's Last-Modified is the newest date, so a reader who
// already has that date gets 304 and never sees an item dated earlier.
// Each item's guid is its link plus its date, so a page can be announced again later.
var feedItems = []FeedItem{
	{
		Title:       "Drills for chapter 7",
		Path:        "/chapters/7",
		Description: "Ten drills on interfaces: a Writer that writes less, a String method on a pointer, a flag given twice, interfaces that hold copies, comparing interface values, a nil error that isn't nil, sorting by two keys, http.Error without return, value and pointer error types with errors.AsType (Go 1.26), and the order of cases in a type switch. Every chapter now has ten drills.",
		Published:   feedTime(2026, time.December, 23, 23, 55),
	},
	{
		Title:       "Drills for chapter 6",
		Path:        "/chapters/6",
		Description: "Ten drills on methods: methods on a slice type, a generic method (Go 1.27), methods on a copy, a nil receiver, embedding that doesn't override, two embedded methods with one name, method values, method values in a loop, copying a set, and a getter that leaks.",
		Published:   feedTime(2026, time.December, 23, 23, 40),
	},
	{
		Title:       "Drills for chapter 4",
		Path:        "/chapters/4",
		Description: "Ten drills on composite types: copying an array, appending to part of a slice, nil and empty slices, two appends to one slice, writing to a nil map, changing a struct in a map, struct and pointer keys, a field with the same name, omitempty and omitzero (Go 1.24), and how encoding/json/v2 (Go 1.27) matches names.",
		Published:   feedTime(2026, time.December, 23, 23, 0),
	},
	{
		Title:       "Drills for chapter 3",
		Path:        "/chapters/3",
		Description: "Ten drills on basic types: integers that wrap around, remainders of negative numbers, octal literals with a leading zero, conversions to smaller types, NaN as a map key, bytes and runes in strings, reversing a string, iota, adding 0.1 and 0.2, and integer division.",
		Published:   feedTime(2026, time.December, 23, 19, 5),
	},
	{
		Title:       "Drills for chapter 2",
		Path:        "/chapters/2",
		Description: "Ten drills on program structure: zero values, := that reuses or hides a variable, bool flags, new with a value (Go 1.26), pointers that outlive their variables, tuple assignment, named types and aliases, package initialization order, and a variable named max.",
		Published:   feedTime(2026, time.December, 23, 18, 5),
	},
	{
		Title:       "Drills for chapter 1",
		Path:        "/chapters/1",
		Description: "Ten drills for the tutorial chapter: ranging over slices and integers, missing map keys, printing a map, splitting lines, a line too long for bufio.Scanner, wrong Printf verbs, reading a body twice, and writing an HTTP response in the right order, with the Go 1.22 router compared against Go 1.21.",
		Published:   feedTime(2026, time.December, 23, 18, 0),
	},
	{
		Title:       "Chapter pages remember your drills",
		Path:        "/chapters",
		Description: "Opening a drill's answer now marks the drill done. Each chapter page shows how many of its drills you have done, kept in your browser only, with a button to clear them.",
		Published:   feedTime(2026, time.December, 23, 6, 45),
	},
	{
		Title:       "Go time layouts, explained",
		Path:        "/time-layout",
		Description: "Type a Go time layout such as 2006-01-02 and see what time.Format prints, how Go reads each part of it, likely mistakes, and what time.Parse makes of a value. With every token and every predefined layout.",
		Published:   feedTime(2026, time.December, 23, 1, 50),
	},
	{
		Title:       "Key ideas for every chapter",
		Path:        "/chapters",
		Description: "Each chapter page now opens with seven key ideas: the chapter's main points in a sentence or two each, tagged with the book section, and linked to a drill or a change since the book where one covers the same point.",
		Published:   feedTime(2026, time.December, 23, 0, 10),
	},
	{
		Title:       "A page for every chapter",
		Path:        "/chapters",
		Description: "Chapters 1, 2, 3, 4, 6 and 7 now have pages too, so every chapter card stays on the site. Each shows what changed in Go since the book, the repo's programs with commands checked by running them, links to the site's demos, and questions to ask the tutor.",
		Published:   feedTime(2026, time.December, 23, 0, 5),
	},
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

// feedDate is midnight UTC on the given day. Items before #121 carry a date
// only; keep them as they are, since a new date would change their guid.
func feedDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// feedTime is the given UTC time on the given day. With a time, an item can
// ship on the same day as the one before it without a date in the future.
func feedTime(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, time.UTC)
}

// feedClock is the time the feed is served at; tests replace it.
var feedClock = time.Now

// feedModified is when the feed last changed: the newest item's date, but no
// later than now. RFC 9110 section 8.8.2.1 forbids a Last-Modified later than
// the response, and says to send the response time instead.
func feedModified(items []FeedItem, now time.Time) time.Time {
	if len(items) == 0 {
		return time.Time{}
	}
	if newest := items[0].Published; newest.Before(now) {
		return newest
	}
	return now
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

// feedGUID identifies an item: its link plus its publication date, and its
// time when it has one, so items dated with feedDate keep their guids.
func feedGUID(it FeedItem) string {
	t := it.Published.UTC()
	id := t.Format("2006-01-02")
	if t.Hour() != 0 || t.Minute() != 0 {
		id = t.Format("2006-01-02T15:04") + "Z"
	}
	return siteURL + it.Path + "#" + id
}

// renderFeed returns the RSS document for items, which must be newest first.
// built is the channel's lastBuildDate; a zero built leaves it out.
func renderFeed(items []FeedItem, built time.Time) ([]byte, error) {
	ch := rssChannel{
		Title:       "the-gpl.com",
		Link:        siteURL + "/",
		Description: "Updates to the-gpl.com, a companion to The Go Programming Language by Donovan and Kernighan.",
		Language:    "en",
		AtomLink:    atomLink{Href: siteURL + feedXML, Rel: "self", Type: "application/rss+xml"},
	}
	if !built.IsZero() {
		ch.LastBuildDate = built.UTC().Format(time.RFC1123Z)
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

// feedHandler serves /feed.xml. Last-Modified is the newest item's date, or
// the response time while that date is in the future, so a reader that sends
// If-Modified-Since gets 304 until a new item ships.
func feedHandler(w http.ResponseWriter, r *http.Request) {
	modified := feedModified(feedItems, feedClock())
	body, err := renderFeed(feedItems, modified)
	if err != nil {
		slog.Error("feedHandler: render failed", "err", err)
		http.Error(w, "feed unavailable", http.StatusInternalServerError)
		return
	}
	serveXML(w, r, "application/rss+xml; charset=utf-8", modified, body)
}
