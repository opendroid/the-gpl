package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.RWMutex
	mu.RLock()
	fmt.Println("another reader:", mu.TryRLock())
	fmt.Println("a writer:", mu.TryLock())
	mu.RUnlock()
	mu.RUnlock()
	fmt.Println("a writer, once readers leave:", mu.TryLock())
	fmt.Println("a reader, while writing:", mu.TryRLock())
	mu.Unlock()
}
