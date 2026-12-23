package main

import "fmt"

const (
	A = iota
	B
	C = 10
	D
	E = iota
	_
	G
)

const (
	X = iota * 100
	Y
)

func main() {
	fmt.Println(A, B, C, D, E, G)
	fmt.Println(X, Y)
}
