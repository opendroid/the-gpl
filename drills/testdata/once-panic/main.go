package main

import (
	"fmt"
	"sync"
)

func call(name string, f func()) {
	defer func() { fmt.Printf("%s: %v\n", name, recover()) }()
	f()
}

func main() {
	setup := func() { panic("no database") }

	var once sync.Once
	call("Once, 1st call", func() { once.Do(setup) })
	call("Once, 2nd call", func() { once.Do(setup) })

	onceFunc := sync.OnceFunc(setup)
	call("OnceFunc, 1st call", onceFunc)
	call("OnceFunc, 2nd call", onceFunc)
}
