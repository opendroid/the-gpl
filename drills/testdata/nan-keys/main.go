package main

import (
	"fmt"
	"math"
)

func main() {
	nan := math.NaN()
	m := map[float64]string{}
	m[nan] = "first"
	m[nan] = "second"
	v, ok := m[nan]
	fmt.Println(len(m), nan == nan, v == "", ok)

	for k := range m {
		delete(m, k)
	}
	fmt.Println(len(m))

	clear(m)
	fmt.Println(len(m))
}
