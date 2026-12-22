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
		ID: "errors-join", Chapter: 5,
		Title:    "Joining errors",
		Question: "`check` finds two problems with the password `gopher` and joins them. What do the three lines print?",
		Answer:   "`true`, then `\"shorter than 8\\nno digit\"`, then `true`. `errors.Join` (Go 1.20) wraps every non-nil error it is given, and `errors.Is` checks each of them, so it finds `ErrNoDigit` even though it came second. The joined message puts each error on its own line. Given no errors, or only nil ones, `Join` returns nil, so a good password gets a nil error and the caller's `err != nil` check still works.",
	},
	{
		ID: "errors-as", Chapter: 5,
		Title:    "Getting details out of a wrapped error",
		Question: "Opening a missing file fails, and the error is wrapped with `%w`. What do the three lines print?",
		Answer:   "`open /no/such/dir/config.json`, then `true`, then `false`. `errors.As` walks the chain that `%w` built, finds the `*fs.PathError` inside and points `pathErr` at it, so its fields can be read. `errors.Is` walks the same chain: the path error holds `syscall.ENOENT`, which matches `fs.ErrNotExist`. `os.IsNotExist` predates wrapping: it knows the `os` package's own error types but not `%w`, so it misses this one. Use `errors.Is(err, fs.ErrNotExist)` instead.",
	},
	{
		ID: "loop-variables", Chapter: 5, Older: []string{"1.21"},
		Title:    "Closures in a loop",
		Question: "The loop saves a function on each of its three passes, and then the program calls them all. What does it print when go.mod says `go 1.21`, and under the latest Go?",
		Answer:   "With `go 1.21` it prints `[3 3 3]`: the loop has one `i`, every closure shares it, and by the time they run it holds 3. From `go 1.22` on it prints `[0 1 2]`: each pass gets a new `i`, so each closure keeps its own. The go line decides, not the toolchain: a new toolchain still builds a `go 1.21` module the old way.",
	},
	{
		ID: "range-func-break", Chapter: 5,
		Title:    "Stopping an iterator early",
		Question: "`count` is an iterator, and the loop breaks after it gets `1`. What does it print?",
		Answer:   "`yield 0`, `got 0`, `yield 1`, `got 1`, then `stopped early`, and never `ran to the end`. In a range-over-func loop (Go 1.23), the loop body becomes the `yield` function: each call to `yield` runs the body once. When the body breaks, `yield` returns false, and the iterator must stop calling it, as `count` does by returning. An iterator that ignored the false and called `yield` again would make the program panic.",
	},
	{
		ID: "variadic-shared", Chapter: 5,
		Title:    "Passing a slice to a variadic function",
		Question: "`zeroFirst` sets its first argument to zero. What do the two lines print?",
		Answer:   "`[0 2 3]`, then `1 2`. Called with `s...`, the function gets `s` itself as `nums`: the same backing array, not a copy, so the write shows up in `s`. Called with separate values, Go builds a new slice to hold them, and `a` and `b` are copied into it, so they don't change.",
	},
	{
		ID: "defer-arguments", Chapter: 5,
		Title:    "Deferred calls and their arguments",
		Question: "Two calls are deferred while `x` is 1, and then `x` becomes 2. What does it print, and in what order?",
		Answer:   "`main ends with x = 2`, then `deferred closure sees x = 2`, then `deferred call got x = 1`. Deferred calls run when the function returns, the last one deferred first, so the closure runs before the `Println` deferred above it. A deferred call's arguments are evaluated when the `defer` statement runs, so that `Println` got 1. The closure takes no arguments: it reads `x` when it runs, and by then `x` is 2.",
	},
	{
		ID: "named-result-defer", Chapter: 5,
		Title:    "A deferred function changes the result",
		Question: "Both functions return 21, and a deferred function then doubles `n`. What does it print?",
		Answer:   "`42 21`. In `named`, `return 21` sets the named result `n` to 21, then the deferred function doubles it, and the caller gets `n` as it is at the end: 42. In `unnamed`, `return n` copies 21 into the unnamed result before the deferred function runs; doubling the local `n` afterwards changes nothing the caller sees. Named results are how a deferred function changes what a function returns, as the next drill does with an error.",
	},
	{
		ID: "recover-error", Chapter: 5,
		Title:    "Turning a panic into an error",
		Question: "Dividing by zero panics. What do the two lines print?",
		Answer:   "`3 <nil>`, then `0 divide 7 by 0: runtime error: integer divide by zero`. The deferred function runs as the panic unwinds `divide`: `recover` stops the panic and returns its value, and the function sets the named result `err`. `divide` then returns normally, and `q` is 0 because the division never finished. `recover` does this only when a deferred function calls it directly, in the goroutine that panicked.",
	},
	{
		ID: "panic-nil", Chapter: 5, Older: []string{"1.20"},
		Title:    "Recovering from panic(nil)",
		Question: "The first function returns normally; the second panics with `nil`. What does `try` print with `go 1.20` in go.mod, and under the latest Go?",
		Answer:   "With `go 1.20`, both lines say `recovered <nil> (<nil>)`: `recover` returns nil both when nothing panicked and for `panic(nil)`, so code that checks `recover() != nil` takes that panic for a normal return. Since Go 1.21, `panic(nil)` panics with a `*runtime.PanicNilError` instead, a runtime error the second line shows. The go line decides: a module that says `go 1.20` or older keeps the old behavior through the `panicnil` GODEBUG setting.",
	},
}
