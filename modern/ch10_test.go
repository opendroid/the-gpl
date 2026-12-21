package modern_test

import (
	_ "embed" // needed for //go:embed into a string or []byte
	"fmt"
)

// greeting holds the contents of testdata/hello.txt, compiled into the binary.
//
//go:embed testdata/hello.txt
var greeting string

func Example_embed() {
	fmt.Print(greeting)
	// Output: hello, gopher
}
