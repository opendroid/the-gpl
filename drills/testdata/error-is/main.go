package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

func find(id int) error {
	return fmt.Errorf("find %d: %w", id, ErrNotFound)
}

func main() {
	err := find(42)
	fmt.Println(err == ErrNotFound)
	fmt.Println(errors.Is(err, ErrNotFound))
	fmt.Println(err)
}
