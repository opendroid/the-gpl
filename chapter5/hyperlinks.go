package chapter5

import (
	"strings"
)

// Hyperlinks Interface to sort hrefs after ignoring http//: or https://
type Hyperlinks []string

// Len of a sort interface
func (a Hyperlinks) Len() int {
	return len(a)
}

// Less of https://www.google.com or http://www.google.com
func (a Hyperlinks) Less(i, j int) bool {
	return stripScheme(a[i]) < stripScheme(a[j])
}

// stripScheme removes a leading http:// or https:// from link.
func stripScheme(link string) string {
	//goland:noinspection HttpUrlsUsage
	if rest, ok := strings.CutPrefix(link, "http://"); ok {
		return rest
	}
	if rest, ok := strings.CutPrefix(link, "https://"); ok {
		return rest
	}
	return link
}

// Swap two strings
func (a Hyperlinks) Swap(i, j int) {
	a[i], a[j] = a[j], a[i]
}
