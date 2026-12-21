package modern_test

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func Example_waitGroupGo() {
	var wg sync.WaitGroup
	squares := make([]int, 5)
	for i := range squares {
		wg.Go(func() { // Add(1), go, and Done in one call
			squares[i] = i * i // each goroutine writes its own element
		})
	}
	wg.Wait()
	fmt.Println(squares)
	// Output: [0 1 4 9 16]
}

func Example_timerReset() {
	t := time.NewTimer(time.Millisecond)
	time.Sleep(10 * time.Millisecond) // the timer fires; nobody receives
	t.Reset(time.Hour)                // no need to stop and drain t.C first
	select {
	case <-t.C:
		fmt.Println("stale tick")
	default:
		fmt.Println("no stale tick")
	}
	// Output: no stale tick
}

func Example_context() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	select {
	case <-time.After(time.Second): // stands in for slow work
		fmt.Println("finished")
	case <-ctx.Done():
		fmt.Println(ctx.Err())
	}
	// Output: context deadline exceeded
}
