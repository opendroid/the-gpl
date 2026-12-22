package main

import "fmt"

func main() {
	queue := make(chan int, 2)
	for job := range 4 {
		select {
		case queue <- job:
			fmt.Println("queued", job)
		default:
			fmt.Println("dropped", job)
		}
	}
	close(queue)
	for job := range queue {
		fmt.Println("ran", job)
	}
}
