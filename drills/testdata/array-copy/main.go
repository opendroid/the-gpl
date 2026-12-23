package main

import "fmt"

func main() {
	a := [3]int{1, 2, 3}
	b := a
	b[0] = 9
	fmt.Println(a, b, a == b)

	for i, v := range a {
		a[2] = 100
		if i == 2 {
			fmt.Println(v, a[2])
		}
	}

	s := []int{1, 2, 3}
	for i, v := range s {
		s[2] = 100
		if i == 2 {
			fmt.Println(v)
		}
	}
}
