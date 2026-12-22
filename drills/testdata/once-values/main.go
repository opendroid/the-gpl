package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
)

var loads atomic.Int32

var loadConfig = sync.OnceValues(func() (map[string]string, error) {
	loads.Add(1)
	return nil, errors.New("config.json: not found")
})

func main() {
	errs := make([]error, 3)
	var wg sync.WaitGroup
	for i := range 3 {
		wg.Go(func() {
			_, errs[i] = loadConfig()
		})
	}
	wg.Wait()
	fmt.Println("loads:", loads.Load())
	fmt.Println(errs)
}
