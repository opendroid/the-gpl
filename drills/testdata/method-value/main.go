package main

import "fmt"

type greeter struct{ name string }

func (g greeter) hello() string     { return "hi " + g.name }
func (g *greeter) helloPtr() string { return "hi " + g.name }

func main() {
	g := greeter{name: "ana"}
	f := g.hello
	fp := g.helloPtr
	g.name = "bo"
	fmt.Println(f(), fp())

	fmt.Println(greeter.hello(greeter{name: "cy"}), (*greeter).helloPtr(&g))
}
