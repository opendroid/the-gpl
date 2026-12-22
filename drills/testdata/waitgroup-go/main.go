package main

import (
	"fmt"
	"sync"
)

func main() {
	words := []string{"go", "gopher", "goroutine"}
	lengths := make([]int, len(words))
	var wg sync.WaitGroup
	for i, w := range words {
		wg.Go(func() {
			lengths[i] = len(w)
		})
	}
	wg.Wait()
	fmt.Println(lengths)
}
