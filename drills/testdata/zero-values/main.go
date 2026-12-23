package main

import "fmt"

func main() {
	var (
		n   int
		s   string
		ok  bool
		p   *int
		xs  []int
		m   map[string]int
		err error
	)
	fmt.Printf("%d %q %t %v %v %v %v\n", n, s, ok, p, xs, m, err)
	fmt.Println(xs == nil, len(xs), m["k"], len(m))

	xs = append(xs, 1)
	fmt.Println(xs)
}
