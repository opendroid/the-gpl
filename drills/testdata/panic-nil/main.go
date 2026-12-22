package main

import "fmt"

func try(f func()) {
	defer func() {
		r := recover()
		fmt.Printf("recovered %v (%T)\n", r, r)
	}()
	f()
}

func main() {
	try(func() {})
	try(func() { panic(nil) })
}
