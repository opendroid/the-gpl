package modern_test

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"maps"
	"slices"
	"time"
)

func Example_slicesPackage() {
	langs := []string{"go", "c", "rust"}
	slices.Sort(langs)
	fmt.Println(langs, slices.Contains(langs, "go"), slices.Index(langs, "rust"))

	slices.Reverse(langs)
	fmt.Println(langs, slices.Equal(langs, []string{"rust", "go", "c"}))
	// Output:
	// [c go rust] true 2
	// [rust go c] true
}

func Example_sortedKeys() {
	stock := map[string]int{"pears": 3, "apples": 5, "figs": 0}
	for _, fruit := range slices.Sorted(maps.Keys(stock)) {
		fmt.Println(fruit, stock[fruit])
	}
	fmt.Println(maps.Equal(stock, map[string]int{"figs": 0, "pears": 3, "apples": 5}))
	// Output:
	// apples 5
	// figs 0
	// pears 3
	// true
}

func Example_clear() {
	m := map[string]int{"a": 1, "b": 2}
	clear(m) // deletes every entry
	fmt.Println(len(m))

	s := []int{1, 2, 3}
	clear(s) // zeroes every element; the length stays
	fmt.Println(s, len(s))
	// Output:
	// 0
	// [0 0 0] 3
}

func Example_promotedFieldKeys() {
	type Address struct{ City string }
	type Person struct {
		Address
		Name string
	}
	p := Person{Name: "Ana", City: "Lisbon"} // City is promoted from Address
	fmt.Println(p.Name, p.City)
	// Output: Ana Lisbon
}

func Example_omitzero() {
	type Event struct {
		Name  string    `json:"name"`
		Start time.Time `json:"start,omitempty"` // a struct is never "empty"
		End   time.Time `json:"end,omitzero"`    // the zero time is left out
	}
	b, _ := json.Marshal(Event{Name: "launch"})
	fmt.Println(string(b))
	// Output: {"name":"launch","start":"0001-01-01T00:00:00Z"}
}

func Example_jsonV2() {
	data := []byte(`{"name": "a", "name": "b"}`) // a duplicate name
	var v struct {
		Name string `json:"name"`
	}
	fmt.Println(json.Unmarshal(data, &v), v.Name)  // v1: the last one wins
	fmt.Println(jsonv2.Unmarshal(data, &v) != nil) // v2: it is an error
	// Output:
	// <nil> b
	// true
}
