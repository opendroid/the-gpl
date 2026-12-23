package main

import "fmt"

func main() {
	var used, limit uint = 7, 5
	fmt.Println(limit - used)
	fmt.Println(int(limit) - int(used))

	var lo, hi int8 = 100, 120
	fmt.Println((lo+hi)/2, lo+(hi-lo)/2)
}
