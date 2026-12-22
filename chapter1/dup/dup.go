// Package dup finds the lines that occur more than once in its input, as in
// section 1.3 of the book: a map counts each line, read from files or from
// standard input. Exercise 1.4 adds the names of the files each line occurs in.
package dup

import (
	"bufio"
	"cmp"
	"io"
	"slices"
)

// MaxLineBytes is the longest line Add reads. bufio.Scanner's default is 64 KiB,
// which a minified file can exceed.
const MaxLineBytes = 1 << 20

// Line is a line of text that occurs more than once.
type Line struct {
	Text  string   // the line, without its line ending
	Count int      // how many times it occurs, in all inputs together
	Files []string // the inputs it occurs in, in the order they were added (Exercise 1.4)
}

// Counter counts lines across one or more inputs. Its zero value is ready to
// use. It is not safe for concurrent use.
type Counter struct {
	counts map[string]int
	files  map[string][]string
}

// Add reads r to its end and counts each of its lines. A line ending in \r\n
// counts the same as one ending in \n. name says where the lines came from:
// Duplicates reports it in Line.Files. If r fails, or has a line longer than
// MaxLineBytes, Add returns the error; the lines before it stay counted.
func (c *Counter) Add(name string, r io.Reader) error {
	if c.counts == nil {
		c.counts = make(map[string]int)
		c.files = make(map[string][]string)
	}
	s := bufio.NewScanner(r)
	s.Buffer(nil, MaxLineBytes)
	for s.Scan() {
		line := s.Text()
		c.counts[line]++ // a missing key reads as 0
		if !slices.Contains(c.files[line], name) {
			c.files[line] = append(c.files[line], name)
		}
	}
	return s.Err()
}

// Duplicates returns the lines counted more than once: the most frequent first,
// and lines with the same count in byte order. A map has no order of its own,
// so the sort makes the output the same on every run.
func (c *Counter) Duplicates() []Line {
	var dups []Line
	for text, n := range c.counts {
		if n > 1 {
			dups = append(dups, Line{Text: text, Count: n, Files: slices.Clone(c.files[text])})
		}
	}
	slices.SortFunc(dups, func(a, b Line) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Text, b.Text))
	})
	return dups
}
