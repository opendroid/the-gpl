package web

import (
	"strconv"
	"strings"
	"testing"

	"github.com/opendroid/the-gpl/drills"
	"github.com/opendroid/the-gpl/modern"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test_buildHomePage checks the counting and the trimming of updates and demos.
func Test_buildHomePage(t *testing.T) {
	changes := make([]modern.Change, 4)
	ds := make([]drills.Drill, 2)
	pages := []chapterPage{
		{KeyIdeas: make([]KeyIdea, 3)},
		{KeyIdeas: make([]KeyIdea, 5)},
	}
	updates := []FeedItem{{Title: "c"}, {Title: "b"}, {Title: "a"}, {Title: "old"}}
	demos := []DemoCard{{Name: "1"}, {Name: "2"}, {Name: "3"}, {Name: "4"}, {Name: "5"}}

	got := buildHomePage(changes, ds, pages, updates, demos)
	assert.Equal(t, Home.String(), got.Active)
	assert.Equal(t, []Stat{
		{Num: "4", Label: "changes in Go since the book"},
		{Num: "2", Label: "drills, each output checked by running it"},
		{Num: "8", Label: "key ideas across 2 chapter pages"},
	}, got.Stats)
	assert.Equal(t, updates[:homeUpdates], got.Updates, "the newest updates, in feed order")
	assert.Len(t, got.Demos, homeDemos)
	assert.Equal(t, "1", got.Demos[0].Name)

	// Fewer items than the home page shows: all of them, no panic.
	few := buildHomePage(nil, nil, nil, updates[:1], demos[:2])
	assert.Len(t, few.Updates, 1)
	assert.Len(t, few.Demos, 2)
	assert.Equal(t, "0", few.Stats[0].Num)
}

// Test_homePage renders "/" with the real templates and data, and checks the
// numbers against what the other pages show.
func Test_homePage(t *testing.T) {
	withRealTemplates(t)
	rr := serve(t, homeHandler, "/")
	require.Equal(t, 200, rr.Code)
	body := rr.Body.String()

	changes, err := modern.Changes()
	require.NoError(t, err)
	ds, err := drills.Load()
	require.NoError(t, err)
	ideas := 0
	for _, p := range chapterPages {
		ideas += len(p.KeyIdeas)
	}
	for _, n := range []int{len(changes), len(ds), ideas} {
		assert.Contains(t, body, `<div class="stat-num">`+strconv.Itoa(n)+`</div>`)
	}

	assert.Contains(t, body, `<meta name="description"`)
	for _, href := range []string{`href="/modern"`, `href="/chapters"`, `href="/ask-page"`, `href="/demos"`, `href="/feed.xml"`} {
		assert.Contains(t, body, href)
	}
	for _, it := range feedItems[:homeUpdates] {
		assert.Contains(t, body, `<a href="`+it.Path+`">`+it.Title+`</a>`, "recent update %q", it.Title)
		assert.Contains(t, body, it.Published.Format("Jan 2, 2006"))
	}
	assert.NotContains(t, body, feedItems[homeUpdates].Title, "only the newest updates")
	for i, d := range demoCards {
		assert.Equal(t, i < homeDemos, strings.Contains(body, `href="`+d.Path+`"`), "demo %s on the home page", d.Name)
	}
}
