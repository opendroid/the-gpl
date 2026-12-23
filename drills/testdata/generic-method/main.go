package main

import (
	"fmt"
	"strconv"
)

type box[T any] struct{ v T }

func (b box[T]) Get() T { return b.v }

func (b box[T]) Map[U any](f func(T) U) box[U] { return box[U]{f(b.v)} }

func main() {
	b := box[int]{7}
	fmt.Println(b.Map(strconv.Itoa), b.Map(func(n int) bool { return n > 5 }))

	_, getOK := any(b).(interface{ Get() int })
	_, mapOK := any(b).(interface {
		Map(func(int) string) box[string]
	})
	fmt.Println(getOK, mapOK)
}
