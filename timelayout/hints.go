package timelayout

import (
	"fmt"
	"strings"
	"unicode"
)

// lookalikes maps letters that other languages' date formats use to the Go
// token for the same thing. Go prints them as they are.
var lookalikes = map[string]string{
	"YYYY": "2006", "yyyy": "2006", "YY": "06", "yy": "06",
	"MMMM": "January", "MMM": "Jan", "MM": "01",
	"DD": "02", "dd": "02",
	"EEEE": "Monday", "EEE": "Mon",
	"HH": "15", "hh": "03", "mm": "04", "ss": "05", "SSS": ".000",
	"AM": "PM", "am": "pm",
	"jan": "Jan", "mon": "Mon", "mst": "MST",
	"UTC": "MST", "GMT": "MST",
}

// Hints returns notes on likely mistakes in a layout split into pieces, each
// found in the pieces: letters other languages use for dates, a lone Z,
// digits that are not part of the reference time, a part used more than once,
// and a clock that is ambiguous or has a redundant PM. Code is in backquotes.
func Hints(pieces []Piece) []string {
	var hints []string
	seen := map[string]bool{}
	for _, p := range pieces {
		if !p.Literal() {
			continue
		}
		for _, word := range strings.FieldsFunc(p.Text, func(r rune) bool { return !unicode.IsLetter(r) }) {
			if seen[word] {
				continue
			}
			seen[word] = true
			if use, ok := lookalikes[word]; ok {
				hints = append(hints, fmt.Sprintf("`%s` is printed as it is. For %s, write `%s`.", word, describe(use), use))
			}
			if word == "Z" {
				hints = append(hints, "`Z` on its own is printed as it is, even when the time is not in UTC. To print Z in UTC and the offset elsewhere, write `Z07:00`.")
			}
		}
		if digits := strings.Map(keepDigit, p.Text); digits != "" && !seen["digits "+digits] {
			seen["digits "+digits] = true
			hints = append(hints, fmt.Sprintf("The digits `%s` are not part of the reference time, so they are printed as they are.", digits))
		}
	}
	hints = append(hints, repeats(pieces)...)
	return append(hints, clock(pieces)...)
}

// describe returns how a hint names what a token stands for, such as
// "the year, four digits".
func describe(text string) string {
	t := tokenByText[text]
	if text == ".000" {
		t = fraction(text)
	}
	return "the " + lowerFirst(t.Kind) + ", " + t.Meaning
}

// lowerFirst lowercases the first letter of a word, but not of an
// abbreviation such as "AM/PM mark".
func lowerFirst(s string) string {
	if len(s) > 1 && unicode.IsUpper(rune(s[1])) {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// keepDigit drops every rune but ASCII digits, for strings.Map.
func keepDigit(r rune) rune {
	if '0' <= r && r <= '9' {
		return r
	}
	return -1
}

// repeats returns a hint for each part of the time used more than once, which
// usually means the layout was written from a real date, not the reference time.
func repeats(pieces []Piece) []string {
	var order []string
	uses := map[string][]string{}
	for _, p := range pieces {
		if p.Literal() || p.Kind == "Time zone" {
			continue
		}
		if uses[p.Kind] == nil {
			order = append(order, p.Kind)
		}
		uses[p.Kind] = append(uses[p.Kind], "`"+p.Text+"`")
	}
	var hints []string
	for _, kind := range order {
		if n := len(uses[kind]); n > 1 {
			hints = append(hints, fmt.Sprintf("%s is used %d times: %s. Go reads every 1 to 6 in a layout as part of the reference time, Mon Jan 2 15:04:05 MST 2006, so write that time, not another.", kind, n, join(uses[kind])))
		}
	}
	return hints
}

// join lists items as "a, b and c".
func join(items []string) string {
	if len(items) == 1 {
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

// clock returns a hint when the hour is on the 24-hour clock with PM, or on
// the 12-hour clock without it.
func clock(pieces []Piece) []string {
	var hour24, hour12, pm string
	for _, p := range pieces {
		switch p.Text {
		case "15":
			hour24 = p.Text
		case "3", "03":
			hour12 = p.Text
		case "PM", "pm":
			pm = p.Text
		}
	}
	var hints []string
	if hour24 != "" && pm != "" {
		hints = append(hints, fmt.Sprintf("`15` is the 24-hour clock, so `%s` adds nothing: 9 at night prints as 21 %s. Use `3` or `03` with `%s`.", pm, pm, pm))
	}
	if hour12 != "" && pm == "" {
		hints = append(hints, fmt.Sprintf("`%s` is the 12-hour clock, and without `PM` 9 in the morning and 9 at night print the same. Add `PM`, or use `15`.", hour12))
	}
	return hints
}
