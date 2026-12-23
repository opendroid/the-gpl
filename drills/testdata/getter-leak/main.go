package main

import (
	"fmt"
	"slices"
)

type roster struct{ names []string }

func (r *roster) Names() []string     { return r.names }
func (r *roster) SafeNames() []string { return slices.Clone(r.names) }

func main() {
	r := roster{names: []string{"ana", "bo"}}

	n := r.Names()
	n[0] = "eve"
	n = append(n, "cy")

	s := r.SafeNames()
	s[1] = "zed"

	fmt.Println(r.names, len(r.names), n)
}
