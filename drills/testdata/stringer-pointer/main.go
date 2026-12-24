package main

import "fmt"

type temp struct{ c float64 }

func (t *temp) String() string { return fmt.Sprintf("%.1f°C", t.c) }

func main() {
	t := temp{21.5}
	fmt.Println(t, &t)
	fmt.Println([]temp{t}, []*temp{&t})
}
