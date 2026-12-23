package main

import "fmt"

type stack []int

func (s stack) setTop(v int)    { s[len(s)-1] = v }
func (s stack) pushValue(v int) { s = append(s, v) }
func (s *stack) push(v int)     { *s = append(*s, v) }

func main() {
	s := stack{1, 2}
	s.setTop(9)
	s.pushValue(3)
	fmt.Println(s)

	s.push(4)
	fmt.Println(s, len(s))
}
