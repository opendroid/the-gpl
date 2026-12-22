package main

import "fmt"

func count(n int) <-chan int {
	out := make(chan int)
	go func() {
		for i := range n {
			out <- i
		}
		close(out)
	}()
	return out
}

func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for v := range in {
			out <- v * v
		}
		close(out)
	}()
	return out
}

func main() {
	var got []int
	for v := range square(count(5)) {
		got = append(got, v)
	}
	fmt.Println(got)
}
