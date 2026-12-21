package modern_test

import (
	"fmt"
	"strings"
)

func Example_numberLiterals() {
	fmt.Println(1_000_000, 0b1010, 0o17, 0x1p-2)
	// Output: 1000000 10 15 0.25
}

func Example_signedShift() {
	n := 3 // an int: no uint(n) conversion needed
	fmt.Println(1 << n)
	// Output: 8
}

func Example_stringsBuilder() {
	var b strings.Builder
	for i := range 3 {
		fmt.Fprintf(&b, "[%d]", i)
	}
	fmt.Println(b.String())
	// Output: [0][1][2]
}

func Example_cut() {
	key, value, found := strings.Cut("lang=go", "=")
	fmt.Println(key, value, found)

	dir, file, _ := strings.CutLast("src/net/http/server.go", "/")
	fmt.Println(dir, file)
	// Output:
	// lang go true
	// src/net/http server.go
}
