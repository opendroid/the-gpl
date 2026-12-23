package main

import "fmt"

type namer interface{ Name() string }

type a struct{}

func (a) Name() string { return "a" }

type b struct{}

func (b) Name() string { return "b" }

type both struct {
	a
	b
}

type resolved struct {
	a
	b
}

func (resolved) Name() string { return "mine" }

func main() {
	_, ok := any(both{}).(namer)
	fmt.Println(ok)
	fmt.Println(both{}.a.Name(), both{}.b.Name())

	n, ok := any(resolved{}).(namer)
	fmt.Println(ok, n.Name())
}
