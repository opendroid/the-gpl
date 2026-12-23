package main

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
)

type User struct {
	Name string
	ID   int `json:"id"`
	age  int
}

func main() {
	data := []byte(`{"NAME": "Ana", "ID": 7, "age": 30}`)

	var a, b User
	fmt.Println(json.Unmarshal(data, &a), a)
	fmt.Println(jsonv2.Unmarshal(data, &b), b)

	out, _ := json.Marshal(a)
	fmt.Println(string(out))
}
