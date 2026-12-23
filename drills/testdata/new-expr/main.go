package main

import (
	"encoding/json"
	"fmt"
)

type Config struct {
	Retries *int  `json:"retries,omitempty"`
	Debug   *bool `json:"debug,omitempty"`
}

func main() {
	a, b := new(0), new(0)
	fmt.Println(*a == *b, a == b)

	out, _ := json.Marshal(Config{Retries: new(0)})
	fmt.Println(string(out))
}
