package main

import (
	"bufio"
	"fmt"
	"strings"
)

func count(sc *bufio.Scanner) {
	lines := 0
	for sc.Scan() {
		lines++
	}
	fmt.Println(lines, sc.Err())
}

func main() {
	text := "short\n" + strings.Repeat("x", 70_000) + "\nlast\n"

	count(bufio.NewScanner(strings.NewReader(text)))

	sc := bufio.NewScanner(strings.NewReader(text))
	sc.Buffer(nil, 1<<20)
	count(sc)
}
