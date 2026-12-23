package main

import "fmt"

func main() {
	prices := []int{10, 20, 30}

	total := 0
	for p := range prices {
		total += p
	}
	fmt.Println(total)

	total = 0
	for _, p := range prices {
		total += p
	}
	fmt.Println(total)
}
