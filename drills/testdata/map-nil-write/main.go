package main

import "fmt"

func main() {
	var m map[string]int
	fmt.Println(m["go"], len(m), m == nil)
	delete(m, "go")

	defer func() {
		fmt.Println(recover())
	}()
	m["go"] = 1
	fmt.Println("stored")
}
