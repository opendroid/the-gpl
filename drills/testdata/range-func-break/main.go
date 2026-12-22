package main

import (
	"fmt"
	"iter"
)

func count(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			fmt.Println("yield", i)
			if !yield(i) {
				fmt.Println("stopped early")
				return
			}
		}
		fmt.Println("ran to the end")
	}
}

func main() {
	for i := range count(5) {
		fmt.Println("got", i)
		if i == 1 {
			break
		}
	}
}
