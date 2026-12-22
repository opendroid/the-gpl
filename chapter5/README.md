# Chapter 5 — Functions

Examples from Chapter 5 of *The Go Programming Language*, covering first-class functions,
recursion, multiple return values, variadic functions, closures, and error handling.
The chapter's page on the site, [the-gpl.com/chapters/5](https://the-gpl.com/chapters/5),
has a summary, key ideas, drills and what changed in Go since the book.

## CLI

```bash
the-gpl parse --type=<type> --site=<url>
```

| `--type` value | Function called | What it does |
|---|---|---|
| `outline` | `ParseOutline` | Prints an outline of HTML tag structure |
| `links` | `ParseLinks` | Lists all unique `href` links |
| `images` | `ParseImages` | Lists all unique `<img src>` URLs |
| `css` | `ParseCss` | Lists all unique CSS `<link>` URLs |
| `scripts` | `ParseScripts` | Lists all unique `<script src>` URLs |
| `pretty` | `PrettyHTML` | Pretty-prints indented HTML (Exercise 5.7) |
| `crawl` | `Crawl` | Saves the pages that `--site` links to, under `--dir` |

`--type` defaults to `outline`. Any other value is an error that lists these seven.
`ParseText` (text nodes, without script and style) and `ParseOutlineCount` (how many of each
element) have no `--type`; their tests run them.

## Key Functions

### HTML Traversal (Exercise 5.1)

```go
// E51FindLinks recursively collects href values from an HTML parse tree.
doc, _ := html.Parse(strings.NewReader(`<p><a href="/a">a</a><a href="/b">b</a></p>`))
links := chapter5.E51FindLinks(nil, doc) // [/a /b]
```

Uses `golang.org/x/net/html` for parsing. It visits siblings by calling itself, where the
book's version uses a loop.

### Web Crawler (Exercise 5.13)

```go
count, err := chapter5.Crawl("https://example.com", "/tmp/crawl")
```

Fetches the page, keeps the links on it whose URL starts with the site's URL, and downloads
those pages, four at a time. It doesn't follow links any deeper. Each page is saved under
`<dir>/<host>/`, with the path flattened: `/docs/b.html` becomes `docs.b.html`. It returns how
many pages it saved.

```bash
the-gpl parse --type=crawl --site=https://example.com --dir="$HOME/Downloads"
```

### String Expansion (Exercise 5.9)

```go
// Expand replaces each word that starts with $ by f(the word without the $).
result := chapter5.Expand("Hello, $name", func(v string) string {
    return map[string]string{"name": "Go"}[v]
})
// result == "Hello, Go"
```

A word runs to the next space, so in `"$name!"` the name looked up is `name!`.

### Topological Sort

```go
order := chapter5.TopologicalSort(map[string][]string{
    "algebra":  {"arithmetic"},
    "calculus": {"algebra"},
})
// [arithmetic algebra calculus]
```

A depth-first sort, written with a recursive closure that shares the `seen` map.
`TopologicalSortMap` does the same for a `map[string]map[string]bool` (Exercise 5.10).

### Variadic Min/Max

```go
chapter5.MaxInt(3, 1, 4, 1, 5, 9)        // 9
chapter5.MaxIntOf(3, 1, 4, 1, 5, 9)      // 9  (requires at least one arg)
chapter5.MinInt(3, 1, 4, 1, 5, 9)        // 1
chapter5.Join(", ", "a", "b", "c")       // "a, b, c"
chapter5.MaxOf(2.5, 7.1, 3.0)            // 7.1
chapter5.MinOf("pear", "apple", "fig")   // "apple"
```

With no arguments, `MaxInt` returns `math.MaxInt64` and `MinInt` returns `math.MinInt64`. `MaxIntOf` and
`MinIntOf` need at least one, so the compiler catches an empty call. All four are Exercise 5.15.
`MaxOf` and `MinOf` are the same idea written with generics: they take any `cmp.Ordered` type.

### Hyperlinks Sort Interface

```go
type Hyperlinks []string  // implements sort.Interface, ignores http/https scheme
```

## Running Tests

```bash
go test ./chapter5/...
go test -v -run TestCrawl_savesPages ./chapter5/...   # crawls a local test server
```

## Go Features Demonstrated

- Recursive functions on tree-structured data (`html.Node`)
- First-class functions passed as arguments (`func(string) string` in `Expand`)
- Closures capturing variables from enclosing scope
- Multiple return values (`(int, error)`)
- Variadic functions (`...int`), and generic ones (`MaxOf[T cmp.Ordered]`)
- `defer` to release a semaphore slot and mark a goroutine done in `Crawl`
- Error values, and wrapping with `%w` in the CLI
- `golang.org/x/net/html` — HTML tokeniser and parse tree
- `sort.Interface` implementation on a named slice type
