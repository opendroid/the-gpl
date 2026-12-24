package main

import "fmt"

type sizer interface{ Size() int }

type file struct{}

func (file) Size() int     { return 10 }
func (file) Error() string { return "file error" }

func describe(x any) string {
	switch v := x.(type) {
	case error:
		return "error: " + v.Error()
	case sizer:
		return fmt.Sprint("size ", v.Size())
	case nil:
		return "nil"
	case int, int64:
		return fmt.Sprintf("integer %T", v)
	default:
		return fmt.Sprintf("other %T", v)
	}
}

func main() {
	for _, x := range []any{file{}, 42, int64(7), nil, 3.5} {
		fmt.Println(describe(x))
	}
}
