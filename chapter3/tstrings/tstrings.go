// Package tstrings holds chapter 3's examples on strings and constants: Basename,
// Comma, CommaWithBuf, IntsToString, byte-size constants and iota enums.
package tstrings

import (
	"bytes"
	"fmt"
)

const (
	tDirSeparator       = '/'
	tExtensionSeparator = '.'
)

// Basename removes directory components and a .suffix
//
//	e.g.: a => a, a.go => a, a/b/c.go => c, a/b/c.d.go =? cd.
func Basename(a string) string {
	// Remove everything before /
	for i := len(a) - 1; i >= 0; i-- {
		if a[i] == tDirSeparator {
			a = a[i+1:]
			break
		}
	}
	// Remove everything after .
	for i := len(a) - 1; i >= 0; i-- {
		if a[i] == tExtensionSeparator {
			a = a[:i]
			break
		}
	}
	return a
}

// Comma inserts ',' in a decimal  number style fashion
func Comma(s string) string {
	n := len(s)
	if n <= commaCharSpacing {
		return s
	}
	return Comma(s[:n-commaCharSpacing]) + "," + s[n-commaCharSpacing:]
}

// CommaWithBuf inserts commas as Comma does, without recursion, using a
// bytes.Buffer. The digits may follow a + or - sign.
func CommaWithBuf(s string) string {
	var b bytes.Buffer // A Buffer needs no initialization.
	if s != "" && (s[0] == '-' || s[0] == '+') {
		b.WriteByte(s[0])
		s = s[1:]
	}
	sz := len(s)
	// The first group holds 1 to 3 digits; when the count is a multiple of 3 it
	// is a full group, so no comma comes before it (#131).
	first := sz % commaCharSpacing
	if first == 0 && sz > 0 {
		first = commaCharSpacing
	}
	b.WriteString(s[:first])
	for i := first; i < sz; i += commaCharSpacing {
		b.WriteByte(',')
		b.WriteString(s[i : i+commaCharSpacing])
	}
	return b.String()
}

// IntsToString Converts []Int{1, 2, 3, 4} => "[1, 2, 3, 4]"
//
//	Note that numbers in golang are all utf-8
func IntsToString(values []int) string {
	var buf bytes.Buffer
	buf.WriteByte('[')
	for i, v := range values {
		if i > 0 {
			buf.WriteString(", ")
		}
		_, _ = fmt.Fprintf(&buf, "%d", v)
	}

	buf.WriteByte(']')
	return buf.String()
}
