package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type Event struct {
	Name string    `json:"name"`
	At   time.Time `json:"at,omitempty"`
	Done time.Time `json:"done,omitzero"`
	Tags []string  `json:"tags,omitempty"`
	Seen []string  `json:"seen,omitzero"`
}

func main() {
	for _, e := range []Event{
		{Name: "a", Tags: []string{}, Seen: []string{}},
		{Name: "b"},
	} {
		out, _ := json.Marshal(e)
		fmt.Println(string(out))
	}
}
