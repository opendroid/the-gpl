package modern_test

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func Example_atomicTypes() {
	var hits atomic.Int64 // the zero value is ready to use
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { hits.Add(1) })
	}
	wg.Wait()
	fmt.Println(hits.Load())
	// Output: 100
}

func Example_onceValue() {
	loads := 0
	config := sync.OnceValue(func() map[string]string {
		loads++ // stands in for an expensive load
		return map[string]string{"theme": "light"}
	})
	a, b := config()["theme"], config()["theme"]
	fmt.Println(a, b, "loaded", loads, "time")
	// Output: light light loaded 1 time
}
