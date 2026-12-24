package main

import "fmt"

type config struct{ debug bool }

func main() {
	c := config{}
	var v any = c
	var p any = &c
	c.debug = true

	fmt.Println(v, v.(config).debug, p.(*config).debug)
}
