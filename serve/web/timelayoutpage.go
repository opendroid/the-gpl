package web

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/opendroid/the-gpl/timelayout"
)

const (
	// timeLayoutPath is the time layout tool's route.
	timeLayoutPath = "/time-layout"
	// defaultLayout is the layout the page shows before one is typed. It uses
	// names, a 12-hour clock with lowercase pm, a zone and literal text.
	defaultLayout = "Monday, January 2, 2006 at 3:04pm (MST)"
	// showLayout prints a time in the order of the reference time, as the
	// Unix date command does.
	showLayout = "Mon Jan 2 15:04:05.999999999 MST 2006"
)

// timeLayoutReference is the part of the page that never changes: every token
// and every predefined layout, formatted at the sample time.
var timeLayoutReference = sync.OnceValues(func() ([]TimeLayoutGroup, []TimeLayoutNamed) {
	var groups []TimeLayoutGroup
	for _, tok := range timelayout.Tokens() {
		if n := len(groups); n == 0 || groups[n-1].Kind != tok.Kind {
			groups = append(groups, TimeLayoutGroup{Kind: tok.Kind})
		}
		g := &groups[len(groups)-1]
		g.Tokens = append(g.Tokens, TimeLayoutToken{Text: tok.Text, Meaning: tok.Meaning, Out: timelayout.Sample.Format(tok.Text)})
	}
	var named []TimeLayoutNamed
	for _, n := range timelayout.Predefined {
		named = append(named, TimeLayoutNamed{Name: n.Name, Layout: n.Layout, Out: timelayout.Sample.Format(n.Layout)})
	}
	return groups, named
})

// timeLayoutHandler renders /time-layout, which formats and parses a layout
// with Go's time package and explains it piece by piece. now gives the
// current time.
func timeLayoutHandler(now func() time.Time) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		layout, value := defaultLayout, q.Get("value")
		if q.Has("layout") {
			layout = q.Get("layout")
		}
		groups, named := timeLayoutReference()
		data := &TimeLayoutPageData{
			Active:     TimeLayout.String(),
			Layout:     layout,
			Value:      value,
			MaxRunes:   timelayout.MaxRunes,
			Reference:  timelayout.Sample.Format(showLayout),
			Groups:     groups,
			Predefined: named,
		}
		status := http.StatusOK
		if r.URL.RawQuery != "" {
			// Each layout is a page of its own; only the plain page is indexed.
			w.Header().Set("X-Robots-Tag", "noindex")
		}
		switch {
		case !utf8.ValidString(layout) || !utf8.ValidString(value):
			status, data.Message = http.StatusBadRequest, "The layout and the value must be UTF-8 text."
			data.Layout, data.Value = "", ""
		case utf8.RuneCountInString(layout) > timelayout.MaxRunes || utf8.RuneCountInString(value) > timelayout.MaxRunes:
			status, data.Message = http.StatusBadRequest, "The layout and the value can each be up to "+strconv.Itoa(timelayout.MaxRunes)+" characters."
			data.Layout, data.Value = "", ""
		case layout == "":
			data.Message = "Type a layout to see what it prints."
		default:
			explainLayout(data, now())
		}
		w.WriteHeader(status)
		if err := templates.ExecuteTemplate(w, TimeLayoutPage, data); err != nil {
			slog.Error("timeLayoutHandler", "err", err)
		}
	}
}

// explainLayout fills in what data.Layout prints and how Go reads it, and, if
// there is a value, what time.Parse makes of it.
func explainLayout(data *TimeLayoutPageData, now time.Time) {
	layout := data.Layout
	data.Shown = true
	data.SampleOut = timelayout.Sample.Format(layout)
	data.NowOut = now.UTC().Format(layout)
	data.Code = strconv.Quote(layout)
	for _, n := range timelayout.Predefined {
		if n.Layout == layout {
			data.Named = "time." + n.Name
			break
		}
	}
	format := "t.Format(" + data.Code + ")"
	if data.Named != "" {
		format += " // same as t.Format(" + data.Named + ")"
	}
	data.FormatBox = newCodeBox(format)
	pieces := timelayout.Split(layout)
	for _, p := range pieces {
		data.Pieces = append(data.Pieces, TimeLayoutPiece{
			Text:    visibleSpaces(p.Text),
			Kind:    p.Kind,
			Meaning: p.Meaning,
			Out:     visibleSpaces(p.Format(timelayout.Sample)),
		})
	}
	for _, h := range timelayout.Hints(pieces) {
		data.Hints = append(data.Hints, inlineCode(h))
	}
	if data.Value == "" {
		return
	}
	data.ParseBox = newCodeBox("t, err := time.Parse(" + data.Code + ", " + strconv.Quote(data.Value) + ")")
	t, err := time.Parse(layout, data.Value)
	if err != nil {
		data.ParseErr = err.Error()
		return
	}
	data.Parsed = t.Format(showLayout)
	data.ParsedRFC = t.Format(time.RFC3339Nano)
}

// visibleSpaces shows each space as ␣, so a piece of spaces, or a value
// padded with them, can be seen.
func visibleSpaces(s string) string { return strings.ReplaceAll(s, " ", "␣") }
