package web

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func get(t *testing.T, h http.HandlerFunc, method, path string, header http.Header) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	for k, v := range header {
		req.Header[k] = v
	}
	rec := httptest.NewRecorder()
	h(rec, req)
	return rec
}

// Test_sitemapHandler checks /sitemap.xml lists every page in sitemapPaths as
// an absolute URL, and not the request inspector.
func Test_sitemapHandler(t *testing.T) {
	rec := get(t, sitemapHandler, http.MethodGet, sitemapXML, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/xml; charset=utf-8", rec.Header().Get("Content-Type"))
	body := rec.Body.String()
	assert.True(t, strings.HasPrefix(body, xml.Header), "starts with the XML declaration")
	assert.Contains(t, body, `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)

	var set sitemapURLSet
	require.NoError(t, xml.Unmarshal(rec.Body.Bytes(), &set))
	var locs []string
	for _, u := range set.URLs {
		locs = append(locs, u.Loc)
	}
	var want []string
	for _, p := range sitemapPaths {
		want = append(want, "https://the-gpl.com"+p)
	}
	assert.Equal(t, want, locs)
	assert.NotContains(t, body, "/post")
	assert.NotContains(t, body, "/index")
}

// Test_sitemapPaths_registered checks every listed page is served, and listed once.
func Test_sitemapPaths_registered(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range sitemapPaths {
		_, ok := handlers[p]
		assert.True(t, ok, "sitemap lists %s, which has no handler", p)
		assert.False(t, seen[p], "sitemap lists %s twice", p)
		seen[p] = true
	}
	_, ok := handlers[sitemapXML]
	assert.True(t, ok)
	_, ok = handlers[feedXML]
	assert.True(t, ok)
}

// Test_feedItems checks the feed data: newest first, unique ids, every link a
// served page, and nothing left blank.
func Test_feedItems(t *testing.T) {
	require.NotEmpty(t, feedItems)
	guids := map[string]bool{}
	for i, it := range feedItems {
		assert.NotEmpty(t, it.Title, "item %d", i)
		assert.NotEmpty(t, it.Description, "item %d", i)
		_, ok := handlers[it.Path]
		assert.True(t, ok, "item %q links to %s, which has no handler", it.Title, it.Path)
		g := feedGUID(it)
		assert.False(t, guids[g], "duplicate guid %s", g)
		guids[g] = true
		// Strictly older: Last-Modified is the newest item's date, so a new item
		// that shares that date reaches no reader who already got a 304 for it.
		if i > 0 {
			assert.True(t, it.Published.Before(feedItems[i-1].Published),
				"item %q is not older than the one before it; keep newest first, and date a same-day item with feedTime", it.Title)
		}
	}
}

// setFeedClock serves the feed as if it were now for the rest of the test.
func setFeedClock(t *testing.T, now time.Time) {
	t.Helper()
	old := feedClock
	feedClock = func() time.Time { return now }
	t.Cleanup(func() { feedClock = old })
}

// Test_feedHandler checks the RSS document and its headers.
func Test_feedHandler(t *testing.T) {
	setFeedClock(t, feedItems[0].Published.Add(48*time.Hour))
	rec := get(t, feedHandler, http.MethodGet, feedXML, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/rss+xml; charset=utf-8", rec.Header().Get("Content-Type"))
	assert.Equal(t, feedItems[0].Published.UTC().Format(http.TimeFormat), rec.Header().Get("Last-Modified"))

	body := rec.Body.String()
	assert.True(t, strings.HasPrefix(body, xml.Header))
	assert.Contains(t, body, `<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">`)
	assert.Contains(t, body, `<atom:link href="https://the-gpl.com/feed.xml" rel="self" type="application/rss+xml"></atom:link>`)
	// Checked on the raw text: the decoder below would also match <atom:link>
	// against a plain "link" field.
	assert.Contains(t, body, "<link>https://the-gpl.com/</link>")

	var doc struct {
		Channel struct {
			Title         string `xml:"title"`
			LastBuildDate string `xml:"lastBuildDate"`
			Items         []struct {
				Title   string `xml:"title"`
				Link    string `xml:"link"`
				GUID    string `xml:"guid"`
				PubDate string `xml:"pubDate"`
			} `xml:"item"`
		} `xml:"channel"`
	}
	require.NoError(t, xml.Unmarshal(rec.Body.Bytes(), &doc))
	ch := doc.Channel
	assert.Equal(t, "the-gpl.com", ch.Title)
	require.Len(t, ch.Items, len(feedItems))
	assert.Equal(t, ch.Items[0].PubDate, ch.LastBuildDate)
	for i, it := range ch.Items {
		assert.Equal(t, "https://the-gpl.com"+feedItems[i].Path, it.Link)
		assert.Equal(t, feedGUID(feedItems[i]), it.GUID)
		published, err := time.Parse(time.RFC1123Z, it.PubDate)
		require.NoError(t, err, "pubDate must be RFC 1123 with a numeric zone")
		assert.True(t, published.Equal(feedItems[i].Published))
	}
}

// Test_feedHandler_futureItem checks an item dated after the response time
// gives the response time as Last-Modified and lastBuildDate (RFC 9110
// section 8.8.2.1), and that a reader holding that date gets 304.
func Test_feedHandler_futureItem(t *testing.T) {
	now := feedItems[0].Published.Add(-19*time.Hour - 23*time.Minute - 15*time.Second)
	setFeedClock(t, now)
	rec := get(t, feedHandler, http.MethodGet, feedXML, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, now.UTC().Format(http.TimeFormat), rec.Header().Get("Last-Modified"))
	assert.Contains(t, rec.Body.String(), "<lastBuildDate>"+now.UTC().Format(time.RFC1123Z)+"</lastBuildDate>")

	since := rec.Header().Get("Last-Modified")
	rec = get(t, feedHandler, http.MethodGet, feedXML, http.Header{"If-Modified-Since": {since}})
	assert.Equal(t, http.StatusNotModified, rec.Code)
}

// Test_feedHandler_notModified checks a reader that already has the newest
// item gets 304 and no body, and one with an older copy gets the feed.
func Test_feedHandler_notModified(t *testing.T) {
	setFeedClock(t, feedItems[0].Published.Add(time.Hour))
	since := get(t, feedHandler, http.MethodGet, feedXML, nil).Header().Get("Last-Modified")
	rec := get(t, feedHandler, http.MethodGet, feedXML, http.Header{"If-Modified-Since": {since}})
	assert.Equal(t, http.StatusNotModified, rec.Code)
	assert.Empty(t, rec.Body.String())

	older := feedItems[1].Published.UTC().Format(http.TimeFormat)
	rec = get(t, feedHandler, http.MethodGet, feedXML, http.Header{"If-Modified-Since": {older}})
	assert.Equal(t, http.StatusOK, rec.Code)
}

// Test_feedModified checks the newest item's date is used unless it is later
// than now.
func Test_feedModified(t *testing.T) {
	day := feedDate(2026, time.December, 23)
	items := []FeedItem{{Published: day}, {Published: day.Add(-24 * time.Hour)}}
	assert.Equal(t, day, feedModified(items, day.Add(time.Hour)), "past")
	assert.Equal(t, day, feedModified(items, day), "now")
	now := day.Add(-19 * time.Hour)
	assert.Equal(t, now, feedModified(items, now), "future")
	assert.True(t, feedModified(nil, now).IsZero(), "empty")
}

// Test_feedGUID checks a dated item keeps its date-only guid and a timed item
// adds its time, so two items for one page on one day differ.
func Test_feedGUID(t *testing.T) {
	assert.Equal(t, "https://the-gpl.com/chapters#2026-12-23",
		feedGUID(FeedItem{Path: "/chapters", Published: feedDate(2026, time.December, 23)}))
	assert.Equal(t, "https://the-gpl.com/chapters#2026-12-23T17:05Z",
		feedGUID(FeedItem{Path: "/chapters", Published: feedTime(2026, time.December, 23, 17, 5)}))
}

func Test_feedHandler_head(t *testing.T) {
	rec := get(t, feedHandler, http.MethodHead, feedXML, nil)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Empty(t, rec.Body.String())
	assert.NotEmpty(t, rec.Header().Get("Content-Length"))
}

func Test_renderFeed_empty(t *testing.T) {
	out, err := renderFeed(nil, time.Time{})
	require.NoError(t, err)
	assert.NotContains(t, string(out), "<lastBuildDate>")
	assert.NotContains(t, string(out), "<item>")
}

// Test_requestInspector_noindex checks the pages that echo the request back
// tell search engines not to index them.
func Test_requestInspector_noindex(t *testing.T) {
	for _, p := range []string{"/post", "/index"} {
		rec := get(t, handlers[p], http.MethodGet, p, nil)
		assert.Equal(t, "noindex", rec.Header().Get("X-Robots-Tag"), p)
	}
}

// Test_robotsTxt_pointsToSitemap checks robots.txt names the generated sitemap.
func Test_robotsTxt_pointsToSitemap(t *testing.T) {
	data, err := os.ReadFile("../../public/robots.txt")
	require.NoError(t, err)
	assert.Contains(t, string(data), "\nSitemap: "+siteURL+sitemapXML+"\n")
}

// Test_head_linksFeed checks every page's <head> advertises the feed.
func Test_head_linksFeed(t *testing.T) {
	data, err := os.ReadFile("../../public/templates/head.gohtml")
	require.NoError(t, err)
	assert.Contains(t, string(data), `<link rel="alternate" type="application/rss+xml" title="the-gpl.com updates" href="`+feedXML+`">`)
}

// Test_footerFeedLink checks that every indexed page shows a link to the RSS
// feed that a person can click, not only the <link rel="alternate"> in the
// head that feed readers use (#140).
func Test_footerFeedLink(t *testing.T) {
	withRealTemplates(t)
	mux := http.NewServeMux()
	for k, v := range handlers {
		mux.HandleFunc(k, v)
	}
	for _, path := range sitemapPaths {
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequest("GET", path, nil))
		require.Equal(t, http.StatusOK, rr.Code, path)
		assert.Contains(t, rr.Body.String(), `<a href="`+feedXML+`" type="application/rss+xml">RSS feed</a>`, path)
	}
}
