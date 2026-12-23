package main

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"reflect"
	"slices"
)

func main() {
	var a []int
	b := []int{}
	fmt.Println(a == nil, b == nil, len(a), len(b))

	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	j2, _ := jsonv2.Marshal(a)
	fmt.Println(string(ja), string(jb), string(j2))

	fmt.Println(slices.Equal(a, b), reflect.DeepEqual(a, b))
}
