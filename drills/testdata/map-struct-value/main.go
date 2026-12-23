package main

import "fmt"

type counter struct{ n int }

func main() {
	m := map[string]counter{"a": {}}
	c := m["a"]
	c.n++
	fmt.Println(m["a"].n, c.n)

	m["a"] = c
	fmt.Println(m["a"].n)

	p := map[string]*counter{"a": {}}
	p["a"].n++
	fmt.Println(p["a"].n)
}
