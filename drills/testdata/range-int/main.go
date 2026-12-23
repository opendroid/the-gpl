package main

import "fmt"

func main() {
	n := 3
	var got []int
	for i := range n {
		n = 10
		got = append(got, i)
	}
	fmt.Println(got, n)

	count := 0
	for range -2 {
		count++
	}
	fmt.Println(count)
}
