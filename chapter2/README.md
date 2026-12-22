# Chapter 2 — Program Structure

Examples from Chapter 2 of *The Go Programming Language*, covering declarations,
types, scope, constants, and package organisation.
The chapter's page on the site, [the-gpl.com/chapters/2](https://the-gpl.com/chapters/2),
has a summary, key ideas and what changed in Go since the book.

## Sub-packages

| Package | CLI command | What it covers |
|---|---|---|
| `bitsCount/` | `the-gpl bits` | Bit-counting algorithms (popcount) |
| `tempConv/` | `the-gpl temp` | Temperature unit types and conversion methods |

## Bit Counting (`bitsCount/`)

Implements three ways to count the 1 bits (popcount) in a `uint64`. Two of them share a
256-entry table, built once by `init()`, that holds the bit count of every byte value.

```go
n := uint64(0xBAD0FACE)
fmt.Println(bitsCount.BitCount(n))              // 19
fmt.Println(bitsCount.BitCountByTableLookup(n)) // 19
fmt.Println(bitsCount.BitCountEachOne(n))       // 19
```

| Function | Strategy | Speed |
|---|---|---|
| `BitCount(x uint64) int` | Table lookup for each of the 8 bytes, written out as one expression | Fastest |
| `BitCountByTableLookup(x uint64) int` | The same table lookups, in a loop | Slower |
| `BitCountEachOne(x uint64) int` | Test and shift one bit at a time | Slowest |

The order comes from the benchmarks below; the ratios depend on the machine, so run them to compare.

```bash
the-gpl bits --n=0xBAD0FACE
the-gpl bits --n=255          # all 8 lower bits set → 8
```

## Temperature Conversion (`tempConv/`)

Defines named numeric types `Celsius`, `Fahrenheit`, and `Kelvin` with conversion
methods on each — a classic example of Go's type system preventing silent unit errors.

```go
c := tempConv.Celsius(100)
fmt.Println(c.ToF())  // 212.00°F
fmt.Println(c.ToK())  // 373.15K
fmt.Println(c)        // 100.00°C  (the String method)

f := tempConv.Fahrenheit(32)
fmt.Println(f.ToC())  // 0.00°C
```

### Types

| Type | Underlying | Methods |
|---|---|---|
| `Celsius` | `float64` | `ToF()`, `ToK()`, `String()` |
| `Fahrenheit` | `float64` | `ToC()`, `ToK()`, `String()` |
| `Kelvin` | `float64` | `ToF()`, `ToC()`, `String()` |

```bash
the-gpl temp --c=100         # convert 100 °C
the-gpl temp --f=212         # convert 212 °F
the-gpl temp --k=373.15      # convert 373.15 K
```

`temp` prints a line for each of the three flags. A flag you don't set is 0, and is converted too.

Also exposed via `chapter7` as a `flag.Value` interface (`CelsiusFlag`, `FahrenheitFlag`, `KelvinFlag`).

## Running Tests

```bash
go test ./chapter2/...
go test -v -bench=. ./chapter2/bitsCount/...   # benchmark the three strategies
```

## Go Features Demonstrated

- Named type declarations (`type Celsius float64`)
- Methods on non-struct types
- `String() string` method satisfying `fmt.Stringer`
- Package-level `init()` for lookup-table precomputation
- Typed constants (`BoilingPointC`, `AbsoluteZeroK`)
- Benchmark tests (`testing.B`)
