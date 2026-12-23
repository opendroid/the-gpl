package main

import (
	"fmt"
	"strconv"
)

func main() {
	a, err := strconv.Atoi("1")
	first := &err
	b, err := strconv.Atoi("x")
	fmt.Println(a, b, first == &err)
	fmt.Println(err)
}
