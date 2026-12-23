package main

import (
	"fmt"
	"math"
)

func main() {
	const c = 0.1 + 0.2
	a, b := 0.1, 0.2
	fmt.Println(c == 0.3, a+b == 0.3)
	fmt.Println(a+b, c)
	fmt.Println(math.Abs(a+b-0.3) < 1e-9)
}
