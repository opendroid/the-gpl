package modern_test

import (
	"fmt"
	"io"
	"math/rand/v2"
	"strings"
)

func Example_rangeInt() {
	for i := range 3 {
		fmt.Println(i)
	}
	// Output:
	// 0
	// 1
	// 2
}

func Example_readAll() {
	body := strings.NewReader("hello, gopher") // stands in for resp.Body
	b, err := io.ReadAll(body)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(b))

	n, _ := io.Copy(io.Discard, strings.NewReader("thrown away"))
	fmt.Println(n, "bytes discarded")
	// Output:
	// hello, gopher
	// 11 bytes discarded
}

func Example_randV2() {
	// The top-level functions are seeded for you: no rand.Seed call.
	fmt.Println(rand.IntN(10) < 10)

	// For a repeatable sequence, make your own generator with a fixed seed.
	r := rand.New(rand.NewPCG(1, 2))
	fmt.Println(r.IntN(100), r.IntN(100), r.IntN(100))
	// Output:
	// true
	// 76 61 78
}
