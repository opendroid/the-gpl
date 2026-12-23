package main

import "fmt"

func main() {
	spare := append(make([]int, 0, 4), 1, 2, 3)
	x := append(spare, 10)
	y := append(spare, 20)
	fmt.Println(x, y)

	full := []int{1, 2, 3}
	x = append(full, 10)
	y = append(full, 20)
	fmt.Println(x, y)
}
