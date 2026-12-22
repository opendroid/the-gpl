package main

import (
	"fmt"
	"sync"
)

var mu sync.Mutex

func update(input string) {
	mu.Lock()
	defer mu.Unlock()
	if input == "" {
		panic("empty input")
	}
}

func safeUpdate(input string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("update: %v", r)
		}
	}()
	update(input)
	return nil
}

func main() {
	fmt.Println(safeUpdate(""))
	fmt.Println("lock free:", mu.TryLock())
}
