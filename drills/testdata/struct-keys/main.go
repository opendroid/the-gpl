package main

import "fmt"

type point struct{ x, y int }

func main() {
	a, b := point{1, 2}, point{1, 2}
	pa, pb := &a, &b
	fmt.Println(a == b, pa == pb, *pa == *pb)

	byValue := map[point]int{}
	byValue[a]++
	byValue[b]++
	fmt.Println(len(byValue), byValue[point{1, 2}])

	byPointer := map[*point]int{}
	byPointer[pa]++
	byPointer[pb]++
	fmt.Println(len(byPointer), byPointer[&point{1, 2}])
}
