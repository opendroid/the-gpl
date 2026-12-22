package main

import "fmt"

func zeroFirst(nums ...int) {
	if len(nums) > 0 {
		nums[0] = 0
	}
}

func main() {
	s := []int{1, 2, 3}
	zeroFirst(s...)
	fmt.Println(s)

	a, b := 1, 2
	zeroFirst(a, b)
	fmt.Println(a, b)
}
