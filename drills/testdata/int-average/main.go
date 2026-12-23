package main

import "fmt"

func main() {
	total, count := 7, 2
	fmt.Println(total/count, -total/count, float64(total/count), float64(total)/float64(count))

	var half float64 = 1 / 2
	fmt.Println(half, 1/2.0, 1.0/2)
}
