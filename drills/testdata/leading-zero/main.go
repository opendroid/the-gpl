package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println(010, 0o10, 0x10, 0b10, 1_000)

	a, _ := strconv.Atoi("010")
	b, _ := strconv.ParseInt("010", 0, 64)
	c, err := strconv.Atoi("1_000")
	fmt.Println(a, b, c, err)
}
