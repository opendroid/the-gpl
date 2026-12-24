package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type person struct {
	name string
	age  int
}

func main() {
	people := []person{{"bo", 30}, {"ana", 25}, {"cy", 30}, {"al", 25}}

	byAge := slices.Clone(people)
	slices.SortStableFunc(byAge, func(a, b person) int {
		return cmp.Compare(a.age, b.age)
	})
	fmt.Println(byAge)

	slices.SortFunc(people, func(a, b person) int {
		return cmp.Or(
			cmp.Compare(b.age, a.age),
			strings.Compare(a.name, b.name),
		)
	})
	fmt.Println(people)
}
