package main

import "fmt"

func main() {
	max := 0
	for _, n := range []int{3, 9, 4} {
		if n > max {
			max = n
		}
	}
	fmt.Println(max)
	fmt.Println(min(3, 9, 4))
}
