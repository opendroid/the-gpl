package main

import (
	"flag"
	"fmt"
	"strings"
)

type list []string

func (l *list) String() string     { return strings.Join(*l, ",") }
func (l *list) Set(s string) error { *l = append(*l, s); return nil }

func main() {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	var tags list
	fs.Var(&tags, "tag", "a tag; repeat for more")
	level := fs.Int("level", 1, "how much to log")

	err := fs.Parse([]string{"-tag", "a", "-level", "2", "-tag", "b", "-level", "3"})
	fmt.Println(tags, len(tags), *level, err)
}
