package web

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/opendroid/the-gpl/drills"
	"github.com/opendroid/the-gpl/modern"
)

// GitHub URL prefixes for a file and a directory on master.
const (
	repoBlob = "https://github.com/opendroid/the-gpl/blob/master/"
	repoTree = "https://github.com/opendroid/the-gpl/tree/master/"
)

// chapterPage is what a chapter page adds to the book chapter: a summary and
// the repo's programs for it. The changes since the book come from modern, the
// drills from drills and the tutor questions from chapterPrompts.
type chapterPage struct {
	Number   int
	Summary  string    // our own words; may mark code with backquotes
	KeyIdeas []KeyIdea // 5 to 7 of the chapter's main points, in book order
	Programs []ChapterProgram
}

// KeyIdea is one of a chapter's main points, in our own words: never the
// book's text, and never its section titles. It names the book section it
// comes from and can link to a drill and a /modern change on the same page
// that cover the same point.
type KeyIdea struct {
	Section string // book section, such as "8.4.1"
	Text    string // one to three sentences; may mark code with backquotes
	Drill   string // ID of one of the chapter's drills, or ""
	Change  string // ID of one of the chapter's /modern changes, or ""
}

// ChapterProgram is one program in the repo, as a chapter page lists it.
type ChapterProgram struct {
	Name      string   // a few words
	What      string   // one or two sentences; may mark code with backquotes
	Source    string   // file or directory in the repo, such as "chapter5/crawl.go"
	Exercises []string // the book exercises it solves, such as "5.13"
	Commands  []string // shell commands that run it; each was checked by running it
	Demo      string   // path of a page on this site that shows it running, such as "/lis"
}

// chapterPages lists the chapters that have a page, in book order. Every
// chapter in bookChapters has one, so no /chapters card leaves the site. Text
// is our own; never the book's.
var chapterPages = []chapterPage{
	{
		Number:  1,
		Summary: "Chapter 1 is a quick tour of Go: command-line arguments, counting duplicate lines with a map, drawing an animated GIF, fetching URLs one after another and then all at once with goroutines and channels, and a small web server. Later chapters cover each topic properly. Since the book, a counting loop can range over an integer, the random-number generator seeds itself and has a `math/rand/v2` package, and the helpers in `io/ioutil` moved to `io` and `os`.",
		KeyIdeas: []KeyIdea{
			{Section: "1.1", Text: "A Go program is a `main` package with a `main` function. `go run` compiles and runs it in one step, and `gofmt` settles the layout, so Go code everywhere looks the same."},
			{Section: "1.2", Text: "`os.Args` holds the command line, the program's name first. `for` is Go's only loop statement, and since Go 1.22 it can count with `range n`. Joining strings with `+=` copies the result each time; `strings.Join` builds it once.", Drill: "range-int", Change: "range-int"},
			{Section: "1.3", Text: "A map counts things in a few lines: `counts[line]++` works on a missing key, because looking up a missing key gives the zero value. A loop over a map visits keys in no fixed order, and the order changes from run to run on purpose.", Drill: "map-missing-key"},
			{Section: "1.4", Text: "Packages such as `image/gif` do most of the work: the Lissajous program draws frames into paletted images and encodes them. Its random numbers needed a seed in the book's day; since Go 1.20 the generator seeds itself.", Change: "rand"},
			{Section: "1.5", Text: "`http.Get` fetches a URL; its response body is an `io.Reader` that the caller must close. `io.Copy` streams from any reader to any writer, and the helpers once in `io/ioutil` now live in `io` and `os`.", Drill: "read-twice", Change: "ioutil"},
			{Section: "1.6", Text: "Starting one goroutine per URL and collecting the results over a channel makes the total time about that of the slowest fetch, rather than the sum of them all."},
			{Section: "1.7", Text: "A web server is a handler function registered with `http.HandleFunc`, plus a call to `http.ListenAndServe`. The server handles requests concurrently, so shared state such as a counter needs a mutex.", Drill: "mux-patterns"},
		},
		Programs: []ChapterProgram{
			{
				Name:      "Find duplicate lines",
				What:      "Counts lines with a map, reading files or standard input, and prints each line that occurs more than once with its count. Given files, it also names the files each line is in. A map's order changes from run to run, so it sorts the output: the most frequent first.",
				Source:    "chapter1/dup",
				Exercises: []string{"1.4"},
				Commands: []string{
					"printf 'go\\nrust\\ngo\\n' | the-gpl dup",
					"printf 'go\\nrust\\n' > dup1.txt; printf 'go\\nzig\\nzig\\n' > dup2.txt",
					"the-gpl dup dup1.txt dup2.txt",
				},
			},
			{
				Name:      "Lissajous GIF",
				What:      "Draws an animated GIF of Lissajous figures, cycling through an eight-colour palette. Flags set the number of cycles and frames, the image size and the file name. The site's own Lissajous demo serves the same animation over HTTP.",
				Source:    "chapter1/lissajous",
				Exercises: []string{"1.6"},
				Commands: []string{
					"the-gpl lissajous --cycles=3 --file=lis.gif",
				},
				Demo: "/lis",
			},
			{
				Name:   "Fetch URLs at once",
				What:   "Starts one goroutine per URL and prints how long each took and how many bytes it returned, in the order they finish. With `--body` it prints the pages instead.",
				Source: "chapter1/channels",
				Commands: []string{
					"the-gpl fetch --site=https://the-gpl.com/ --site=https://the-gpl.com/modern",
				},
			},
			{
				Name:   "Dialogflow bot",
				What:   "Talks to a Dialogflow agent, from a scripted conversation or typed at the command line. It needs a Google Cloud project and credentials.",
				Source: "chapter1/bot",
			},
			{
				Name:   "Live captions",
				What:   "Reads audio from a local RTP stream, sends it to Google's Speech-to-Text and prints the words as they are recognised. It needs Google Cloud credentials.",
				Source: "chapter1/livecaption",
			},
		},
	},
	{
		Number:  2,
		Summary: "Chapter 2 covers how a Go program is put together: names and declarations, variables and pointers, assignment, type declarations, packages and their initialization, and scope. Its examples are a temperature-conversion package and a bit counter that fills a lookup table when its package starts. Since the book, `new` can take a value as well as a type, a type alias gives an existing type a second name, and `math/bits` counts bits for you.",
		KeyIdeas: []KeyIdea{
			{Section: "2.1", Text: "A name that starts with an upper-case letter is exported, so other packages can use it; lower case keeps it inside the package. Short names suit things with a small scope."},
			{Section: "2.3", Text: "Every variable starts as its type's zero value: 0, `\"\"`, `false` or `nil`. Go has no uninitialized variables, so a type's zero value should be useful where it can be.", Drill: "zero-values"},
			{Section: "2.3.3", Text: "`new(T)` returns a pointer to a new zero `T`; it is only a convenience, as `&T{}` or a local variable does the same. Since Go 1.26 `new` also takes a value, as in `new(42)`.", Drill: "new-expr", Change: "new-expr"},
			{Section: "2.3.4", Text: "A local variable can outlive its function, for example when its address is returned; the compiler then puts it on the heap. Where a variable lives is the compiler's choice, and it never affects whether the program is correct.", Drill: "pointer-to-local"},
			{Section: "2.5", Text: "A type declaration such as `type Celsius float64` makes a new type with the same representation. Mixing `Celsius` and `Fahrenheit` needs a conversion, which catches unit mistakes. A type alias (Go 1.9) instead gives an existing type a second name.", Drill: "named-type-conversion", Change: "type-alias"},
			{Section: "2.6.2", Text: "Package-level variables are initialized in dependency order, then each `init` function runs, all before `main`. `init` runs in every program that imports the package, so keep it cheap: fill a table, such as one for counting bits, but don't read files.", Drill: "init-order", Change: "math-bits"},
			{Section: "2.7", Text: "Scope is lexical, and an inner block can declare a name that hides an outer one. A common bug is `x, err := f()` inside an `if` or a loop, which declares new variables instead of assigning to the outer ones.", Drill: "loop-err-shadow"},
		},
		Programs: []ChapterProgram{
			{
				Name:      "Temperature conversion",
				What:      "`Celsius`, `Fahrenheit` and `Kelvin` are separate types over `float64`, with methods that convert between them and `String` methods that print the unit. The command prints each of `--c`, `--f` and `--k` in all three units; a flag you leave out counts as 0.",
				Source:    "chapter2/tempConv",
				Exercises: []string{"2.1"},
				Commands: []string{
					"the-gpl temp --c=100",
					"the-gpl temp --f=-40",
				},
			},
			{
				Name:      "Counting bits",
				What:      "Counts the 1 bits in a 64-bit number three ways: one lookup per byte in a 256-entry table that `init` fills, the same lookups in a loop, and a shift through all 64 bits. Benchmarks in the test file compare them.",
				Source:    "chapter2/bitsCount",
				Exercises: []string{"2.3", "2.4"},
				Commands: []string{
					"the-gpl bits --n=255",
				},
			},
		},
	},
	{
		Number:  3,
		Summary: "Chapter 3 covers Go's basic types: integers and overflow, floating point, complex numbers, booleans, strings and UTF-8, the `strings`, `bytes`, `strconv` and `unicode` packages, and constants with `iota`. Its examples draw a 3-D surface as SVG and the Mandelbrot set as a PNG. Since the book, number literals can be written in binary, in `0o` octal and with `_` separators, shift counts may be signed, `strings.Builder` builds strings, and `strings.Cut` splits one at a separator.",
		KeyIdeas: []KeyIdea{
			{Section: "3.1", Text: "Integer arithmetic wraps on overflow without an error: an `int8` holding 127, plus 1, is -128. Since Go 1.13 number literals can be written in binary, as `0o` octal, and with `_` between digits.", Change: "number-literals", Drill: "int-wrap"},
			{Section: "3.1", Text: "Go converts between numeric types only when told to, even from `int32` to `int64`, and converting to a smaller integer type keeps the low bits. Since Go 1.13 a shift count can be a signed integer; a negative one panics.", Change: "signed-shift", Drill: "narrow-convert"},
			{Section: "3.2", Text: "Floating point follows IEEE 754: a division by zero at run time gives `+Inf`, `-Inf` or `NaN` instead of panicking, and `NaN` is not equal even to itself, so test for it with `math.IsNaN`.", Drill: "nan-keys"},
			{Section: "3.5.3", Text: "A string is an immutable sequence of bytes, usually UTF-8 text. `len` counts bytes and indexing gives a byte, while `range` steps through runes, decoding the UTF-8 as it goes.", Drill: "string-len"},
			{Section: "3.5.4", Text: "Building a string with `+=` in a loop copies it every time. A `strings.Builder` (Go 1.10) or a `bytes.Buffer` grows one buffer instead, and `strings.Cut` (Go 1.18) splits a string at a separator in one call.", Change: "strings-builder"},
			{Section: "3.6.1", Text: "`iota` numbers a list of constants, starting at 0 and rising by one each line, which makes enumerations easy to write, and powers too, such as `1 << (10 * iota)`.", Drill: "iota-skip"},
			{Section: "3.6.2", Text: "An untyped constant has more precision than any machine type and takes the type its use needs, so `math.Pi` works with any float type, and a constant too big for any type can still appear in an expression whose result fits.", Drill: "tenths"},
		},
		Programs: []ChapterProgram{
			{
				Name:      "3-D surfaces as SVG",
				What:      "Projects a function of x and y onto a grid of polygons and writes it as SVG, skipping cells where the function returns an infinity or NaN. There are four surfaces: sinc, an egg box, a valley and a square-wave grid. The site serves each one from a handler that writes the SVG.",
				Source:    "chapter3/surface.go",
				Exercises: []string{"3.1", "3.2", "3.4"},
				Demo:      "/sinc",
			},
			{
				Name:      "Mandelbrot set",
				What:      "Renders the Mandelbrot set as a PNG, either in full colour with four samples per pixel to smooth the edges, or in greyscale. Rows are computed by goroutines, with a limit on how many run at once, as Exercise 8.5 asks.",
				Source:    "chapter3/mandelbrot.go",
				Exercises: []string{"3.5", "3.6"},
				Demo:      "/mandel",
			},
			{
				Name:      "String helpers",
				What:      "`Basename` strips the directories and the extension from a path, and `Comma` puts commas into a string of digits by recursion. `CommaWithBuf` does the same in a loop with a `bytes.Buffer` and allows a leading sign. `IntsToString` also uses a `bytes.Buffer`, to format a slice of ints.",
				Source:    "chapter3/tstrings",
				Exercises: []string{"3.10"},
			},
		},
	},
	{
		Number:  4,
		Summary: "Chapter 4 covers composite types: arrays, slices and how `append` grows them, maps, structs and embedding, and encoding structs as JSON, and it ends with text and HTML templates. Its examples search GitHub's issue tracker and print the results through a template. Since the book, the `slices` and `maps` packages handle the common loops, `clear` empties a map, struct literals can set promoted fields, and JSON gained the `omitzero` option and a new `encoding/json/v2`.",
		KeyIdeas: []KeyIdea{
			{Section: "4.1", Text: "An array's length is part of its type, so `[3]int` and `[4]int` are different types, and an array is copied whenever it is assigned or passed. Go code mostly uses arrays through slices.", Drill: "array-copy"},
			{Section: "4.2", Text: "A slice is a pointer into an array, a length and a capacity. Slices of the same array share its elements, so a change through one shows through the others. The `slices` package (Go 1.21) sorts, searches and compares them.", Change: "slices", Drill: "subslice-append"},
			{Section: "4.2.1", Text: "`append` reuses the array while there is capacity and copies to a bigger one when there isn't, so always keep its result: `s = append(s, x)`. Whether the result still shares memory with the old slice depends on that capacity.", Drill: "append-alias"},
			{Section: "4.3", Text: "A map's keys must be comparable with `==`. Reading a missing key gives the zero value, and `v, ok := m[k]` tells the cases apart. Iteration order is random, so sort the keys when order matters, which `slices.Sorted(maps.Keys(m))` does in one line.", Change: "sorted-keys", Drill: "map-nil-write"},
			{Section: "4.4.2", Text: "A struct whose fields are all comparable can be compared with `==` and used as a map key, which makes it a simple composite key.", Drill: "struct-keys"},
			{Section: "4.4.3", Text: "Embedding a struct promotes its fields and methods to the outer type, so `w.X` can stand for `w.Circle.Point.X`. Since Go 1.27 a struct literal can set promoted fields directly.", Change: "promoted-keys", Drill: "embedded-fields"},
			{Section: "4.5", Text: "`encoding/json` encodes only exported fields, and field tags such as `json:\"name,omitempty\"` set their names and options. Go 1.24 added the `omitzero` option, and Go 1.27 added `encoding/json/v2`.", Change: "omitzero", Drill: "omitzero"},
		},
		Programs: []ChapterProgram{
			{
				Name:   "Slices of one array",
				What:   "The bodies of the solar system sit in one array, indexed by constants made with `iota`. `InnerPlanets`, `GasGiants` and `TNO` return slices of it, so each slice's capacity runs to the end of the array, and the test prints each one's length and capacity.",
				Source: "chapter4/slices.go",
			},
			{
				Name:   "GitHub issue search",
				What:   "`SearchGitIssues` sends search terms to GitHub's issue-search API and decodes the JSON reply into structs, with field tags that map names such as `html_url` to Go fields.",
				Source: "chapter4/searchGitIssues.go",
			},
			{
				Name:   "Issue reports",
				What:   "`SearchTextTemplate` and `SearchHTMLTemplate` format search results as a plain-text report and as an HTML table, with a `daysAgo` function added to each template.",
				Source: "chapter4/gitTemplates.go",
			},
		},
	},
	{
		Number:  5,
		Summary: "Chapter 5 is about functions: multiple results, errors returned as values, functions as values you can store and pass, closures, variadic parameters, and `defer`, `panic` and `recover`. Its examples walk an HTML tree, crawl the links of a site and order courses by their prerequisites. Since the book, errors can wrap other errors, functions can take type parameters, each loop iteration gets its own variables, and `range` can loop over a function.",
		KeyIdeas: []KeyIdea{
			{Section: "5.4", Text: "Errors are ordinary values, returned last, and callers check them before using the other results. Wrapping one with `%w` adds context and keeps the original, which `errors.Is` and `errors.As` can still find (Go 1.13).", Drill: "error-is", Change: "error-wrapping"},
			{Section: "5.5", Text: "Functions are values: they can be stored, passed and returned, but compared only with `nil`. Since Go 1.18 a function can also have type parameters, so one function serves many types.", Change: "generic-funcs"},
			{Section: "5.6", Text: "A function literal is a closure over the variables around it. Since Go 1.23 `range` can loop over a function that yields values; when the loop body breaks, `yield` returns false and the function should stop.", Drill: "range-func-break", Change: "iterators"},
			{Section: "5.6.1", Text: "A closure captures variables, not their values. Before Go 1.22 the closures made in a loop all shared one loop variable and saw its last value; now each iteration has its own.", Drill: "loop-variables", Change: "loopvar"},
			{Section: "5.7", Text: "A variadic function takes `...T` and sees its arguments as a `[]T`. Passing a slice with `s...` hands over that slice itself, not a copy, so the function can change its elements.", Drill: "variadic-shared"},
			{Section: "5.8", Text: "A deferred call runs when the function returns, however it returns, which suits closing files and unlocking. Its arguments are evaluated when the `defer` statement runs, and a deferred closure can change named results.", Drill: "defer-arguments"},
			{Section: "5.10", Text: "`recover`, called in a deferred function, stops a panic and returns its value. Use it at a boundary, such as turning a panic in one request into an error; panics are for bugs, not for errors a caller should expect.", Drill: "recover-error"},
		},
		Programs: []ChapterProgram{
			{
				Name:      "Links by recursion",
				What:      "`E51FindLinks` collects every link on a page by recursing over a node's children instead of looping over them.",
				Source:    "chapter5/ch5.go",
				Exercises: []string{"5.1"},
			},
			{
				Name:      "Page outline, text and links",
				What:      "Fetches a page and prints its element outline, its text without scripts and styles, or the links, images, scripts and style sheets it refers to.",
				Source:    "chapter5/parse.go",
				Exercises: []string{"5.3", "5.4"},
				Commands: []string{
					"the-gpl parse --type=outline --site=https://the-gpl.com/",
					"the-gpl parse --type=links --site=https://the-gpl.com/modern",
				},
			},
			{
				Name:      "HTML pretty-printer",
				What:      "`E57PrettyPrint` prints a page's HTML one tag, comment or line of text per line, indented by depth, with `<br/>` for elements that take no children. A test parses the output and prints it again to check it gives the same text.",
				Source:    "chapter5/ch5.go",
				Exercises: []string{"5.7"},
				Commands: []string{
					"the-gpl parse --type=pretty --site=https://the-gpl.com/",
				},
			},
			{
				Name:      "Variable expansion",
				What:      "`Expand` replaces each `$name` in a string with what a function you pass returns for `name`.",
				Source:    "chapter5/ch5.go",
				Exercises: []string{"5.9"},
			},
			{
				Name:      "Topological sort",
				What:      "Orders items so each comes after everything it depends on, first with sorted slices and then with maps only.",
				Source:    "chapter5/toposort.go",
				Exercises: []string{"5.10"},
			},
			{
				Name:      "Site crawler",
				What:      "Crawls a site and saves a local copy of each page in the same domain, fetching pages concurrently.",
				Source:    "chapter5/crawl.go",
				Exercises: []string{"5.13"},
			},
			{
				Name:      "Variadic max and min",
				What:      "`MaxInt` and `MinInt` take any number of arguments; `MaxIntOf` and `MinIntOf` require at least one. `MaxOf` and `MinOf` in generics.go do the same for any ordered type.",
				Source:    "chapter5/variadic.go",
				Exercises: []string{"5.15"},
			},
		},
	},
	{
		Number:  6,
		Summary: "Chapter 6 is about methods: declaring them on any named type, pointer and value receivers, embedding a struct to promote its methods, method values and expressions, and hiding fields to encapsulate a type. Its main example is a set of small integers stored as a bit vector. Since the book, types and their methods can be generic, Go 1.27 allows a method to have its own type parameters, and a set can hand out its members through an iterator.",
		KeyIdeas: []KeyIdea{
			{Section: "6.1", Text: "A method is a function with a receiver, and methods can be declared on most types defined in the same package, not only on structs. Since Go 1.18 generic types can have methods too.", Change: "generic-types", Drill: "slice-methods"},
			{Section: "6.2", Text: "A pointer receiver lets a method change its receiver and saves copying it. If any of a type's methods needs a pointer receiver, giving them all one keeps the type's method set consistent.", Drill: "receiver-copy"},
			{Section: "6.2.1", Text: "`nil` can be a valid receiver: a method called on a nil pointer still runs, and can treat nil as an empty value, as a nil slice or map is.", Drill: "nil-receiver"},
			{Section: "6.3", Text: "Embedding a type promotes its methods, so the outer type gains them. This is composition, not inheritance: a promoted method still receives the embedded value, not the outer one.", Drill: "embed-no-override"},
			{Section: "6.4", Text: "`p.Distance` without a call is a method value, bound to `p`; `Point.Distance` is a method expression, which takes the receiver as its first argument.", Drill: "method-value"},
			{Section: "6.5", Text: "A set of small non-negative integers fits in a slice of words, one bit per number, which makes union and intersection loops of `|` and `&`. Since Go 1.23 such a set can hand out its members through an iterator.", Change: "bitset-iterator", Drill: "set-copy"},
			{Section: "6.6", Text: "Go hides names at the package level: a lower-case field can't be seen outside its package. Hiding a type's fields lets it keep its invariants and change its representation without breaking its users.", Drill: "getter-leak"},
		},
		Programs: []ChapterProgram{
			{
				Name:      "IntSet",
				What:      "A set of non-negative integers kept as bits in a linked list of machine words, with no word stored for a range that holds no members. It has `Add`, `Has`, `Remove` and `Clear`, union, intersection, difference and symmetric difference, `Len`, `Copy` and a sorted `Elements` slice. The word size, 32 or 64 bits, comes from a constant expression.",
				Source:    "chapter6/intset.go",
				Exercises: []string{"6.1", "6.2", "6.3", "6.4", "6.5"},
			},
		},
	},
	{
		Number:  7,
		Summary: "Chapter 7 covers interfaces: what it means to satisfy one, `io.Writer` and its relatives, `flag.Value`, sorting with `sort.Interface`, `http.Handler`, the `error` interface, and type assertions and type switches. Since the book, interfaces also constrain type parameters, `slices.Sort` and `slices.SortFunc` sort without `sort.Interface`, `http.ServeMux` routes by method and wildcard, and `errors.AsType` checks an error's type.",
		KeyIdeas: []KeyIdea{
			{Section: "7.2", Text: "Interfaces such as `io.Writer` and `io.Reader` have one or two methods, which makes them easy to satisfy and to combine. Since Go 1.18 an interface can also list types, to constrain a type parameter.", Change: "constraints", Drill: "short-writer"},
			{Section: "7.3", Text: "A type satisfies an interface just by having its methods; it never says that it does. So an interface can be written after the types that satisfy it, even in another package.", Drill: "stringer-pointer"},
			{Section: "7.5.1", Text: "An interface value holds a type and a value, and it is nil only when both are. An interface holding a nil pointer is not nil, so a function with no error to report should return a literal `nil`, not a nil pointer.", Drill: "nil-error"},
			{Section: "7.6", Text: "`sort.Sort` sorts anything with `Len`, `Less` and `Swap`. Since Go 1.21 `slices.Sort` and `slices.SortFunc` sort a slice directly, with no type to declare.", Change: "sort-func", Drill: "sort-two-keys"},
			{Section: "7.7", Text: "`http.Handler` is one method, `ServeHTTP`, and `http.HandlerFunc` turns a plain function into one. Since Go 1.22 `http.ServeMux` patterns can name a method and wildcards, such as `GET /items/{id}`.", Change: "servemux", Drill: "error-no-return"},
			{Section: "7.10", Text: "A type assertion `x.(T)` takes the concrete value out of an interface, or checks that it also satisfies another interface. The form `v, ok := x.(T)` reports failure instead of panicking, and a type switch tests several types in turn.", Drill: "type-switch-order"},
			{Section: "7.11", Text: "To act on a kind of error, test it with `errors.Is` for a value or `errors.As` for a type: both see through wrapping, which a plain type assertion does not. Go 1.26 added `errors.AsType`, which returns the typed error directly.", Change: "errors-astype", Drill: "error-value-pointer"},
		},
		Programs: []ChapterProgram{
			{
				Name:      "Counting writers",
				What:      "`ByteCounter`, `WordCounter` and `LineCounter` are `io.Writer`s that count what is written to them. `CountingWriter` wraps another writer and reports how many bytes went through, and `BroadcastWriters` copies each write to several writers, as `io.MultiWriter` does. The command sends one text to all three counters and prints the number of bytes, words and lines. A character outside ASCII takes more than one byte.",
				Source:    "chapter7/counters.go",
				Exercises: []string{"7.1", "7.2"},
				Commands: []string{
					"the-gpl count",
					"the-gpl count --text='Hello, 世界'",
				},
			},
			{
				Name:      "Temperature flags",
				What:      "`CelsiusFlag`, `FahrenheitFlag` and `KelvinFlag` register `flag.Value` types whose `Set` method reads a number and a unit, such as `212F` or `300K`, and converts it. A value with no unit is refused. The `degrees` command registers them on a standard `flag.FlagSet` and hands that to cobra, which reads them through `pflag`.",
				Source:    "chapter7/tempConv.go",
				Exercises: []string{"7.6"},
				Commands: []string{
					"the-gpl degrees --c=212F --k=0C",
					"the-gpl degrees --f=-40C",
				},
			},
		},
	},
	{
		Number:  8,
		Summary: "Chapter 8 covers goroutines and channels: unbuffered, buffered and one-way channels, pipelines, `select`, and cancelling work by closing a channel. Its examples are small network servers (a clock, an echo server, a chat room), a concurrent web crawler and a parallel disk-usage counter. Since the book, `context` became the standard way to cancel work, `sync.WaitGroup` gained a `Go` method, unused timers no longer need stopping, and Go 1.27 can list goroutines that are blocked for good.",
		KeyIdeas: []KeyIdea{
			{Section: "8.1", Text: "`go f()` starts `f` in a new goroutine and returns at once. Goroutines are cheap, so a program can run thousands of them, and when `main` returns the program ends without waiting for the rest."},
			{Section: "8.4.1", Text: "A send on an unbuffered channel waits until another goroutine takes the value. The two goroutines meet at that moment, so the channel synchronizes them as well as passing the data."},
			{Section: "8.4.2", Text: "Closing a channel says no more values will come. Receivers still get the values already sent, then the zero value with `ok` false, and a `range` over the channel ends. Sending on a closed channel, or closing it twice, panics.", Drill: "pipeline"},
			{Section: "8.4.4", Text: "A buffered channel lets senders run ahead of receivers by up to its capacity. If nothing ever receives, a sender blocks forever and its goroutine leaks. A buffer with room for every send prevents that; a buffer that is only larger delays it.", Drill: "leaked-senders", Change: "goroutine-leaks"},
			{Section: "8.5", Text: "To run a loop's iterations in parallel and wait for all of them, count the goroutines with a `sync.WaitGroup`. Since Go 1.22 each iteration has its own loop variable, so a goroutine started in the loop can use it directly.", Drill: "waitgroup-go", Change: "waitgroup-go"},
			{Section: "8.7", Text: "`select` waits on several channel operations and runs one that is ready, picking at random when more than one is. A `default` case makes it return at once if none is ready, and a case on a nil channel never runs, which switches that case off.", Drill: "nil-channel-select"},
			{Section: "8.9", Text: "A goroutine can't be stopped from outside; it has to check whether it should stop. Closing a channel reaches every receiver at once, so it works as a broadcast. `context.Context` now carries that signal, and can add a deadline and the cause.", Drill: "close-broadcast", Change: "context"},
		},
		Programs: []ChapterProgram{
			{
				Name:   "Clock server",
				What:   "A TCP server that writes the time to each client every second, with one goroutine per connection. Start the service, then the client in a second terminal.",
				Source: "chapter8/clockService.go",
				Commands: []string{
					"the-gpl service --sp=clock:9999",
					"the-gpl client --cp=clock:9999",
				},
			},
			{
				Name:      "Echo server",
				What:      "Each line you type comes back three times, loud, normal and quiet, two seconds apart. Each echo runs in its own goroutine, so a new line can start before the last one fades. Start the service, then the client in a second terminal, and type a line. Ctrl-D ends your input: the service finishes the echoes still running before it closes, and the client prints them, then exits.",
				Source:    "chapter8/reverbService.go",
				Exercises: []string{"8.4"},
				Commands: []string{
					"the-gpl service --sp=reverb:9998",
					"the-gpl client --cp=reverb:9998",
				},
			},
			{
				Name:   "Chat room",
				What:   "One broadcaster goroutine owns the set of clients and relays every message to all of them; the others reach it only through channels. Start the service, then run the client in two or more terminals.",
				Source: "chapter8/chatService.go",
				Commands: []string{
					"the-gpl service --sp=chat:9997",
					"the-gpl client --cp=chat:9997",
				},
			},
			{
				Name:   "Disk usage",
				What:   "Walks a directory tree in parallel, with a cap on how many files are open at once, and adds up the file sizes.",
				Source: "chapter8/du.go",
				Commands: []string{
					"the-gpl du --dir=.",
				},
			},
			{
				Name:   "Search with a deadline",
				What:   "A web handler that searches Wikipedia and gives the call a deadline through `context`, derived from the request, so a client that hangs up cancels the call too. The `timeout` parameter sets the deadline: `1ms` shows it cutting a search off.",
				Source: "chapter8/search",
				Demo:   "/search",
			},
		},
	},
	{
		Number:  9,
		Summary: "Chapter 9 is about sharing memory between goroutines safely: race conditions, `sync.Mutex` and `sync.RWMutex`, memory synchronization, lazy initialization with `sync.Once`, the race detector, a concurrent cache, and how goroutines differ from operating-system threads. Since the book, `sync/atomic` gained typed values along with a revised memory model, `sync.OnceValue` returns the result of a one-time call, and `GOMAXPROCS` follows a container's CPU limit.",
		KeyIdeas: []KeyIdea{
			{Section: "9.1", Text: "A data race happens when two goroutines use the same variable at once and at least one writes. Avoid sharing, confine each variable to one goroutine, or lock; `go test -race` finds the races that a run reaches."},
			{Section: "9.2", Text: "A `sync.Mutex` lets one goroutine at a time into a critical section. Hold it across a whole check-then-act, not around each step, and unlock with `defer` so that a panic doesn't leave it locked.", Drill: "check-then-act"},
			{Section: "9.3", Text: "A `sync.RWMutex` lets many readers hold it at once, but a writer holds it alone. It pays off when most calls only read and the lock is busy; otherwise a plain `Mutex` costs less.", Drill: "rwmutex-trylock"},
			{Section: "9.4", Text: "Without synchronization, one goroutine may see another's writes late, or in a different order. Channels, locks and atomic operations put them in order, and Go 1.19 added atomic types such as `atomic.Int64`.", Drill: "atomic-counter", Change: "atomic-types"},
			{Section: "9.5", Text: "`sync.Once` runs an initialization once, however many goroutines ask, and they all see its result. Since Go 1.21 `sync.OnceValue` and `sync.OnceValues` return the value directly.", Drill: "once-values", Change: "once-value"},
			{Section: "9.7", Text: "A cache of slow calls must compute each key once even when many goroutines ask for it together: the first records that it is working, and the rest wait for its result.", Drill: "duplicate-calls"},
			{Section: "9.8", Text: "Goroutines start with small stacks that grow as needed, and at most `GOMAXPROCS` threads run Go code at once. Since Go 1.25 `GOMAXPROCS` follows a container's CPU limit.", Change: "gomaxprocs"},
		},
		Programs: []ChapterProgram{
			{
				Name:   "Bank accounts",
				What:   "`SafeBank` guards its balance with a `sync.Mutex`. `RWBank` uses a `sync.RWMutex`, so balance reads can run at the same time.",
				Source: "chapter9/bank.go",
			},
			{
				Name:   "Lazy icons",
				What:   "`Icon.Load` runs its loading function once, on first use, with `sync.Once`. Goroutines that call it at the same time wait for that one load and all get its result.",
				Source: "chapter9/once.go",
			},
			{
				Name:   "Memo cache",
				What:   "`Memo` caches the result of a slow function per key. It holds its lock while it computes, which makes it safe but lets only one call run at a time.",
				Source: "chapter9/memo.go",
			},
		},
	},
}

// chapterPagePath is the URL path of chapter n's page.
func chapterPagePath(n int) string { return "/chapters/" + strconv.Itoa(n) }

// chapterPagesData builds every chapter page once, on first request.
var chapterPagesData = sync.OnceValues(func() (map[int]*ChapterPageData, error) {
	changes, err := modern.Changes()
	if err != nil {
		return nil, fmt.Errorf("modern changes: %w", err)
	}
	ds, err := drills.Load()
	if err != nil {
		return nil, fmt.Errorf("drills: %w", err)
	}
	return buildChapterPages(chapterPages, changes, ds), nil
})

// chapterHandler renders chapter n's page.
func chapterHandler(n int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("chapterHandler", "chapter", n)
		pages, err := chapterPagesData()
		if err != nil {
			slog.Error("chapterHandler", "chapter", n, "err", err)
			http.Error(w, "This page is unavailable.", http.StatusInternalServerError)
			return
		}
		if err := templates.ExecuteTemplate(w, ChapterPage, pages[n]); err != nil {
			slog.Error("chapterHandler", "chapter", n, "err", err)
		}
	}
}

// buildChapterPages joins each page's own content with the chapter's changes
// since the book, its drills and its tutor questions.
func buildChapterPages(pages []chapterPage, changes []modern.Change, ds []drills.Drill) map[int]*ChapterPageData {
	var others []ChapterLink
	for _, p := range pages {
		others = append(others, ChapterLink{Number: p.Number, Title: modern.ChapterTitles[p.Number], Path: chapterPagePath(p.Number)})
	}
	out := make(map[int]*ChapterPageData, len(pages))
	for _, p := range pages {
		data := &ChapterPageData{
			Active:      Chapters.String(),
			Number:      p.Number,
			Title:       modern.ChapterTitles[p.Number],
			SummaryHTML: inlineCode(p.Summary),
			Toolchain:   runtime.Version(),
			Pages:       others,
			SourceURL:   chapterURL(p.Number),
		}
		for _, c := range changes {
			if c.Chapter == p.Number {
				data.Changes = append(data.Changes, ModernChange{
					Change:     c,
					TitleHTML:  inlineCode(c.Title),
					BeforeHTML: inlineCode(c.Before),
					NowHTML:    inlineCode(c.Now),
				})
			}
		}
		for _, d := range ds {
			if d.Chapter == p.Number {
				data.Drills = append(data.Drills, ChapterDrill{
					Drill:        d,
					QuestionHTML: inlineCode(d.Question),
					AnswerHTML:   inlineCode(d.Answer),
					Box:          newCodeBox(d.Code),
				})
			}
		}
		for _, k := range p.KeyIdeas {
			v := KeyIdeaView{Section: k.Section, TextHTML: inlineCode(k.Text)}
			for i := range data.Drills {
				if data.Drills[i].ID == k.Drill {
					v.Drill = &data.Drills[i]
				}
			}
			for i := range data.Changes {
				if data.Changes[i].ID == k.Change {
					v.Change = &data.Changes[i]
				}
			}
			data.KeyIdeas = append(data.KeyIdeas, v)
		}
		for _, prog := range p.Programs {
			data.HasCommands = data.HasCommands || len(prog.Commands) > 0
			v := ChapterProgramView{
				ChapterProgram: prog,
				WhatHTML:       inlineCode(prog.What),
				SourceURL:      sourceURL(prog.Source),
			}
			if len(prog.Commands) > 0 {
				v.Shell = newShellBox(strings.Join(prog.Commands, "\n"))
			}
			data.Programs = append(data.Programs, v)
		}
		ch := strconv.Itoa(p.Number)
		for _, q := range chapterPrompts[ch] {
			data.Prompts = append(data.Prompts, ChapterPrompt{Label: q.Label, Href: tutorLink(ch, q.Q)})
		}
		data.AskHref = tutorLink(ch, "")
		out[p.Number] = data
	}
	return out
}

// sourceURL is the GitHub URL of a file, or of a directory if p has no extension.
func sourceURL(p string) string {
	if path.Ext(p) == "" {
		return repoTree + p
	}
	return repoBlob + p
}

// tutorLink is the tutor page with chapter selected and, if q is not empty,
// q filled in. The page never sends the question by itself, so following the
// link makes no model call.
func tutorLink(chapter, q string) string {
	v := url.Values{"chapter": {chapter}}
	if q != "" {
		v.Set("q", q)
	}
	// Encode spaces as %20, not +: html/template writes + in an href as &#43;.
	// QueryEscape already turns a literal + into %2B, so every + here is a space.
	return "/ask-page?" + strings.ReplaceAll(v.Encode(), "+", "%20")
}

// chapterCards returns the /chapters cards, linking each chapter with a page to it.
func chapterCards() []ChapterCard {
	pages := map[int]bool{}
	for _, p := range chapterPages {
		pages[p.Number] = true
	}
	cards := make([]ChapterCard, len(bookChapters))
	for i, c := range bookChapters {
		cards[i] = ChapterCard{ChapterEntry: c}
		if pages[c.Number] {
			cards[i].Page = chapterPagePath(c.Number)
		}
	}
	return cards
}
