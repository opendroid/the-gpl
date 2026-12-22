package main

import (
	"fmt"
	"sync/atomic"
)

type Config struct {
	Level string
}

func main() {
	var current atomic.Pointer[Config]
	current.Store(&Config{Level: "info"})

	old := current.Swap(&Config{Level: "debug"})
	fmt.Println(old.Level, current.Load().Level)

	fmt.Println(current.CompareAndSwap(old, &Config{Level: "warn"}))
	fmt.Println(current.CompareAndSwap(&Config{Level: "debug"}, &Config{Level: "warn"}))
	fmt.Println(current.Load().Level)
}
