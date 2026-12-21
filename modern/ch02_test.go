package modern_test

import (
	"fmt"
	"math/bits"
)

func Example_newExpr() {
	type Options struct {
		Retries *int // nil means "use the default"
	}
	opts := Options{Retries: new(3)} // a pointer to a new int holding 3
	fmt.Println(*opts.Retries)
	// Output: 3
}

// Set is a generic alias: Set[string] and map[string]bool are the same type.
type Set[K comparable] = map[K]bool

func Example_typeAlias() {
	type Meters float64    // a new type, distinct from float64
	type Distance = Meters // an alias: another name for Meters

	double := func(m Meters) Meters { return 2 * m }
	var d Distance = 21
	fmt.Printf("%T %v\n", d, double(d)) // no conversion: Distance and Meters are one type

	count := func(m map[string]bool) int { return len(m) }
	seen := Set[string]{"go": true}
	fmt.Println(count(seen)) // no conversion here either
	// Output:
	// modern_test.Meters 42
	// 1
}

func Example_mathBits() {
	fmt.Println(bits.OnesCount64(0xFF))   // set bits
	fmt.Println(bits.Len64(1000))         // bits needed to hold 1000
	fmt.Println(bits.TrailingZeros64(96)) // 96 = 0b110_0000
	// Output:
	// 8
	// 10
	// 5
}
