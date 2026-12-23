package main

import (
	"errors"
	"fmt"
)

type notFound struct{ name string }

func (e notFound) Error() string { return e.name + " not found" }

func main() {
	err := fmt.Errorf("lookup: %w", notFound{name: "x"})

	_, asPointer := errors.AsType[*notFound](err)
	v, asValue := errors.AsType[notFound](err)
	_, asserted := err.(notFound)
	fmt.Println(asPointer, asValue, v.name, asserted)
}
