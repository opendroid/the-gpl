package main

import (
	"fmt"
	"sync"
)

func main() {
	var m sync.Map
	fmt.Println(m.LoadOrStore("lang", "Go"))
	fmt.Println(m.LoadOrStore("lang", "Rust"))
	fmt.Println(m.CompareAndSwap("lang", "Go", "Go 1.27"))
	fmt.Println(m.Load("lang"))
	m.Clear()
	fmt.Println(m.Load("lang"))
}
