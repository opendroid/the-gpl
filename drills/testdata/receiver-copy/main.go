package main

import "fmt"

type counter struct{ n int }

func (c counter) incValue()    { c.n++ }
func (c *counter) incPointer() { c.n++ }

func main() {
	var c counter
	c.incValue()
	c.incValue()
	c.incPointer()
	fmt.Println(c.n)

	cs := []counter{{}, {}}
	for _, c := range cs {
		c.incPointer()
	}
	fmt.Println(cs)

	for i := range cs {
		cs[i].incPointer()
	}
	fmt.Println(cs)
}
