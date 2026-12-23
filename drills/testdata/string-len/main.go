package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "naïve"
	fmt.Println(len(s), utf8.RuneCountInString(s))
	fmt.Printf("%d %q %q\n", s[2], s[2], s[:3])

	var at []int
	for i := range s {
		at = append(at, i)
	}
	fmt.Println(at)
}
