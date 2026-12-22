package main

import (
	"fmt"
	"runtime"
	"time"
)

func first(replies chan string) string {
	for i := range 3 {
		go func() {
			time.Sleep(time.Duration(i+1) * time.Millisecond)
			replies <- fmt.Sprint("reply ", i)
		}()
	}
	return <-replies
}

func main() {
	first(make(chan string, 3))
	time.Sleep(100 * time.Millisecond)
	fmt.Println("goroutines after buffered:", runtime.NumGoroutine())

	first(make(chan string))
	time.Sleep(100 * time.Millisecond)
	fmt.Println("goroutines after unbuffered:", runtime.NumGoroutine())
}
