package modern_test

import (
	"fmt"
	"reflect"
)

func Example_reflectFields() {
	type Point struct {
		X int `json:"x"`
		Y int `json:"y"`
	}
	for f := range reflect.TypeFor[Point]().Fields() {
		fmt.Println(f.Name, f.Type, f.Tag.Get("json"))
	}
	// Output:
	// X int x
	// Y int y
}
