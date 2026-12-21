package drills

// drills lists every drill, in chapter order. Each needs testdata/<id>/main.go,
// testdata/<id>/output.txt for the latest Go, and one
// testdata/<id>/output-go<v>.txt per version in Older. Run
// `go test ./drills -update` to write the output files, then read them.
var drills = []Drill{
	{
		ID: "error-is", Chapter: 5,
		Title:    "Comparing a wrapped error",
		Question: "`find` wraps `ErrNotFound` with `%w`. What do the three lines print?",
		Answer:   "`false`, then `true`, then `find 42: not found`. Wrapping makes a new error value, so `==` no longer matches the sentinel. `errors.Is` follows the chain that `%w` builds and finds it there. The message keeps both parts. This has worked since Go 1.13.",
	},
	{
		ID: "loop-variables", Chapter: 5, Older: []string{"1.21"},
		Title:    "Closures in a loop",
		Question: "The loop saves a function on each of its three passes, and then the program calls them all. What does it print when go.mod says `go 1.21`, and under the latest Go?",
		Answer:   "With `go 1.21` it prints `[3 3 3]`: the loop has one `i`, every closure shares it, and by the time they run it holds 3. From `go 1.22` on it prints `[0 1 2]`: each pass gets a new `i`, so each closure keeps its own. The go line decides, not the toolchain: a new toolchain still builds a `go 1.21` module the old way.",
	},
}
