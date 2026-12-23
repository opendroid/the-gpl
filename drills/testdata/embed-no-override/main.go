package main

import "fmt"

type animal struct{}

func (animal) sound() string   { return "..." }
func (a animal) speak() string { return "says " + a.sound() }

type dog struct{ animal }

func (dog) sound() string { return "woof" }

type sounder interface{ sound() string }

func speak(s sounder) string { return "says " + s.sound() }

func main() {
	d := dog{}
	fmt.Println(d.sound(), d.speak())
	fmt.Println(speak(d))
}
