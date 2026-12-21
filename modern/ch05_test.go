package modern_test

import (
	"errors"
	"fmt"
	"io/fs"
	"iter"
	"log/slog"
	"os"
)

func Example_errorWrapping() {
	_, err := os.Open("/no/such/file")
	err = fmt.Errorf("loading config: %w", err) // %w keeps the cause
	fmt.Println(err)
	fmt.Println(errors.Is(err, fs.ErrNotExist)) // looks through the wrapping
	// Output:
	// loading config: open /no/such/file: no such file or directory
	// true
}

func Example_slog() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		// Drop the time so this example's output is repeatable.
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && len(groups) == 0 {
				return slog.Attr{}
			}
			return a
		},
	}))
	logger.Info("fetched", "url", "https://go.dev", "status", 200)
	// Output: level=INFO msg=fetched url=https://go.dev status=200
}

func Example_loopVar() {
	var prints []func()
	for _, s := range []string{"a", "b", "c"} {
		prints = append(prints, func() { fmt.Println(s) }) // each closure gets its own s
	}
	for _, p := range prints {
		p()
	}
	// Output:
	// a
	// b
	// c
}

// Squares yields 1, 4, 9, ... for as long as the loop asks for more.
func Squares() iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 1; ; i++ {
			if !yield(i * i) {
				return // the loop broke out
			}
		}
	}
}

func Example_iterators() {
	for sq := range Squares() {
		if sq > 50 {
			break
		}
		fmt.Print(sq, " ")
	}
	fmt.Println()
	// Output: 1 4 9 16 25 36 49
}

// Map returns f applied to each element of s, for any element types T and U.
func Map[T, U any](s []T, f func(T) U) []U {
	out := make([]U, 0, len(s))
	for _, v := range s {
		out = append(out, f(v))
	}
	return out
}

func Example_genericFunc() {
	lengths := Map([]string{"go", "gopher"}, func(s string) int { return len(s) })
	fmt.Println(lengths)
	// Output: [2 6]
}

func Example_minMax() {
	fmt.Println(max(3, 7, 1), min(2.5, -1), max("go", "gopher"))
	// Output: 7 -1 gopher
}
