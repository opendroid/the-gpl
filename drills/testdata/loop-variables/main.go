package main

import "fmt"

func main() {
	var funcs []func() int
	for i := 0; i < 3; i++ {
		funcs = append(funcs, func() int { return i })
	}

	var got []int
	for _, f := range funcs {
		got = append(got, f())
	}
	fmt.Println(got)
}
