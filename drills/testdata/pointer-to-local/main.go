package main

import "fmt"

func newCounter() *int {
	n := 0
	return &n
}

func main() {
	a, b := newCounter(), newCounter()
	*a += 2
	fmt.Println(*a, *b, a == b)

	s := []int{1, 2, 3}
	p := &s[0]
	s = append(s, 4)
	*p = 99
	fmt.Println(s, *p)
}
