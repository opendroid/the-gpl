package main

import (
	"fmt"
	"strconv"
)

type item struct{ n int }

func (it *item) byPointer() string { return strconv.Itoa(it.n) }
func (it item) byValue() string    { return strconv.Itoa(it.n) }

func main() {
	items := []item{{1}, {2}, {3}}
	var ptrs, vals []func() string
	for _, it := range items {
		ptrs = append(ptrs, it.byPointer)
		vals = append(vals, it.byValue)
	}

	var p, v []string
	for i := range items {
		p = append(p, ptrs[i]())
		v = append(v, vals[i]())
	}
	fmt.Println(p, v)
}
