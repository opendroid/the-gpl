package main

import (
	"fmt"
	"math"
)

func main() {
	n := 1000
	fmt.Println(int8(n), uint8(n), uint16(n))

	f := -2.5
	fmt.Println(int(f), math.Round(f), math.Floor(f))
}
