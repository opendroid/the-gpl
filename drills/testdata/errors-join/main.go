package main

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrShort   = errors.New("shorter than 8")
	ErrNoDigit = errors.New("no digit")
)

func check(password string) error {
	var errs []error
	if len(password) < 8 {
		errs = append(errs, ErrShort)
	}
	if !strings.ContainsAny(password, "0123456789") {
		errs = append(errs, ErrNoDigit)
	}
	return errors.Join(errs...)
}

func main() {
	err := check("gopher")
	fmt.Println(errors.Is(err, ErrNoDigit))
	fmt.Printf("%q\n", err)
	fmt.Println(check("gopher2027") == nil)
}
