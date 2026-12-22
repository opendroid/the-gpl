package web

import (
	"fmt"
	"strconv"
	"sync"

	"github.com/opendroid/the-gpl/drills"
	"github.com/opendroid/the-gpl/modern"
)

// homeDemos is how many demo cards the home page shows: one row of four.
const homeDemos = 4

// homeUpdates is how many of the newest feed items the home page lists.
const homeUpdates = 3

// homePage builds the home page's data once, on first request. Its numbers are
// counted from the data the other pages show, so they can't drift from them.
var homePage = sync.OnceValues(func() (*HomePageData, error) {
	changes, err := modern.Changes()
	if err != nil {
		return nil, fmt.Errorf("modern changes: %w", err)
	}
	ds, err := drills.Load()
	if err != nil {
		return nil, fmt.Errorf("drills: %w", err)
	}
	return buildHomePage(changes, ds, chapterPages, feedItems, demoCards), nil
})

// buildHomePage counts the headline numbers and picks the newest updates and
// the first demos.
func buildHomePage(changes []modern.Change, ds []drills.Drill, pages []chapterPage, updates []FeedItem, demos []DemoCard) *HomePageData {
	ideas := 0
	for _, p := range pages {
		ideas += len(p.KeyIdeas)
	}
	return &HomePageData{
		Active: Home.String(),
		Stats: []Stat{
			{Num: strconv.Itoa(len(changes)), Label: "changes in Go since the book"},
			{Num: strconv.Itoa(len(ds)), Label: "drills, each output checked by running it"},
			{Num: strconv.Itoa(ideas), Label: fmt.Sprintf("key ideas across %d chapter pages", len(pages))},
		},
		Updates: updates[:min(homeUpdates, len(updates))],
		Demos:   demos[:min(homeDemos, len(demos))],
	}
}
