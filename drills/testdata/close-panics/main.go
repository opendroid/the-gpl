package main

import "fmt"

func try(what string, f func()) {
	defer func() { fmt.Printf("%s: %v\n", what, recover()) }()
	f()
}

func main() {
	ch := make(chan int, 1)
	close(ch)
	try("receive", func() { <-ch })
	try("send", func() { ch <- 1 })
	try("close again", func() { close(ch) })

	var never chan int
	try("close nil", func() { close(never) })
}
