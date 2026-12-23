package main

import "fmt"

func main() {
	for _, n := range []int{3, -3, 4} {
		fmt.Println(n, n%2 == 1, n%2 != 0)
	}

	i, n := 0, 5
	fmt.Println((i-1)%n, ((i-1)%n+n)%n)
}
