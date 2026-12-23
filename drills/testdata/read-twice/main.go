package main

import (
	"fmt"
	"io"
	"strings"
)

func main() {
	body := strings.NewReader("hello")

	first, err := io.ReadAll(body)
	fmt.Printf("%q %v\n", first, err)

	second, err := io.ReadAll(body)
	fmt.Printf("%q %v\n", second, err)
}
