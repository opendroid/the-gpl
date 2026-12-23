package main

import "fmt"

func main() {
	s := []int{1, 2, 3, 4, 5}
	sub := s[1:3]
	sub = append(sub, 99)
	fmt.Println(s, len(sub), cap(sub))

	s = []int{1, 2, 3, 4, 5}
	safe := s[1:3:3]
	safe = append(safe, 99)
	fmt.Println(s, safe)
}
