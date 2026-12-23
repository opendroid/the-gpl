package main

import "fmt"

type set struct{ words []uint64 }

func (s *set) add(x int) {
	for x/64 >= len(s.words) {
		s.words = append(s.words, 0)
	}
	s.words[x/64] |= 1 << (x % 64)
}

func (s *set) has(x int) bool {
	return x/64 < len(s.words) && s.words[x/64]&(1<<(x%64)) != 0
}

func main() {
	var a set
	a.add(1)

	b := a
	b.add(2)
	b.add(100)
	b.add(3)
	fmt.Println(a.has(1), a.has(2), a.has(100), a.has(3))
	fmt.Println(b.has(1), b.has(2), b.has(100), b.has(3))
}
