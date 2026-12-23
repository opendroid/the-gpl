package main

import "fmt"

func main() {
	name, n := "gopher", 3
	fmt.Printf("%d\n", name)
	fmt.Printf("%s has %d\n", name)
	fmt.Printf("%s", name, n)
	fmt.Println()
	fmt.Printf("%v %q %T\n", name, name, n)
}
