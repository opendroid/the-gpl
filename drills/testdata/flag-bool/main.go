package main

import (
	"flag"
	"fmt"
)

func parse(args ...string) {
	fs := flag.NewFlagSet("tool", flag.ContinueOnError)
	verbose := fs.Bool("v", false, "verbose output")
	sep := fs.String("s", " ", "separator")
	fs.Parse(args)
	fmt.Printf("v=%t s=%q args=%q\n", *verbose, *sep, fs.Args())
}

func main() {
	parse("-v", "false", "-s", ",")
	parse("-v=false", "-s", ",")
	parse("--s=,", "x", "-v")
}
