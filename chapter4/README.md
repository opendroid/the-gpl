# Chapter 4: Composite Types

Examples from Chapter 4 of *The Go Programming Language*: arrays, slices, maps, structs, JSON
and templates. The chapter's page on the site, [the-gpl.com/chapters/4](https://the-gpl.com/chapters/4),
has a summary, key ideas and what changed in Go since the book.

## What's here

| File | What it does |
|---|---|
| `slices.go` | The bodies of the solar system sit in one array, indexed by constants made with `iota`. `InnerPlanets`, `GasGiants` and `TNO` return slices of it, so each slice's capacity runs to the end of the array, and `PrintLenAndCaOfAllBodies` prints each one's length and capacity. |
| `searchGitIssues.go` | `SearchGitIssues` sends search terms to GitHub's issue-search API and decodes the JSON reply into structs, with field tags that map names such as `html_url` to Go fields. |
| `gitTemplates.go` | `SearchTextTemplate` and `SearchHTMLTemplate` format search results as a plain-text report and as an HTML table, with a `daysAgo` function added to each template. |

There is no CLI command for this chapter. Run the examples through the tests:

```bash
go test -v ./chapter4/...
```

The rest of this page is notes on the chapter's types.

## Arrays
Arrays are fixed length sequences of one or more elements of a particular type (homogeneous elements).
If the element type is comparable, then the array type is comparable. Arrays are passed to functions
by copy, which may be inefficient, and a function's changes to the array are made only to its copy.

By default, array elements are initialized to zero, eg
```
  // Initialize few elements of an array
  var _ = [8]string{"Mercury", "Venus", 4: "Jupiter"} // Unspecified take "" values
```

## Slices
Lightweight data structure `(pointer, length, capacity)` that gives access to underlying array.
Multiple slices can share the same underlying array. **Slices are not comparable**. 
To look for empty slice perform `len(s) == 0` not `s == nil`.
```
  var s []int // len(s) == 0, s == nil
  s = nil     // len(s) == 0, s == nil
  s = []int{} // len(s) == 0, s != nil
```
Go function should treat `len(s) == 0` and `s == nil` slices same way.

To make slice use `make([]T, len, cap)` built-in function. To append to a slice use pattern:
```
  slice = append(slice, "Whatever") // append may move the elements to a new array, so assign the result back
```


## Maps
In `Go` a __map__ is a reference to **Hash Table**, written as __map[k]V__. It is collection of
unordered key, value pairs. Features of map are:

- Make a map before you write to it: writing to a `nil` map panics.
- The key type **K** must be comparable  (eg: **not `slice` or `map`**) using `==`. Avoid floating-point numbers as keys.
- The value **V** can be any composite type including a `map`.
- Cannot take address of a map elements eg `_ = &ages["golang"] // compile error`.
- Order of map iteration is not specified: `for k, v := range m { ... }` can visit keys in a different order each time.
  To visit them in order, range over `slices.Sorted(maps.Keys(m))` (Go 1.23, see [/modern](https://the-gpl.com/modern#sorted-keys)).
- `nil` map reference behaves as `empty` maps for operations **delete, len** and **range**.
- Accessing a map by subscripting always returns a value, even if key is not there.
- Return value for a non-existent key always returns zero value for its type.
- `map` is not comparable, except to `nil`. To compare two maps, use `maps.Equal(a, b)` (Go 1.21) when the values are comparable, or `reflect.DeepEqual(a, b)`. [Playground example](https://play.golang.org/p/JbD9fVsS4jS)

### Special note
Go does not provide a `set` composite type as maps key can serve this purpose. See example below [Structs and map](#structs-and-map). 

## Structs
A `struct` groups together zero or more named values of arbitrary type as a single entity. Each value is called a
`field`. 

- The `Field order` is significant in struct definitions. [Padding is hard](https://dave.cheney.net/2015/10/09/padding-is-hard) by [Dave Cheney](https://dave.cheney.net/).
- Changing field order will define different struct type.
- Fields can be exported or un-exported. A field starting with a capital letter is exported.
- A named struct cannot contain a field with same type as struct, instead use a pointer to it.
- Zero value of struct is composed of zero value of each of fields. 
- Zero value should be meaningful. eg: `bytes.Buffer` or `sync.Mutex` zero-values are ready-to-use.
- If all fields of struct are comparable, then structs are comparable. Those can be used as map keys.
- `struct embedding` lets a named struct be an anonymous field. It is syntactic sugar on dot notation, e.g.

```
type Point struct {X, Y int}
type Circle struct { Point; Radius int} // anonymous center
type Wheel struct { Circle; Spokes int}  
var w Wheel = Wheel{Circle{Point{8, 10}, 5}, 10} // Wheel with Circle at (8, 10) of radius = 5 with 10 spokes
```   
Check on [playground](https://play.golang.org/p/w99AaWcePFA). Here `w.X` reads `w.Circle.Point.X`.
Since Go 1.27, a struct literal can name promoted fields directly too (see [/modern](https://the-gpl.com/modern#promoted-keys)).

### Structs and map
A struct with no fields is called `empty struct`. Some go programmers use it as a value of map that represents a set.

```
seen := make(map[string]struct{}) // set of strings
seen["go"] = struct{}{}
if _, ok := seen["go"]; ok {
	fmt.Println("go is in the set")
}
```

## Javascript Object Notation (JSON)
JSON is useful notation to send and receive structured information. Go's standard library [encoding/json](https://pkg.go.dev/encoding/json) provides 
support to parse and marshal JSON to Go `struct`s. See [playground JSON example](https://play.golang.org/p/Cp3Uo7qS4O9)
The library uses `field tags`, a metadata string associated with field at compile time. The field tags are `space` separated
 `key:value` pairs. In example below `json` key controls behavior of `encoding/json` and `xml` of `encoding/xml`.

```
	type State struct {
		Name         string  `xml:"name,omitempty" json:"name,omitempty"`
		Capital      string  `xml:"capital,omitempty" json:"capital,omitempty"`
		PopulationMM float64 `xml:"population_millions,omitempty" json:"population_millions,omitempty"`
		GDPBillions  int16   `xml:"gdp_billions,omitempty" json:"gdp_billions,omitempty"`
	}
```
Note that names of struct fields that json encoder should manipulate should be exported i.e. capitalized. 
This metadata will provide hints to library to use a JSON as:
```json
{
	"name": "California",
	"capital": "Sacramento",
	"population_millions": 39.4,
	"gdp_billions": 4000
}
```
An example of XML data for this struct is:
```xml
<State>
	<name>California</name>
	<capital>Sacramento</capital>
	<population_millions>39.4</population_millions>
	<gdp_billions>4000</gdp_billions>
</State>
```

Both outputs above come from `json.MarshalIndent` and `xml.MarshalIndent` on
`State{"California", "Sacramento", 39.4, 4000}`.

Since Go 1.24, the `omitzero` tag option leaves out zero values that `omitempty` can't, such as a
zero `time.Time` (see [/modern](https://the-gpl.com/modern#omitzero)).

### Marshal
`json.Marshal` converts a Go value to JSON, as a `[]byte` with no extra white space.
`json.MarshalIndent` indents it.

### Unmarshal
`json.Unmarshal` parses JSON from a `[]byte` into the Go value you pass it a pointer to.

**Note:** Similar utilities are provided to parse XML as well. See [playground XML example](https://play.golang.org/p/TIBzdIyyNTm).
