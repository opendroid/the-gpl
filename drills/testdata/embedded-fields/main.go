package main

import (
	"encoding/json"
	"fmt"
)

type Base struct {
	ID   int
	Name string
}

type User struct {
	Base
	Name string
}

func main() {
	u := User{ID: 1, Name: "ana"}
	fmt.Printf("%d %q %q\n", u.ID, u.Name, u.Base.Name)

	u.Base.Name = "base"
	out, _ := json.Marshal(u)
	fmt.Println(string(out))
}
