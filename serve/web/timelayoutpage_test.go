package web

import (
	"html"
	"html/template"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendroid/the-gpl/timelayout"
)

// layoutNow is the "now" the tests format layouts at.
var layoutNow = time.Date(2027, time.January, 11, 18, 30, 0, 0, time.FixedZone("CET", 60*60))

// getLayout serves path from the time layout page, with the real templates.
func getLayout(t *testing.T, path string) (int, http.Header, string) {
	t.Helper()
	withRealTemplates(t)
	rr := serve(t, timeLayoutHandler(func() time.Time { return layoutNow }), path)
	return rr.Code, rr.Header(), rr.Body.String()
}

// layoutQuery returns the page's path for a layout and a value.
func layoutQuery(layout, value string) string {
	q := url.Values{"layout": {layout}}
	if value != "" {
		q.Set("value", value)
	}
	return timeLayoutPath + "?" + q.Encode()
}

func Test_timeLayout_default(t *testing.T) {
	code, h, body := getLayout(t, timeLayoutPath)
	require.Equal(t, http.StatusOK, code)
	assert.Empty(t, h.Get("X-Robots-Tag"), "the plain page is indexed")
	assert.Contains(t, body, `<link rel="canonical" href="https://the-gpl.com/time-layout">`)
	assert.Contains(t, body, `name="layout" value="`+defaultLayout+`"`)
	assert.Contains(t, body, "<code>Saturday, March 7, 2026 at 9:05am (PST)</code>")
	assert.Contains(t, body, "<code>Monday, January 11, 2027 at 5:30pm (UTC)</code>", "now is shown in UTC")
	assert.Contains(t, body, "<code>Sat Mar 7 09:05:03.1234 PST 2026</code>", "the sample time")
	assert.Equal(t, len(timelayout.Split(defaultLayout)), strings.Count(body, `<li class="tl-piece`))
	assert.NotContains(t, body, `class="tl-hints"`, "the default layout has no mistakes")
	assert.NotContains(t, body, "Parsing the value")

	for _, tok := range timelayout.Tokens() {
		assert.Contains(t, body, "<tr><td><code>"+template.HTMLEscapeString(tok.Text)+"</code></td><td>"+tok.Meaning+"</td>", tok.Text)
	}
	links := map[string]string{} // constant name to the layout its link loads
	for _, m := range predefinedLink.FindAllStringSubmatch(body, -1) {
		u, err := url.Parse(html.UnescapeString(m[1]))
		require.NoError(t, err)
		links[m[2]] = u.Query().Get("layout")
	}
	require.Len(t, links, len(timelayout.Predefined))
	for _, n := range timelayout.Predefined {
		assert.Equal(t, n.Layout, links[n.Name], n.Name)
	}
}

// predefinedLink matches a predefined layout's link and its constant's name.
var predefinedLink = regexp.MustCompile(`<a href="(/time-layout\?layout=[^"]*)"><code>time\.(\w+)</code></a>`)

func Test_timeLayout_layout(t *testing.T) {
	code, h, body := getLayout(t, layoutQuery(time.RFC3339, ""))
	require.Equal(t, http.StatusOK, code)
	assert.Equal(t, "noindex", h.Get("X-Robots-Tag"))
	assert.Contains(t, body, "<code>2026-03-07T09:05:03-08:00</code>")
	assert.Contains(t, body, "<code>2027-01-11T17:30:00Z</code>")
	assert.Contains(t, hlSpan.ReplaceAllString(body, ""), `t.Format(&#34;2006-01-02T15:04:05Z07:00&#34;) // same as t.Format(time.RFC3339)`)
	assert.Contains(t, body, `t.<span class="hl-f">Format</span>(<span class="hl-s">&#34;2006-01-02T15:04:05Z07:00&#34;</span>)`, "highlighted")
	assert.Contains(t, body, `<code class="tl-in">Z07:00</code>`)
	assert.Contains(t, body, `<span class="tl-kind">Time zone</span>`)
}

func Test_timeLayout_hints(t *testing.T) {
	_, _, body := getLayout(t, layoutQuery("yyyy-MM-dd", ""))
	assert.Contains(t, body, "<li><code>yyyy</code> is printed as it is. For the year, four digits, write <code>2006</code>.</li>")
	assert.Contains(t, body, `<li class="tl-piece tl-literal">`)
	assert.Contains(t, body, `<span class="tl-kind">as is</span>`)

	_, _, body = getLayout(t, layoutQuery("Jan _2 15:04", ""))
	assert.Contains(t, body, `<code class="tl-in">␣</code>`, "a space is shown")
	assert.Contains(t, body, `<code class="tl-in">_2</code>
                    <span class="tl-arrow" aria-hidden="true">&darr;</span>
                    <code class="tl-printed">␣7</code>`, "padding is shown")
}

func Test_timeLayout_parse(t *testing.T) {
	_, _, body := getLayout(t, layoutQuery(time.DateOnly, "2026-03-07"))
	assert.Contains(t, body, "Parsing the value")
	assert.Contains(t, hlSpan.ReplaceAllString(body, ""), `t, err := time.Parse(&#34;2006-01-02&#34;, &#34;2026-03-07&#34;)`)
	assert.Contains(t, body, "<code>Sat Mar 7 00:00:00 UTC 2026</code>")
	assert.Contains(t, body, "<code>2026-03-07T00:00:00Z</code>")

	_, err := time.Parse(time.DateOnly, "March 7")
	require.Error(t, err)
	_, _, body = getLayout(t, layoutQuery(time.DateOnly, "March 7"))
	assert.Contains(t, body, `<p class="tl-message">`+template.HTMLEscapeString(err.Error())+`</p>`)
}

func Test_timeLayout_refuses(t *testing.T) {
	long := strings.Repeat("é", timelayout.MaxRunes+1)
	tests := []struct {
		name, path string
		code       int
		message    string
	}{
		{"layout too long", layoutQuery(long, ""), http.StatusBadRequest, "can each be up to 100 characters"},
		{"value too long", layoutQuery(time.DateOnly, long), http.StatusBadRequest, "can each be up to 100 characters"},
		{"not UTF-8", timeLayoutPath + "?layout=%ff", http.StatusBadRequest, "must be UTF-8 text"},
		{"empty layout", timeLayoutPath + "?layout=", http.StatusOK, "Type a layout"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, _, body := getLayout(t, tt.path)
			assert.Equal(t, tt.code, code)
			assert.Contains(t, body, tt.message)
			assert.NotContains(t, body, `class="tl-results"`)
			assert.NotContains(t, body, "éé", "a refused value is not echoed")
			assert.Contains(t, body, `id="tokens"`, "the reference is still shown")
		})
	}
	code, _, _ := getLayout(t, layoutQuery(strings.Repeat("é", timelayout.MaxRunes), ""))
	assert.Equal(t, http.StatusOK, code, "the limit counts characters, not bytes")
}

func Test_timeLayout_escapes(t *testing.T) {
	_, _, body := getLayout(t, layoutQuery(`<script>alert(1)</script>`, `"><b>`))
	assert.NotContains(t, body, "<script>alert")
	assert.NotContains(t, body, `"><b>`)
	assert.Contains(t, body, "&lt;script&gt;")
}

func Test_timeLayout_route(t *testing.T) {
	assert.Contains(t, handlers, timeLayoutPath)
	assert.Contains(t, sitemapPaths, timeLayoutPath)
	withRealTemplates(t)
	assert.Contains(t, serve(t, demosHandler, "/demos").Body.String(), `<a class="demo-card" href="/time-layout">`)
}
