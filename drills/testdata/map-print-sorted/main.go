package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	counts := map[string]int{"zig": 1, "go": 3, "rust": 2}
	fmt.Println(counts)

	for _, k := range slices.Sorted(maps.Keys(counts)) {
		fmt.Println(k, counts[k])
	}
}
