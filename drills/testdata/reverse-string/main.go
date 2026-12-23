package main

import (
	"fmt"
	"slices"
	"unicode/utf8"
)

func main() {
	s := "héllo"

	b := []byte(s)
	slices.Reverse(b)

	r := []rune(s)
	slices.Reverse(r)

	for _, rev := range []string{string(b), string(r)} {
		fmt.Printf("%q %v\n", rev, utf8.ValidString(rev))
	}
}
