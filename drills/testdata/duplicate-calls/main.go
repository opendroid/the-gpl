package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type call struct {
	done  chan struct{}
	value int
}

type Cache struct {
	mu    sync.Mutex
	calls map[string]*call
	f     func(string) int
}

func (c *Cache) Get(key string) int {
	c.mu.Lock()
	if cl, ok := c.calls[key]; ok {
		c.mu.Unlock()
		<-cl.done
		return cl.value
	}
	cl := &call{done: make(chan struct{})}
	c.calls[key] = cl
	c.mu.Unlock()

	cl.value = c.f(key)
	close(cl.done)
	return cl.value
}

func main() {
	var runs atomic.Int32
	cache := &Cache{
		calls: map[string]*call{},
		f: func(key string) int {
			runs.Add(1)
			return len(key)
		},
	}
	keys := []string{"go", "gopher", "go", "gopher", "go", "gopher"}
	got := make([]int, len(keys))
	var wg sync.WaitGroup
	for i, key := range keys {
		wg.Go(func() {
			got[i] = cache.Get(key)
		})
	}
	wg.Wait()
	fmt.Println("f ran", runs.Load(), "times")
	fmt.Println(got)
}
