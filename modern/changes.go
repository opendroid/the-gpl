package modern

// changes is the content of the /modern page, in book order. Every version
// and Notes anchor was checked against that release's notes; every Decls
// entry is compiled and, for examples, run by go test.
//
// Write Before and Now in our own words. Never quote the book's text or code.
var changes = []Change{
	// Chapter 1: Tutorial
	{
		ID: "range-int", Chapter: 1, Section: "1.2", Go: "1.22", Notes: "language",
		Title:  "Counting loops: `for i := range n`",
		Before: "A loop that counts from 0 to n−1 needs all three parts: `for i := 0; i < n; i++`.",
		Now:    "`range` accepts an integer. `for i := range n` runs `i` from 0 to n−1, and `for range n` just repeats. Needs `go 1.22` or later in go.mod.",
		Decls:  []string{"Example_rangeInt"},
	},
	{
		ID: "rand", Chapter: 1, Section: "1.4", Go: "1.22", Notes: "math_rand_v2",
		Title:  "Random numbers: seeded for you, and `math/rand/v2`",
		Before: "`math/rand` started from the same seed in every run, so a program called `rand.Seed`, usually with the current time, to get different numbers each time.",
		Now:    "Since Go 1.20 the global generator is seeded randomly and `rand.Seed` is deprecated. Go 1.22 added `math/rand/v2`, with names such as `rand.IntN` and the generic `rand.N`. For a repeatable sequence, make a generator with a fixed seed. Neither package is for secrets: use `crypto/rand` for keys and tokens.",
		Decls:  []string{"Example_randV2"},
	},
	{
		ID: "ioutil", Chapter: 1, Section: "1.5", Go: "1.16", Notes: "ioutil",
		Title:  "`io/ioutil` is deprecated",
		Before: "A response body was read with `ioutil.ReadAll` and unwanted output went to `ioutil.Discard`. Whole files were read and written with `ioutil.ReadFile` and `ioutil.WriteFile`.",
		Now:    "Everything in `io/ioutil` moved to `io` and `os`: `io.ReadAll`, `io.Discard`, `os.ReadFile`, `os.WriteFile`, `os.ReadDir`, `os.MkdirTemp`. The old names still work but are deprecated.",
		Decls:  []string{"Example_readAll"},
	},

	// Chapter 2: Program Structure
	{
		ID: "new-expr", Chapter: 2, Section: "2.3.3", Go: "1.26", Notes: "language",
		Title:  "`new` takes a value: `new(3)`",
		Before: "`new(T)` takes a type and returns a pointer to its zero value. A pointer to a particular value needed a variable first, then its address.",
		Now:    "`new` also accepts an expression and returns a pointer to a new variable holding its value, as in `new(3)` or `new(time.Now())`. Handy for optional fields that are pointers, as in JSON. Needs `go 1.26` or later in go.mod.",
		Decls:  []string{"Example_newExpr"},
	},
	{
		ID: "type-alias", Chapter: 2, Section: "2.5", Go: "1.9", Notes: "language",
		Title:  "Type aliases: `type A = B`",
		Before: "A type declaration always makes a new, distinct type, so moving a type to another package broke every caller that named it.",
		Now:    "`type A = B` declares an alias: `A` is another name for `B`, and no conversion is needed between them. Aliases let a type move between packages gradually. Since Go 1.24 an alias can have type parameters.",
		Decls:  []string{"Set", "Example_typeAlias"},
	},
	{
		ID: "math-bits", Chapter: 2, Section: "2.6.2", Go: "1.9", Notes: "math-bits",
		Title:  "Counting bits: `math/bits`",
		Before: "Counting the set bits in a word meant writing your own population count, for example with a table built when the package is initialized.",
		Now:    "`bits.OnesCount64` counts them, and `bits.Len64`, `bits.TrailingZeros64` and `bits.RotateLeft64` cover other common tricks. On most architectures the compiler treats them as intrinsics, so they are fast. Exercises 2.3–2.5 are still worth doing by hand.",
		Decls:  []string{"Example_mathBits"},
	},

	// Chapter 3: Basic Data Types
	{
		ID: "number-literals", Chapter: 3, Section: "3.1", Go: "1.13", Notes: "language",
		Title:  "Binary, `0o` octal and `1_000_000` literals",
		Before: "Integer literals were decimal, octal with a leading `0`, or hexadecimal with `0x`. There was no binary form and no digit separator.",
		Now:    "`0b1010` is binary and `0o17` is octal (the old `017` still works). An underscore can separate digits, as in `1_000_000`. Hexadecimal floating-point literals such as `0x1p-2` arrived at the same time.",
		Decls:  []string{"Example_numberLiterals"},
	},
	{
		ID: "signed-shift", Chapter: 3, Section: "3.1", Go: "1.13", Notes: "language",
		Title:  "Shift counts can be signed",
		Before: "The count in `x << n` had to be unsigned, so code filled up with conversions such as `x << uint(n)`.",
		Now:    "Any integer type works as a shift count. A negative count causes a panic at run time.",
		Decls:  []string{"Example_signedShift"},
	},
	{
		ID: "strings-builder", Chapter: 3, Section: "3.5.4", Go: "1.10", Notes: "minor_library_changes",
		Title:  "Building strings: `strings.Builder`",
		Before: "A string built up piece by piece was written into a `bytes.Buffer`, and its `String` method copied the bytes into the result.",
		Now:    "`strings.Builder` has the same writing methods and returns the result without that copy. Keep `bytes.Buffer` for when you need the bytes or want to read them back.",
		Decls:  []string{"Example_stringsBuilder"},
	},
	{
		ID: "strings-cut", Chapter: 3, Section: "3.5.4", Go: "1.18", Notes: "minor_library_changes",
		Title:  "Splitting at a separator: `strings.Cut`",
		Before: "Splitting a string around a separator took `strings.Index` or `strings.LastIndex`, a check for −1, and slicing.",
		Now:    "`strings.Cut` returns the text before and after the first separator, and whether it was found. Go 1.27 adds `strings.CutLast` for the last one, which suits jobs such as splitting a path from its file name. `bytes` has both too.",
		Decls:  []string{"Example_cut"},
	},

	// Chapter 4: Composite Types
	{
		ID: "slices", Chapter: 4, Section: "4.2", Go: "1.21", Notes: "slices",
		Title:  "The `slices` package",
		Before: "Programs wrote their own small helpers for slices: reverse one, compare two, find an index, test membership.",
		Now:    "The `slices` package has generic versions for any element type: `Reverse`, `Equal`, `Index`, `Contains`, `Sort`, `BinarySearch`, `Insert`, `Delete`, `Compact`, `Max` and more.",
		Decls:  []string{"Example_slicesPackage"},
	},
	{
		ID: "sorted-keys", Chapter: 4, Section: "4.3", Go: "1.23", Notes: "library",
		Title:  "Map keys in order: `slices.Sorted(maps.Keys(m))`",
		Before: "Map iteration order is unspecified, and it varies on purpose. Printing a map in key order meant copying the keys into a slice and sorting it.",
		Now:    "`maps.Keys` returns an iterator over the keys, and `slices.Sorted` collects and sorts it in one call. The `maps` package (Go 1.21) also has `Equal`, `Clone`, `Copy` and `DeleteFunc`.",
		Decls:  []string{"Example_sortedKeys"},
	},
	{
		ID: "clear", Chapter: 4, Section: "4.3", Go: "1.21", Notes: "language",
		Title:  "Emptying a map: `clear(m)`",
		Before: "Emptying a map meant deleting each key in a loop, or making a new map.",
		Now:    "The built-in `clear(m)` deletes every entry. On a slice, `clear(s)` sets every element to its zero value and keeps the length.",
		Decls:  []string{"Example_clear"},
	},
	{
		ID: "promoted-keys", Chapter: 4, Section: "4.4.3", Go: "1.27", Notes: "language",
		Title:  "Promoted fields in struct literals",
		Before: "A promoted field such as `p.City` could be read and written, but a struct literal had to spell out the embedded struct: `Person{Address: Address{City: \"Lisbon\"}}`.",
		Now:    "A struct literal can name promoted fields directly, as in `Person{Name: \"Ana\", City: \"Lisbon\"}`. Needs `go 1.27` or later in go.mod.",
		Decls:  []string{"Example_promotedFieldKeys"},
	},
	{
		ID: "omitzero", Chapter: 4, Section: "4.5", Go: "1.24", Notes: "minor_library_changes",
		Title:  "JSON: the `omitzero` option",
		Before: "`omitempty` leaves out false, 0, nil, and empty strings, slices and maps, but never a struct. A zero `time.Time` came out as `\"0001-01-01T00:00:00Z\"`.",
		Now:    "`omitzero` leaves out a field whose value is zero, structs included. A type with an `IsZero() bool` method decides for itself what counts as zero.",
		Decls:  []string{"Example_omitzero"},
	},
	{
		ID: "json-v2", Chapter: 4, Section: "4.5", Go: "1.27", Notes: "jsonv2",
		Title:  "`encoding/json/v2`",
		Before: "There was one JSON package. It accepted an object with a duplicate name, keeping the last value, and let invalid UTF-8 through.",
		Now:    "`encoding/json/v2` rejects both by default and takes options on every call. `encoding/json` keeps its API and behavior but now runs on the v2 code, which unmarshals significantly faster, so there is no need to migrate.",
		Decls:  []string{"Example_jsonV2"},
	},

	// Chapter 5: Functions
	{
		ID: "error-wrapping", Chapter: 5, Section: "5.4", Go: "1.13", Notes: "error_wrapping",
		Title:  "Wrapping errors: `%w` and `errors.Is`",
		Before: "Adding context with `fmt.Errorf(\"...: %v\", err)` made a new error that held only text, so callers could no longer test for the original error.",
		Now:    "`%w` wraps the cause instead. `errors.Is` checks whether any error in the chain matches a value, and `errors.As` finds one of a given type. Go 1.20 added `errors.Join` and allowed several `%w` in one call.",
		Decls:  []string{"Example_errorWrapping"},
	},
	{
		ID: "slog", Chapter: 5, Section: "5.4.1", Go: "1.21", Notes: "slog",
		Title:  "Structured logging: `log/slog`",
		Before: "The `log` package writes lines of text. Details such as a URL or a status code were formatted into the message.",
		Now:    "`log/slog` logs a message plus key-value pairs at a level, as text or JSON: `slog.Info(\"fetched\", \"url\", u)`. A handler decides the format and which levels to keep.",
		Decls:  []string{"Example_slog"},
	},
	{
		ID: "generic-funcs", Chapter: 5, Section: "5.5", Go: "1.18", Notes: "generics",
		Title:  "Generic functions",
		Before: "A function value has fixed parameter types, so a helper such as \"apply f to each element\" was written once per element type, or took `interface{}` and gave up type checking.",
		Now:    "Type parameters let one function serve many types. Callers rarely spell out the types: the compiler infers them. `any` is a new name for `interface{}`.",
		Decls:  []string{"Map", "Example_genericFunc"},
	},
	{
		ID: "iterators", Chapter: 5, Section: "5.6", Go: "1.23", Notes: "language",
		Title:  "Iterators: `range` over a function",
		Before: "A generator was a function that returned a closure, such as one that hands out the next square on each call. Callers looped by hand and decided when to stop.",
		Now:    "A function of type `iter.Seq[V]` works in a `for range` loop. It calls `yield` for each value and stops when `yield` returns false, which happens when the loop breaks. Many standard functions now return iterators, such as `maps.Keys` (Go 1.23) and `strings.Lines` (Go 1.24).",
		Decls:  []string{"Squares", "Example_iterators"},
	},
	{
		ID: "loopvar", Chapter: 5, Section: "5.6.1", Go: "1.22", Notes: "language",
		Title:  "Each loop iteration gets new variables",
		Before: "A `for` loop's variables were created once and updated by each iteration. A closure that captured one saw its last value, so you copied the variable inside the loop before capturing it.",
		Now:    "Each iteration now has its own variables, so the copy is no longer needed: this example prints a, b, c. It applies to modules whose go.mod says `go 1.22` or later. With `go 1.21`, the same code prints c three times.",
		Decls:  []string{"Example_loopVar"},
	},
	{
		ID: "min-max", Chapter: 5, Section: "5.7", Go: "1.21", Notes: "language",
		Title:  "Built-in `min` and `max`",
		Before: "There was no `min` or `max` for integers; `math.Min` and `math.Max` take only `float64`. Exercise 5.15 has you write variadic versions.",
		Now:    "`min` and `max` are built in. They take one or more arguments of any ordered type: integers, floats or strings.",
		Decls:  []string{"Example_minMax"},
	},

	// Chapter 6: Methods
	{
		ID: "generic-types", Chapter: 6, Section: "6.1", Go: "1.18", Notes: "generics",
		Title:  "Generic types and their methods",
		Before: "A container such as a stack held one element type, or held `interface{}` and needed a type assertion at every use.",
		Now:    "A type can have type parameters, as in `Stack[T any]`, and its methods use them. Until Go 1.27 a method could not declare type parameters of its own; see the next entry.",
		Decls:  []string{"Stack", "Stack.Push", "Stack.Pop", "Example_genericType"},
	},
	{
		ID: "generic-methods", Chapter: 6, Section: "6.1", Go: "1.27", Notes: "language",
		Title:  "Generic methods",
		Before: "From Go 1.18 to 1.26 a method could use its type's parameters but not declare new ones, so a function such as `MapTo` had to live at package level.",
		Now:    "A method can declare its own type parameters. Interface methods still can't, and a generic method does not satisfy an interface. Needs `go 1.27` or later in go.mod.",
		Decls:  []string{"Stack.MapTo", "Example_genericMethod"},
	},
	{
		ID: "bitset-iterator", Chapter: 6, Section: "6.5", Go: "1.23", Notes: "language",
		Title:  "A bit set with an iterator",
		Before: "Exercise 6.4 adds an `Elems` method that returns the members as a slice, ready for a `range` loop. Counting members took a bit-counting loop over each word.",
		Now:    "A method can return `iter.Seq[int]`, so callers `range` over the set without building a slice, or collect it with `slices.Collect`. `bits.OnesCount64` and `bits.TrailingZeros64` do the bit work.",
		Decls:  []string{"BitSet", "BitSet.Add", "BitSet.Len", "BitSet.All", "Example_bitSetAll"},
	},

	// Chapter 7: Interfaces
	{
		ID: "constraints", Chapter: 7, Section: "7.2", Go: "1.18", Notes: "generics",
		Title:  "Interfaces as type constraints",
		Before: "An interface listed methods, and a type satisfied it by having them. There was no way to say \"any integer or float type\".",
		Now:    "An interface can also list types, such as `~int | ~float64`, and then constrain a type parameter. `~int` includes named types whose underlying type is `int`. Such interfaces work only as constraints. `any` and `comparable` are built in, and `cmp.Ordered` (Go 1.21) covers the types that support `<`.",
		Decls:  []string{"Number", "Sum", "Example_constraints"},
	},
	{
		ID: "sort-func", Chapter: 7, Section: "7.6", Go: "1.21", Notes: "slices",
		Title:  "Sorting without `sort.Interface`",
		Before: "Sorting a slice meant defining a type with `Len`, `Less` and `Swap` methods, one type per sort order.",
		Now:    "`slices.SortFunc` takes a comparison function that returns a negative, zero or positive number. `cmp.Compare` writes one for you, and `cmp.Or` (Go 1.22) chains keys: the first nonzero result wins. Use `slices.SortStableFunc` to keep equal elements in order.",
		Decls:  []string{"Example_sortFunc"},
	},
	{
		ID: "servemux", Chapter: 7, Section: "7.7", Go: "1.22", Notes: "enhanced_routing_patterns",
		Title:  "Routing with methods and wildcards",
		Before: "`http.ServeMux` matched paths only. A handler checked `r.Method` itself and took IDs from the query string or by slicing the path.",
		Now:    "A pattern can name a method and wildcards, as in `\"GET /items/{id}\"`; the handler reads `r.PathValue(\"id\")`. A request with another method gets 405 Method Not Allowed. When two patterns overlap, the more specific one wins.",
		Decls:  []string{"Example_serveMux"},
	},
	{
		ID: "errors-astype", Chapter: 7, Section: "7.11", Go: "1.26", Notes: "minor_library_changes",
		Title:  "Checking errors: `errors.Is` and `errors.AsType`",
		Before: "`os.IsNotExist(err)` and type assertions on `err` don't look through errors wrapped with `%w`, so they miss a wrapped cause.",
		Now:    "Use `errors.Is(err, fs.ErrNotExist)` to match a value. Use `errors.AsType[*fs.PathError](err)` to get an error of a given type; unlike `errors.As`, it needs no target variable. Both look through wrapped errors.",
		Decls:  []string{"Example_errorsAsType"},
	},

	// Chapter 8: Goroutines and Channels
	{
		ID: "goroutine-leaks", Chapter: 8, Section: "8.4.4", Go: "1.27", Notes: "goroutineleak-profiles",
		Title:  "Finding leaked goroutines",
		Before: "A goroutine stuck forever, such as one sending on a channel nobody will read, showed up only in a dump of every goroutine.",
		Now:    "The `goroutineleak` profile lists goroutines blocked on a channel, mutex or other primitive that no running goroutine can reach, so they can never wake. Get it from `runtime/pprof`, or from `/debug/pprof/goroutineleak` with `net/http/pprof`. It finds a large class of leaks, not all of them.",
		Shell:  "# in the program: import _ \"net/http/pprof\" and serve HTTP on :6060\ngo tool pprof http://localhost:6060/debug/pprof/goroutineleak",
	},
	{
		ID: "waitgroup-go", Chapter: 8, Section: "8.5", Go: "1.25", Notes: "minor_library_changes",
		Title:  "Starting goroutines: `WaitGroup.Go`",
		Before: "Each goroutine in a group took `wg.Add(1)`, then `go func() { defer wg.Done(); ... }()`, and a way to get the loop variable into the closure.",
		Now:    "`wg.Go(f)` does the `Add` and the `Done` for you. With a new loop variable per iteration (Go 1.22), the closure can use `i` directly. `go fix` can rewrite the old pattern.",
		Decls:  []string{"Example_waitGroupGo"},
	},
	{
		ID: "timers", Chapter: 8, Section: "8.7", Go: "1.23", Notes: "library",
		Title:  "Timers: collected when unused, and no stale ticks",
		Before: "A ticker that was never stopped was never garbage collected, which is why `time.Tick` leaked once nothing received from it. Timer channels had a one-value buffer, so `Reset` and `Stop` could leave a stale value behind.",
		Now:    "Timers and tickers nobody refers to are collected even if never stopped, so `time.Tick` is fine in short-lived code. Timer channels are unbuffered: after `Reset` or `Stop` returns, no stale value arrives. From Go 1.23 to 1.26 this needed `go 1.23` or later in go.mod. Since Go 1.27, timer channels are always unbuffered.",
		Decls:  []string{"Example_timerReset"},
	},
	{
		ID: "context", Chapter: 8, Section: "8.9", Go: "1.7", Notes: "context",
		Title:  "Cancellation with `context`",
		Before: "Cancellation was a pattern you built: close a shared channel and have every goroutine check it in a `select`.",
		Now:    "A `context.Context` carries cancellation, deadlines and request-scoped values down a call chain. `WithCancel`, `WithTimeout` and `WithDeadline` create one, and goroutines watch `ctx.Done()`. `net/http`, `database/sql` and `os/exec` take one, and `signal.NotifyContext` (Go 1.16) cancels on Ctrl-C.",
		Decls:  []string{"Example_context"},
	},

	// Chapter 9: Concurrency with Shared Variables
	{
		ID: "atomic-types", Chapter: 9, Section: "9.4", Go: "1.19", Notes: "atomic_types",
		Title:  "Atomic types, and a revised memory model",
		Before: "`sync/atomic` had functions such as `atomic.AddInt64(&n, 1)` on plain integers. Nothing stopped other code from reading `n` directly, and on 32-bit systems a 64-bit value had to be aligned by hand.",
		Now:    "Types such as `atomic.Int64`, `atomic.Bool` and `atomic.Pointer[T]` allow only atomic access, and the 64-bit ones are aligned automatically. Go 1.19 also revised the Go memory model to match C, C++, Java, JavaScript, Rust and Swift: Go's atomics are sequentially consistent.",
		Decls:  []string{"Example_atomicTypes"},
	},
	{
		ID: "once-value", Chapter: 9, Section: "9.5", Go: "1.21", Notes: "minor_library_changes",
		Title:  "Lazy initialization: `sync.OnceValue`",
		Before: "Lazy initialization took a `sync.Once`, a variable for the result, and a function that called `Do` and then read the variable.",
		Now:    "`sync.OnceValue(f)` returns a function that calls `f` the first time and returns the same result every time after. `OnceValues` does the same for a value and an error, and `OnceFunc` for a function with no result.",
		Decls:  []string{"Example_onceValue"},
	},
	{
		ID: "gomaxprocs", Chapter: 9, Section: "9.8.3", Go: "1.25", Notes: "runtime",
		Title:  "`GOMAXPROCS` follows container CPU limits",
		Before: "`GOMAXPROCS` defaulted to the number of CPUs on the machine, even inside a container allowed to use only a few of them.",
		Now:    "On Linux the default is now the lower of the CPU count and the container's CPU limit (the cgroup bandwidth limit), and the runtime updates it if either changes. Setting `GOMAXPROCS` yourself turns this off.",
	},

	// Chapter 10: Packages and the Go Tool
	{
		ID: "embed", Chapter: 10, Section: "10.5", Go: "1.16", Notes: "embed",
		Title:  "Files in the binary: `//go:embed`",
		Before: "Templates, static files and test data shipped next to the binary, or were turned into Go source by a generator.",
		Now:    "A `//go:embed` comment fills a `string`, `[]byte` or `embed.FS` variable with files at build time. For a `string` or `[]byte`, import `embed` with a blank import, since no name from it is used.",
		Decls:  []string{"greeting", "Example_embed"},
	},
	{
		ID: "modules", Chapter: 10, Section: "10.7.1", Go: "1.11", Notes: "modules",
		Title:  "Modules replace `GOPATH`",
		Before: "All Go code lived in one workspace named by `GOPATH`. `go get` fetched the latest version of each dependency and recorded nothing about which version was used.",
		Now:    "A module is a tree of packages with a `go.mod` file that names its path and the versions it needs; `go.sum` holds their checksums. Modules arrived in Go 1.11 and became the default in 1.16. Since Go 1.18, `go get` only changes go.mod, and `go install pkg@version` installs commands.",
		Shell:  "go mod init example.com/hello                     # start a module\ngo get golang.org/x/net/html                      # add a dependency to go.mod\ngo install golang.org/x/tools/cmd/stringer@latest # install a command",
	},
	{
		ID: "go-line", Chapter: 10, Section: "10.7.3", Go: "1.21", Notes: "tools",
		Title:  "The `go` line is a minimum, and toolchains download themselves",
		Before: "Nothing recorded which Go release a program needed. The installed `go` command built it, however old.",
		Now:    "The `go` line in go.mod is a minimum. A `go` command (Go 1.21 or later) that is older than the line won't build the module itself: with the default `GOTOOLCHAIN=auto` it downloads the release the module needs and runs that, and with `GOTOOLCHAIN=local` it stops with an error.",
		Shell:  "go get go@1.27.5    # raise the module's minimum Go version\ngo env GOTOOLCHAIN  # auto: fetch a newer go command when a module needs one",
	},

	// Chapter 11: Testing
	{
		ID: "subtests", Chapter: 11, Section: "11.2", Go: "1.7", Notes: "testing",
		Title:  "Subtests: `t.Run`",
		Before: "A table-driven test looped over its cases inside one test. You couldn't run one case by name, and `t.Fatal` in one case skipped the rest.",
		Now:    "`t.Run(name, f)` runs each case as a subtest with its own name, result and `t.Fatal`. `go test -run TestFields/empty` runs one case, and subtests can call `t.Parallel`.",
		Decls:  []string{"TestFields"},
	},
	{
		ID: "synctest", Chapter: 11, Section: "11.2", Go: "1.25", Notes: "library",
		Title:  "Testing time and concurrency: `testing/synctest`",
		Before: "A test of code with timeouts waited for real time to pass, or the code had to accept a fake clock.",
		Now:    "`synctest.Test` runs a function in a bubble with a fake clock. When every goroutine in the bubble is blocked, the clock jumps to the next timer, so a one-hour timeout fires at once. `synctest.Wait` waits for the bubble to settle, and Go 1.27 adds `synctest.Sleep`.",
		Decls:  []string{"TestTimeoutInstantly"},
	},
	{
		ID: "fuzzing", Chapter: 11, Section: "11.2.1", Go: "1.18", Notes: "fuzzing",
		Title:  "Fuzzing",
		Before: "Randomized testing meant writing your own input generator, plus a way to check each result.",
		Now:    "A `Fuzz` function gives seed inputs and a property to check. `go test -fuzz` generates new inputs, guided by code coverage, and saves any that fail under `testdata/fuzz`, where plain `go test` runs them from then on, along with the seeds.",
		Decls:  []string{"FuzzCut"},
		Shell:  "go test -fuzz=FuzzCut -fuzztime=30s",
	},
	{
		ID: "test-helpers", Chapter: 11, Section: "11.2.2", Go: "1.14", Notes: "minor_library_changes",
		Title:  "Test helpers that clean up after themselves",
		Before: "A test that changed shared state, such as a package variable, an environment variable or the working directory, saved the old value and restored it with `defer`, and removed its own temporary files.",
		Now:    "`t.Cleanup` (Go 1.14) registers code to run after the test. `t.TempDir` (1.15), `t.Setenv` (1.17) and `t.Chdir` (1.24) undo themselves when the test ends, and `t.Context` (1.24) is canceled just before the cleanups run.",
		Decls:  []string{"TestHelpers"},
	},
	{
		ID: "b-loop", Chapter: 11, Section: "11.4", Go: "1.24", Notes: "library",
		Title:  "Benchmarks: `for b.Loop()`",
		Before: "A benchmark ran its body `b.N` times. The framework called the function several times, so setup ran each time, and the compiler could optimize away a call whose result went unused.",
		Now:    "`for b.Loop() { ... }` runs the function once per `-count`, so setup runs once, and keeps arguments and results alive so the work can't be optimized away.",
		Decls:  []string{"BenchmarkFields"},
		Shell:  "go test -bench=Fields",
	},

	// Chapter 12: Reflection
	{
		ID: "reflect-iterators", Chapter: 12, Section: "12.2", Go: "1.26", Notes: "minor_library_changes",
		Title:  "`reflect.TypeFor` and field iterators",
		Before: "Getting a type's `reflect.Type` needed a value of it, or `reflect.TypeOf((*T)(nil)).Elem()`. Walking a struct's fields was a loop up to `NumField()`.",
		Now:    "`reflect.TypeFor[T]()` (Go 1.22) returns the type directly, and `Type.Fields` (Go 1.26) returns an iterator over the fields. `Type.Methods`, `Value.Fields` and `Value.Methods` work the same way.",
		Decls:  []string{"Example_reflectFields"},
	},

	// Chapter 13: Low-Level Programming
	{
		ID: "unsafe-add", Chapter: 13, Section: "13.2", Go: "1.17", Notes: "language",
		Title:  "`unsafe.Add`, `unsafe.String` and friends",
		Before: "Pointer arithmetic meant converting to `uintptr` and back within one expression. Viewing bytes as a string without a copy took tricks with `reflect.StringHeader`.",
		Now:    "`unsafe.Add(p, off)` offsets a pointer, and `unsafe.Slice` makes a slice from a pointer and a length. Go 1.20 added `unsafe.String`, `unsafe.StringData` and `unsafe.SliceData`. The rules for safe use are unchanged.",
		Decls:  []string{"Example_unsafeAdd"},
	},
}
