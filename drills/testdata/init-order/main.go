package main

import "fmt"

var total = count + 1

var count = load("count")

func load(name string) int {
	fmt.Println("load", name)
	return 41
}

func init() { fmt.Println("first init, total =", total) }

func init() { fmt.Println("second init") }

func main() { fmt.Println("main") }
