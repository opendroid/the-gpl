package chapter5

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestHyperlinksSort checks that links sort by what follows the scheme, so
// http:// and https:// links interleave by host.
//
//	go test -run TestHyperlinksSort -v ./chapter5
func TestHyperlinksSort(t *testing.T) {
	links := Hyperlinks{"https://b.example/x", "http://a.example/y", "https://a.example/z", "a.example/w"}
	sort.Sort(links)
	assert.Equal(t, Hyperlinks{"a.example/w", "http://a.example/y", "https://a.example/z", "https://b.example/x"}, links)
}
