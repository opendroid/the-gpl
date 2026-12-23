package timelayout

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// agreesWithGo fails t unless the pieces of layout put it back together, and,
// formatted one by one for each test time, print exactly what Go prints for
// the whole layout. Sample differs from the reference time in every field, so
// a token Split misses or invents changes the output.
func agreesWithGo(t testing.TB, layout string) {
	t.Helper()
	pieces := Split(layout)
	var text strings.Builder
	for i, p := range pieces {
		text.WriteString(p.Text)
		if p.Literal() {
			if i > 0 && pieces[i-1].Literal() {
				t.Fatalf("Split(%q): two literal pieces in a row at %d", layout, i)
			}
			continue
		}
		if got := Sample.Format(p.Text); got == p.Text {
			t.Fatalf("Split(%q): token %q prints as itself", layout, p.Text)
		}
	}
	if text.String() != layout {
		t.Fatalf("Split(%q) pieces join to %q", layout, text.String())
	}
	for _, at := range []time.Time{Sample, Sample.UTC(), time.Date(2009, 11, 10, 23, 0, 0, 0, time.UTC)} {
		var out strings.Builder
		for _, p := range pieces {
			out.WriteString(p.Format(at))
		}
		if want := at.Format(layout); out.String() != want {
			t.Fatalf("Split(%q) at %v prints %q, Go prints %q", layout, at, out.String(), want)
		}
	}
}

// tricky are layouts where Go's rules are easy to get wrong.
var tricky = []string{
	"", "Janet", "Mondays", "Month", "Jan2", "MonMST", "13:00", "2007", "_2006", "__2 002 _2",
	"2023-12-25", ".0001", "05.000000000000", ",999", "15:04:05,000", "PM pm Pm pM",
	"-07:00:00 -070000 -0700 -07:00 -07 -08", "Z07:00:00 Z070000 Z0700 Z07:00 Z07 Z",
	"yyyy-MM-dd HH:mm:ss", "2006-01-02T15:04:05Z", "3:04 AM", "0123456789", "日本 2006年01月02日",
}

func TestSplit_agreesWithGo(t *testing.T) {
	for _, n := range Predefined {
		agreesWithGo(t, n.Layout)
	}
	for _, layout := range tricky {
		agreesWithGo(t, layout)
	}
}

func FuzzSplit(f *testing.F) {
	for _, n := range Predefined {
		f.Add(n.Layout)
	}
	for _, layout := range tricky {
		f.Add(layout)
	}
	f.Fuzz(func(t *testing.T, layout string) {
		agreesWithGo(t, layout)
	})
}

func TestSplit(t *testing.T) {
	type piece struct{ text, kind string }
	tests := []struct {
		layout string
		want   []piece
	}{
		{"2006-01-02", []piece{{"2006", "Year"}, {"-", ""}, {"01", "Month"}, {"-", ""}, {"02", "Day of the month"}}},
		{"Janet", []piece{{"Janet", ""}}},
		{"_2006", []piece{{"_", ""}, {"2006", "Year"}}},
		{"13:00", []piece{{"1", "Month"}, {"3", "Hour"}, {":00", ""}}},
		{"05.999Z07:00", []piece{{"05", "Second"}, {".999", "Fraction of a second"}, {"Z07:00", "Time zone"}}},
		{".0001", []piece{{".00", ""}, {"01", "Month"}}},
	}
	for _, tt := range tests {
		var got []piece
		for _, p := range Split(tt.layout) {
			got = append(got, piece{p.Text, p.Kind})
		}
		assert.Equal(t, tt.want, got, tt.layout)
	}
}

func TestTokens(t *testing.T) {
	seen := map[string]bool{}
	for _, tok := range Tokens() {
		require.False(t, seen[tok.Text], "duplicate token %q", tok.Text)
		seen[tok.Text] = true
		pieces := Split(tok.Text)
		require.Len(t, pieces, 1, tok.Text)
		assert.Equal(t, tok, pieces[0].Token, "Split(%q)", tok.Text)
		assert.NotEqual(t, tok.Text, Sample.Format(tok.Text), "%q prints as itself", tok.Text)
		assert.NotEmpty(t, tok.Kind)
		assert.NotEmpty(t, tok.Meaning)
	}
	// Every token in the time package's own summary of layout elements.
	for _, text := range strings.Fields(`2006 06 Jan January 01 1 Mon Monday 2 _2 02 __2 002 15 3 03 4 04 5 05 PM
		-0700 -07:00 -07 -070000 -07:00:00 Z0700 Z07:00 Z07 Z070000 Z07:00:00 MST pm .000 .999 ,000 ,999`) {
		assert.True(t, seen[text], "missing token %q", text)
	}
}

func TestFraction(t *testing.T) {
	assert.Equal(t, "point and 3 digits", fraction(".000").Meaning)
	assert.Equal(t, "comma and up to 1 digit, trailing zeros dropped", fraction(",9").Meaning)
	assert.Equal(t, "point and 9 digits", fraction(".000000000000").Meaning, "Go prints at most nine digits")
	assert.Equal(t, ".123400000", Sample.Format(".000000000000"))
}

func TestPredefined(t *testing.T) {
	for _, n := range Predefined {
		assert.NotEmpty(t, n.Name)
		for _, p := range Split(n.Layout) {
			if p.Literal() {
				assert.NotContains(t, p.Text, "0", "%s: %q", n.Name, p.Text)
			}
		}
	}
	assert.Equal(t, "2006-01-02T15:04:05Z07:00", Predefined[9].Layout)
	assert.Equal(t, "RFC3339", Predefined[9].Name)
}

func TestSample(t *testing.T) {
	assert.Equal(t, "Saturday 066 Mar 7 9:05:03.123 AM PST -0800 2026", Sample.Format("Monday 002 Jan 2 3:04:05.999 PM MST -0700 2006"))
	assert.Equal(t, "03.1234", Sample.Format("05.999999999"), "the trailing zero shows what 9s trim")
	assert.LessOrEqual(t, utf8.RuneCountInString(time.RFC3339Nano), MaxRunes)
}

func TestHints(t *testing.T) {
	tests := []struct {
		layout string
		want   []string
	}{
		{time.RFC3339, nil},
		{time.Kitchen, nil},
		{"Monday, January 2, 2006 at 3:04pm (MST)", nil},
		{"yyyy-MM-dd HH:mm", []string{
			"`yyyy` is printed as it is. For the year, four digits, write `2006`.",
			"`MM` is printed as it is. For the month, two digits, write `01`.",
			"`dd` is printed as it is. For the day of the month, two digits, write `02`.",
			"`HH` is printed as it is. For the hour, 24-hour clock, two digits, write `15`.",
			"`mm` is printed as it is. For the minute, two digits, write `04`.",
		}},
		{"2006-01-02T15:04:05Z", []string{
			"`Z` on its own is printed as it is, even when the time is not in UTC. To print Z in UTC and the offset elsewhere, write `Z07:00`.",
		}},
		{"13:00", []string{
			"The digits `00` are not part of the reference time, so they are printed as they are.",
			"`3` is the 12-hour clock, and without `PM` 9 in the morning and 9 at night print the same. Add `PM`, or use `15`.",
		}},
		{"2023-12-25", []string{
			"Day of the month is used 4 times: `2`, `02`, `2` and `2`. Go reads every 1 to 6 in a layout as part of the reference time, Mon Jan 2 15:04:05 MST 2006, so write that time, not another.",
			"`3` is the 12-hour clock, and without `PM` 9 in the morning and 9 at night print the same. Add `PM`, or use `15`.",
		}},
		{"Jan 2 UTC am", []string{
			"`UTC` is printed as it is. For the time zone, abbreviation, such as PST or UTC, write `MST`.",
			"`am` is printed as it is. For the AM/PM mark, am or pm, write `pm`.",
		}},
		{"15:04 PM", []string{
			"`15` is the 24-hour clock, so `PM` adds nothing: 9 at night prints as 21 PM. Use `3` or `03` with `PM`.",
		}},
		{"3:04 AM", []string{
			"`AM` is printed as it is. For the AM/PM mark, AM or PM, write `PM`.",
			"`3` is the 12-hour clock, and without `PM` 9 in the morning and 9 at night print the same. Add `PM`, or use `15`.",
		}},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, Hints(Split(tt.layout)), tt.layout)
	}
}
