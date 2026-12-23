// Package timelayout explains Go's time layouts, the strings passed to
// time.Time.Format and time.Parse. A layout is the reference time,
// Mon Jan 2 15:04:05 MST 2006, written the way the result should look.
//
// Split breaks a layout into the pieces Go reads from it, using the same rules
// as the time package; its tests check the pieces against Go's own output.
// Everything the /time-layout page shows comes from these pieces and from the
// time package itself, so it can't disagree with Go.
package timelayout

import (
	"fmt"
	"strings"
	"time"
)

// MaxRunes caps the length of a layout or a value to parse.
const MaxRunes = 100

// Sample is the time the page formats layouts with. Each field differs from
// the reference time and none is padded by accident: March 7, 9:05:03 in the
// morning, a fraction with a trailing zero to show what .999 trims, and a zone
// eight hours west of UTC.
var Sample = time.Date(2026, time.March, 7, 9, 5, 3, 123_400_000, time.FixedZone("PST", -8*60*60))

// Token is a part of the reference time that a layout can use.
type Token struct {
	Text    string // as written in a layout, such as "2006"
	Kind    string // what it stands for, such as "Year"
	Meaning string // how it is written, such as "four digits"
}

// tokens are every fixed-length token, in the order the page lists them. The
// fractions of a second take any number of 0s or 9s, so fraction builds them.
var tokens = []Token{
	{"2006", "Year", "four digits"},
	{"06", "Year", "last two digits"},
	{"January", "Month", "full name"},
	{"Jan", "Month", "three-letter name"},
	{"01", "Month", "two digits"},
	{"1", "Month", "one or two digits"},
	{"Monday", "Day of the week", "full name"},
	{"Mon", "Day of the week", "three-letter name"},
	{"02", "Day of the month", "two digits"},
	{"2", "Day of the month", "one or two digits"},
	{"_2", "Day of the month", "padded with a space to two characters"},
	{"002", "Day of the year", "three digits"},
	{"__2", "Day of the year", "padded with spaces to three characters"},
	{"15", "Hour", "24-hour clock, two digits"},
	{"03", "Hour", "12-hour clock, two digits"},
	{"3", "Hour", "12-hour clock, one or two digits"},
	{"04", "Minute", "two digits"},
	{"4", "Minute", "one or two digits"},
	{"05", "Second", "two digits"},
	{"5", "Second", "one or two digits"},
	{"PM", "AM/PM mark", "AM or PM"},
	{"pm", "AM/PM mark", "am or pm"},
	{"MST", "Time zone", "abbreviation, such as PST or UTC"},
	{"-0700", "Time zone", "offset as ±hhmm"},
	{"-07:00", "Time zone", "offset as ±hh:mm"},
	{"-07", "Time zone", "offset as ±hh"},
	{"-070000", "Time zone", "offset as ±hhmmss"},
	{"-07:00:00", "Time zone", "offset as ±hh:mm:ss"},
	{"Z0700", "Time zone", "Z in UTC, else ±hhmm"},
	{"Z07:00", "Time zone", "Z in UTC, else ±hh:mm"},
	{"Z07", "Time zone", "Z in UTC, else ±hh"},
	{"Z070000", "Time zone", "Z in UTC, else ±hhmmss"},
	{"Z07:00:00", "Time zone", "Z in UTC, else ±hh:mm:ss"},
}

// fractionExamples are the fractions the page lists; any count of 0s or 9s works.
var fractionExamples = []string{".000", ".999", ",000", ",999"}

// Tokens returns every token in the order the page lists them, with the
// fractions of a second after the seconds.
func Tokens() []Token {
	var out []Token
	for _, t := range tokens {
		out = append(out, t)
		if t.Text == "5" {
			for _, f := range fractionExamples {
				out = append(out, fraction(f))
			}
		}
	}
	return out
}

// tokenByText maps a fixed-length token's text to it.
var tokenByText = func() map[string]Token {
	m := make(map[string]Token, len(tokens))
	for _, t := range tokens {
		m[t.Text] = t
	}
	return m
}()

// fraction returns the token for a fraction of a second such as ".000": a
// point or a comma, then one or more 0s or 9s.
func fraction(text string) Token {
	sep := "point"
	if text[0] == ',' {
		sep = "comma"
	}
	n := min(len(text)-1, 9) // Go prints at most nine digits
	if text[1] == '9' {
		return Token{text, "Fraction of a second", fmt.Sprintf("%s and up to %d %s, trailing zeros dropped", sep, n, plural(n, "digit"))}
	}
	return Token{text, "Fraction of a second", fmt.Sprintf("%s and %d %s", sep, n, plural(n, "digit"))}
}

// plural returns word, with an s unless n is 1.
func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

// Named is one of the time package's predefined layouts.
type Named struct {
	Name   string // such as "RFC3339", as in time.RFC3339
	Layout string
}

// Predefined are the time package's layout constants, in the package's order.
var Predefined = []Named{
	{"Layout", time.Layout},
	{"ANSIC", time.ANSIC},
	{"UnixDate", time.UnixDate},
	{"RubyDate", time.RubyDate},
	{"RFC822", time.RFC822},
	{"RFC822Z", time.RFC822Z},
	{"RFC850", time.RFC850},
	{"RFC1123", time.RFC1123},
	{"RFC1123Z", time.RFC1123Z},
	{"RFC3339", time.RFC3339},
	{"RFC3339Nano", time.RFC3339Nano},
	{"Kitchen", time.Kitchen},
	{"Stamp", time.Stamp},
	{"StampMilli", time.StampMilli},
	{"StampMicro", time.StampMicro},
	{"StampNano", time.StampNano},
	{"DateTime", time.DateTime},
	{"DateOnly", time.DateOnly},
	{"TimeOnly", time.TimeOnly},
}

// Piece is one part of a layout: a token, or text that Go prints as it is.
type Piece struct {
	Text string
	Token
}

// Literal reports whether p is text that Go prints as it is.
func (p Piece) Literal() bool { return p.Kind == "" }

// Format returns what p prints for t: the text itself for literal text.
func (p Piece) Format(t time.Time) string {
	if p.Literal() {
		return p.Text
	}
	return t.Format(p.Text)
}

// Split breaks layout into the pieces Go reads from it, left to right, with
// consecutive literal text joined into one piece.
func Split(layout string) []Piece {
	var pieces []Piece
	lit := 0 // where the pending literal text starts
	for i := 0; i < len(layout); {
		tok, n := tokenAt(layout[i:])
		if n == 0 {
			i++
			continue
		}
		if lit < i {
			pieces = append(pieces, Piece{Text: layout[lit:i]})
		}
		pieces = append(pieces, Piece{Text: layout[i : i+n], Token: tok})
		i += n
		lit = i
	}
	if lit < len(layout) {
		pieces = append(pieces, Piece{Text: layout[lit:]})
	}
	return pieces
}

// zoneTokens are the numeric zone tokens after their first byte (- or Z),
// longest first where one is the start of another, as Go tries them.
var zoneTokens = []string{"070000", "07:00:00", "0700", "07:00", "07"}

// tokenAt returns the token at the start of s and its length, or a length of
// 0 when s starts with literal text. It follows the time package's rules.
func tokenAt(s string) (Token, int) {
	match := func(text string) (Token, int) { return tokenByText[text], len(text) }
	switch s[0] {
	case 'J':
		if strings.HasPrefix(s, "January") {
			return match("January")
		}
		// "Jan" followed by a lowercase letter is a word, not a month.
		if strings.HasPrefix(s, "Jan") && !lowerAt(s, 3) {
			return match("Jan")
		}
	case 'M':
		if strings.HasPrefix(s, "Monday") {
			return match("Monday")
		}
		if strings.HasPrefix(s, "Mon") && !lowerAt(s, 3) {
			return match("Mon")
		}
		if strings.HasPrefix(s, "MST") {
			return match("MST")
		}
	case '0':
		if len(s) >= 2 && '1' <= s[1] && s[1] <= '6' {
			return match(s[:2])
		}
		if strings.HasPrefix(s, "002") {
			return match("002")
		}
	case '1':
		if strings.HasPrefix(s, "15") {
			return match("15")
		}
		return match("1") // every other 1 is the month
	case '2':
		if strings.HasPrefix(s, "2006") {
			return match("2006")
		}
		return match("2") // every other 2 is the day
	case '_':
		// "_2006" is a literal underscore before the year.
		if strings.HasPrefix(s, "_2") && !strings.HasPrefix(s, "_2006") {
			return match("_2")
		}
		if strings.HasPrefix(s, "__2") {
			return match("__2")
		}
	case '3', '4', '5':
		return match(s[:1])
	case 'P':
		if strings.HasPrefix(s, "PM") {
			return match("PM")
		}
	case 'p':
		if strings.HasPrefix(s, "pm") {
			return match("pm")
		}
	case '-', 'Z':
		for _, z := range zoneTokens {
			if strings.HasPrefix(s[1:], z) {
				return match(s[:1+len(z)])
			}
		}
	case '.', ',':
		if len(s) >= 2 && (s[1] == '0' || s[1] == '9') {
			j := 1
			for j < len(s) && s[j] == s[1] {
				j++
			}
			// The run of 0s or 9s must end the digits, or it is not a fraction.
			if j == len(s) || !isDigit(s[j]) {
				return fraction(s[:j]), j
			}
		}
	}
	return Token{}, 0
}

// lowerAt reports whether s has a lowercase ASCII letter at i.
func lowerAt(s string, i int) bool { return i < len(s) && 'a' <= s[i] && s[i] <= 'z' }

// isDigit reports whether c is an ASCII digit.
func isDigit(c byte) bool { return '0' <= c && c <= '9' }
