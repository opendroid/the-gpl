package main

import "fmt"

func main() {
	counts := map[string]int{}
	counts["go"]++
	counts["go"]++
	fmt.Println(counts["go"], counts["rust"], len(counts))

	n, ok := counts["rust"]
	fmt.Println(n, ok, len(counts))

	delete(counts, "zig")
	fmt.Println(len(counts))
}
