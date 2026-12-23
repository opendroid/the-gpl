package main

import (
	"fmt"
	"io"
	"strings"
)

type short struct{}

func (short) Write(p []byte) (int, error) { return len(p) - 1, nil }

func main() {
	n, err := fmt.Fprint(short{}, "hello")
	fmt.Println(n, err)

	_, err = io.Copy(short{}, strings.NewReader("hello"))
	fmt.Println(err)
}
