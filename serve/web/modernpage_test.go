package web

import (
	"html/template"
	"net/http"
	"os"
	"path"
	"testing"

	"github.com/opendroid/the-gpl/modern"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test_modernHandler renders /modern with the real templates and checks every
// change is on it, with its code and its release-notes link.
func Test_modernHandler(t *testing.T) {
	withRealTemplates(t)
	rr := serve(t, modernHandler, "/modern")
	require.Equal(t, http.StatusOK, rr.Code)
	body := rr.Body.String()

	cs, err := modern.Changes()
	require.NoError(t, err)
	for _, c := range cs {
		assert.Contains(t, body, `id="`+c.ID+`"`)
		assert.Contains(t, body, `href="`+c.NotesURL()+`"`)
	}
	assert.Contains(t, body, `class="nav-pill active" href="/modern"`)
	assert.Contains(t, hlSpan.ReplaceAllString(body, ""), "func (s *Stack[T]) MapTo[U any](f func(T) U) []U {", "code, as text")
	assert.Contains(t, body, "<code>x &lt;&lt; uint(n)</code>", "inline code in the prose")
	assert.Contains(t, body, `<a href="https://go.dev/doc/go1.27" rel="noopener">Go 1.27</a>`, "by-release index")
}

// Test_buildModernPage checks the grouping by chapter and by release.
func Test_buildModernPage(t *testing.T) {
	p := buildModernPage([]modern.Change{
		{ID: "a", Chapter: 1, Section: "1.2", Go: "1.22"},
		{ID: "b", Chapter: 1, Section: "1.4", Go: "1.9"},
		{ID: "c", Chapter: 5, Section: "5.6", Go: "1.22"},
	})
	assert.Equal(t, 3, p.Count)
	assert.Equal(t, "1.22", p.LatestGo)
	assert.Equal(t, 17, p.Releases)

	require.Len(t, p.Chapters, 2)
	assert.Equal(t, 1, p.Chapters[0].Number)
	assert.Equal(t, "Tutorial", p.Chapters[0].Title)
	assert.Len(t, p.Chapters[0].Changes, 2)
	assert.Equal(t, 5, p.Chapters[1].Number)

	// Newest release first, compared as numbers: 1.22 comes before 1.9.
	require.Len(t, p.ByRelease, 2)
	assert.Equal(t, "1.22", p.ByRelease[0].Go)
	assert.Equal(t, "https://go.dev/doc/go1.22", p.ByRelease[0].Notes)
	require.Len(t, p.ByRelease[0].Changes, 2)
	assert.Equal(t, "a", p.ByRelease[0].Changes[0].ID, "book order within a release")
	assert.Equal(t, "c", p.ByRelease[0].Changes[1].ID)
	assert.Equal(t, "1.9", p.ByRelease[1].Go)
}

// Test_modernSources checks each chapter's "examples" link names a file that exists.
func Test_modernSources(t *testing.T) {
	p, err := modernPage()
	require.NoError(t, err)
	for _, ch := range p.Chapters {
		_, err := os.Stat(path.Join("../../modern", path.Base(ch.Source)))
		assert.NoError(t, err, "chapter %d", ch.Number)
	}
}

func Test_inlineCode(t *testing.T) {
	tests := []struct {
		in   string
		want template.HTML
	}{
		{"plain", "plain"},
		{"a `b` c `d`", "a <code>b</code> c <code>d</code>"},
		{"use `x << n` & more", "use <code>x &lt;&lt; n</code> &amp; more"},
		{"<script>alert(1)</script>", "&lt;script&gt;alert(1)&lt;/script&gt;"},
		{"`<b>`", "<code>&lt;b&gt;</code>"},
	}
	for _, tc := range tests {
		assert.Equal(t, tc.want, inlineCode(tc.in), tc.in)
	}
}

func Test_goMinor(t *testing.T) {
	assert.Equal(t, 5, goMinor("1.5"))
	assert.Equal(t, 27, goMinor("1.27"))
	assert.Equal(t, 0, goMinor("2.0"))
	assert.Equal(t, 0, goMinor("1.x"))
}
