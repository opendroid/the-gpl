package main

import "fmt"

type parseError struct{ line int }

func (e *parseError) Error() string { return fmt.Sprintf("line %d", e.line) }

func check(bad bool) error {
	var e *parseError
	if bad {
		e = &parseError{line: 3}
	}
	return e
}

func checkFixed(bad bool) error {
	if bad {
		return &parseError{line: 3}
	}
	return nil
}

func main() {
	err := check(false)
	fmt.Printf("%v %v %T\n", err == nil, err, err)
	fmt.Println(checkFixed(false) == nil)
}
