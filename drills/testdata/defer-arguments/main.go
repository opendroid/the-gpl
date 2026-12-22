package main

import "fmt"

func main() {
	x := 1
	defer fmt.Println("deferred call got x =", x)
	defer func() { fmt.Println("deferred closure sees x =", x) }()
	x = 2
	fmt.Println("main ends with x =", x)
}
