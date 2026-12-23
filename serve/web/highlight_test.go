package web

import (
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/opendroid/the-gpl/drills"
	"github.com/opendroid/the-gpl/modern"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// hlSpan matches the tags highlightGo adds, and nothing else.
var hlSpan = regexp.MustCompile(`<span class="hl-[kcsnft]">|</span>`)

// plainText is what a browser shows for highlighted code, and so what the
// copy button copies: the spans removed and the escapes undone.
func plainText(t *testing.T, h string) string {
	t.Helper()
	bare := hlSpan.ReplaceAllString(h, "")
	require.NotContains(t, bare, "<", "a tag other than a highlight span, or an unescaped <")
	return html.UnescapeString(bare)
}

// Test_highlightGo_roundTrip checks that every program the site shows comes
// back exactly from its highlighted HTML, so what is copied is what ran.
func Test_highlightGo_roundTrip(t *testing.T) {
	var srcs []string
	ds, err := drills.Load()
	require.NoError(t, err)
	for _, d := range ds {
		srcs = append(srcs, d.Code)
	}
	changes, err := modern.Changes()
	require.NoError(t, err)
	for _, c := range changes {
		if c.Code != "" {
			srcs = append(srcs, c.Code)
		}
	}
	require.Greater(t, len(srcs), 50)
	srcs = append(srcs,
		"if a < b && c > d { s := `<b>&amp;</b>` }", // text that is markup
		"s := \"unterminated\nx := 'ab'\n/* open comment",
		"x := 1 + 2i // é, 世界\n\tvar Ünicode = 0x_1F",
		"\r\nfunc f() {\r\n\treturn `a\r\nb`\r\n}\r\n", // the scanner drops \r from raw strings
		"",
	)
	for _, src := range srcs {
		assert.Equal(t, src, plainText(t, string(highlightGo(src))))
	}
}

// Test_highlightGo_classes checks the class of each kind of token, on the
// program from the screenshot that asked for these colors.
func Test_highlightGo_classes(t *testing.T) {
	src := `package main

import (
	"errors"
	"sync/atomic"
)

var loads atomic.Int32

// loadConfig runs once.
var loadConfig = sync.OnceValues(func() (map[string]string, error) {
	loads.Add(1)
	return nil, errors.New("config.json: not found")
})

func (c celsius) String() string { return string(rune(c)) + fmt.Sprint(len(x), 'x', 2.5, true) }
`
	got := string(highlightGo(src))
	for _, want := range []string{
		`<span class="hl-k">package</span> <span class="hl-t">main</span>`,
		`<span class="hl-k">import</span> (`,
		`<span class="hl-s">&#34;errors&#34;</span>`,
		`<span class="hl-k">var</span> loads atomic.<span class="hl-t">Int32</span>`,
		`<span class="hl-c">// loadConfig runs once.</span>`,
		`sync.<span class="hl-f">OnceValues</span>(<span class="hl-k">func</span>() (<span class="hl-k">map</span>[<span class="hl-k">string</span>]<span class="hl-k">string</span>, <span class="hl-k">error</span>)`,
		`loads.<span class="hl-f">Add</span>(<span class="hl-n">1</span>)`,
		`<span class="hl-k">return</span> <span class="hl-n">nil</span>, errors.<span class="hl-f">New</span>(`,
		`<span class="hl-k">func</span> (c celsius) <span class="hl-f">String</span>() <span class="hl-k">string</span>`,
		`<span class="hl-k">string</span>(<span class="hl-k">rune</span>(c))`, // conversions read as types
		`fmt.<span class="hl-f">Sprint</span>(<span class="hl-f">len</span>(x), <span class="hl-s">&#39;x&#39;</span>, <span class="hl-n">2.5</span>, <span class="hl-n">true</span>)`,
	} {
		assert.Contains(t, got, want)
	}
	assert.NotContains(t, got, `hl-t">loads`, "a local name stays plain")
	assert.NotContains(t, got, `hl-t">atomic`, "a package qualifier stays plain")
}

// Test_codeBox_pages checks that each drill and each /modern example is shown
// highlighted, with a copy button that stays hidden until the script finds
// the Clipboard API.
func Test_codeBox_pages(t *testing.T) {
	withRealTemplates(t)
	const button = `<button type="button" class="code-copy" aria-label="Copy the code" title="Copy the code" hidden>`
	ds, err := drills.Load()
	require.NoError(t, err)
	for _, ch := range []int{5, 8, 9} {
		n := 0
		for _, d := range ds {
			if d.Chapter == ch {
				n++
			}
		}
		body := serve(t, chapterHandler(ch), chapterPagePath(ch)).Body.String()
		assert.Equal(t, n, strings.Count(body, button), "chapter %d: one button per drill", ch)
		assert.Contains(t, body, `<span class="hl-k">package</span> <span class="hl-t">main</span>`)
		assert.NotContains(t, body, "code-box-strip")
		assert.Contains(t, body, `btn.hidden = false;`)
		assert.Contains(t, body, `navigator.clipboard.writeText(box.querySelector('code').textContent)`)
	}
	changes, err := modern.Changes()
	require.NoError(t, err)
	n := 0
	for _, c := range changes {
		if c.Code != "" {
			n++
		}
	}
	body := serve(t, modernHandler, "/modern").Body.String()
	assert.Equal(t, n, strings.Count(body, button))
	assert.Equal(t, n, strings.Count(body, `<div class="code-box">`)+strings.Count(body, `<div class="code-box code-box-strip">`))
	assert.Contains(t, body, `class="hl-k">func</span>`)
}

// Test_newCodeBox checks when the label and button get a strip of their own.
func Test_newCodeBox(t *testing.T) {
	for _, tc := range []struct {
		src   string
		strip bool
	}{
		{"package main\n\nfunc main() {}\n", false},
		{"func ExampleCut() {\n}", true}, // 19 columns
		{"x := 1234567890123", false},    // 18 columns
		{"\t\t\t\tx := 12345", true},     // tabs count to the next multiple of 4: 16 + 10
		{"", false},
	} {
		b := newCodeBox(tc.src)
		assert.Equal(t, tc.strip, b.Strip, "%q", tc.src)
		assert.Equal(t, highlightGo(tc.src), b.HTML)
	}
	ds, err := drills.Load()
	require.NoError(t, err)
	for _, d := range ds {
		assert.False(t, newCodeBox(d.Code).Strip, "drill %s: the label sits beside its first line", d.ID)
	}
}
