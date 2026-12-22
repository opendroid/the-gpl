# Chapter 6 — Methods

Examples from Chapter 6 of *The Go Programming Language*, covering method declarations,
pointer vs value receivers, and method sets — illustrated through a full `IntSet` implementation.
The chapter's page on the site, [the-gpl.com/chapters/6](https://the-gpl.com/chapters/6),
has a summary, key ideas and what changed in Go since the book.

## `IntSet` — Bit-Vector Set

`IntSet` is a set of non-negative integers kept as bits in machine words. The book keeps the
words in a slice; this version keeps them in a `container/list`, sorted, and stores no word for
a range that holds no members. It shows how a data structure can be built from methods on a
struct type, with its representation hidden behind them.

```go
s := chapter6.New()
s.Add(1)
s.Add(64)
s.Add(128)
fmt.Println(s)     // "{1 64 128}"
fmt.Println(s.Has(64))  // true
fmt.Println(s.Len())    // 3

s2 := chapter6.NewWithInts(64, 128, 256)
s.UnionWith(s2)
fmt.Println(s)     // "{1 64 128 256}"
fmt.Println(s.Elements()) // [1 64 128 256]
```

## API Reference

### Constructors

| Function | Description |
|---|---|
| `New() *IntSet` | Empty set |
| `NewWithInts(x ...uint) *IntSet` | Pre-populated set |

### Methods on `*IntSet`

| Method | Description |
|---|---|
| `Has(x uint) bool` | Reports whether x is in the set |
| `Add(x uint)` | Adds x to the set |
| `AddInts(x ...uint)` | Adds multiple values |
| `Remove(x uint)` | Removes x from the set |
| `RemoveInts(x ...uint)` | Removes multiple values |
| `Clear()` | Empties the set |
| `Len() int` | Number of elements (Exercise 6.1) |
| `Copy() *IntSet` | Returns a copy that shares nothing with the original (Exercise 6.1) |
| `Elements() []uint` | Sorted slice of all elements (Exercise 6.4) |
| `String() string` | `"{1 2 3}"` representation |
| `UnionWith(t *IntSet)` | Adds t's elements to this set, in place |
| `IntersectWith(t *IntSet) *IntSet` | Returns a new set: s ∩ t (Exercise 6.3) |
| `DifferenceWith(t *IntSet) *IntSet` | Returns a new set: t − s, the elements of t not in s (Exercise 6.3) |
| `SymmetricDifference(t *IntSet) *IntSet` | Returns a new set: (s ∪ t) − (s ∩ t), the elements in exactly one of them (Exercise 6.3) |

`UnionWith` changes the set it's called on. The other three leave both sets as they are.

## How the Bit-Vector Works

A word is a `uint`, so it holds 64 bits on a 64-bit machine and 32 on a 32-bit one; the
constant `bitsPerWord` works out which (Exercise 6.5). Below, a word is 64 bits.

Each list item holds a `base` and a `word`. Bit `j` of the item with base `i` is set when
integer `64*i + j` is in the set:

```
base 0: integers 0–63
base 1: integers 64–127
...
```

The items are kept in order of `base`, and an item exists only while its word has a bit set,
so the set {1, 1000000} needs two words, not 15,626.

`Add(x)` finds the item with base `x/64` and sets bit `x%64`, inserting a new item in order if
there is none. `Has(x)` checks that bit. `Remove(x)` clears it, and drops the item when its
word becomes 0. `Elements()` and `String()` walk the list in order.

## Running Tests

```bash
go test ./chapter6/...
go test -v ./chapter6/...   # see each operation tested
```

`TestIntSet_setOperations` checks every set operation against a plain `map[uint]bool` model of
the same sets, including empty, disjoint and identical ones.

## Go Features Demonstrated

- Methods on struct types with pointer receivers (`*IntSet`)
- Bit manipulation: `<<`, `|=`, `&`, and `&^=` to clear a bit
- A word size worked out by a constant expression: `32 << (^uint(0) >> 63)`
- `container/list` as a sorted, sparse store
- `fmt.Stringer` interface via `String() string`
- Variadic methods (`AddInts(x ...uint)`, Exercise 6.2)
- Encapsulation: the list and its items are unexported, so callers can only use the methods
