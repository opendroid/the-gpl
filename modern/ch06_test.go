package modern_test

import (
	"fmt"
	"iter"
	"math/bits"
	"slices"
	"strconv"
)

// Stack is a generic type: one definition serves every element type.
type Stack[T any] struct{ items []T }

// Push adds v to the top of the stack.
func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

// Pop removes and returns the top item; ok is false if the stack is empty.
func (s *Stack[T]) Pop() (v T, ok bool) {
	if len(s.items) == 0 {
		return v, false
	}
	v = s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

func Example_genericType() {
	var s Stack[string]
	s.Push("a")
	s.Push("b")
	v, ok := s.Pop()
	fmt.Println(v, ok)
	// Output: b true
}

// MapTo is a generic method (Go 1.27): it declares its own type parameter U.
func (s *Stack[T]) MapTo[U any](f func(T) U) []U {
	out := make([]U, 0, len(s.items))
	for _, v := range s.items {
		out = append(out, f(v))
	}
	return out
}

func Example_genericMethod() {
	var s Stack[int]
	s.Push(1)
	s.Push(20)
	fmt.Println(s.MapTo(strconv.Itoa)) // U is inferred as string
	// Output: [1 20]
}

// BitSet is a set of small non-negative integers, one bit per member.
type BitSet struct{ words []uint64 }

// Add puts x in the set.
func (s *BitSet) Add(x int) {
	i := x / 64
	if i >= len(s.words) {
		s.words = append(s.words, make([]uint64, i+1-len(s.words))...)
	}
	s.words[i] |= 1 << (x % 64)
}

// Len counts the members, one word at a time.
func (s *BitSet) Len() int {
	n := 0
	for _, w := range s.words {
		n += bits.OnesCount64(w)
	}
	return n
}

// All yields the members in increasing order.
func (s *BitSet) All() iter.Seq[int] {
	return func(yield func(int) bool) {
		for i, w := range s.words {
			for w != 0 {
				if !yield(64*i + bits.TrailingZeros64(w)) {
					return
				}
				w &= w - 1 // clear the lowest set bit
			}
		}
	}
}

func Example_bitSetAll() {
	var s BitSet
	for _, x := range []int{144, 1, 42, 9} {
		s.Add(x)
	}
	fmt.Println(slices.Collect(s.All()), s.Len())
	// Output: [1 9 42 144] 4
}
