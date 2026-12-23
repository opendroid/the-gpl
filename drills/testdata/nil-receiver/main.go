package main

import "fmt"

type logger struct{ prefix string }

func (l *logger) log(msg string) {
	if l == nil {
		return
	}
	fmt.Println(l.prefix + msg)
}

func (l logger) name() string { return l.prefix }

func main() {
	var quiet *logger
	quiet.log("hidden")

	loud := &logger{prefix: "> "}
	loud.log("shown")

	defer func() {
		fmt.Println(recover())
	}()
	fmt.Println(quiet.name())
}
