package main

import (
	"fmt"
	"slices"
	"strings"
)

func main() {
	text := "go\nrust\n\ngo\n"
	fmt.Printf("%q\n", strings.Split(text, "\n"))
	fmt.Printf("%q\n", strings.Fields(text))
	fmt.Printf("%q\n", slices.Collect(strings.Lines(text)))
}
