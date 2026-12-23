package main

import "fmt"

func main() {
	var a, b any = 1, 1
	fmt.Println(a == b, a == any(int64(1)))

	m := map[any]string{}
	m[1] = "int"
	m[int64(1)] = "int64"
	m[1.0] = "float64"
	fmt.Println(len(m), m[1])

	defer func() {
		fmt.Println(recover())
	}()
	a, b = []int{1}, []int{1}
	fmt.Println(a == b)
}
