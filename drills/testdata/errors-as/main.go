package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func main() {
	_, err := os.Open("/no/such/dir/config.json")
	err = fmt.Errorf("load config: %w", err)

	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		fmt.Println(pathErr.Op, pathErr.Path)
	}
	fmt.Println(errors.Is(err, fs.ErrNotExist))
	fmt.Println(os.IsNotExist(err))
}
