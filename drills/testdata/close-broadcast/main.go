package main

import (
	"fmt"
	"slices"
	"sync"
)

func main() {
	stop := make(chan struct{})
	stopped := make(chan int, 3)
	var wg sync.WaitGroup
	for id := range 3 {
		wg.Go(func() {
			<-stop
			stopped <- id
		})
	}
	close(stop)
	wg.Wait()
	close(stopped)

	var ids []int
	for id := range stopped {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	fmt.Println(ids)
}
