package main

import (
	"fmt"
	"strconv"
)

func main() {
	total := 0
	var err error
	for _, s := range []string{"1", "2", "x", "4"} {
		n, err := strconv.Atoi(s)
		if err != nil {
			break
		}
		total += n
	}
	fmt.Println(total, err)
}
