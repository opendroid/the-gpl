package main

import "fmt"

func main() {
	s := []int{10, 20, 30}
	i := 0
	i, s[i] = 1, 99
	fmt.Println(i, s)

	x, y := 1, 2
	x, y = y, x+y
	fmt.Println(x, y)
}
