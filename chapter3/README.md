# Chapter 3 — Basic Data Types

Examples from Chapter 3 of *The Go Programming Language*, covering integers, floats,
complex numbers, strings, and constants — made visual through fractal and surface renderers.
The chapter's page on the site, [the-gpl.com/chapters/3](https://the-gpl.com/chapters/3),
has a summary, key ideas and what changed in Go since the book.

## What's Here

| File / Package | Web route | What it does |
|---|---|---|
| `mandelbrot.go` | `/mandel`, `/mandelbw` | Mandelbrot fractal PNG (color and B&W) |
| `surface.go` | `/sinc`, `/egg`, `/valley`, `/sq` | 3-D wire-mesh surface plots as SVG |
| `tstrings/` | — | String utility functions |

## Mandelbrot Fractal

Renders the Mandelbrot set as a PNG image by iterating `z = z² + c` for each pixel
and mapping the iteration count to a colour (or black/white threshold).

```go
// HTTP handlers — registered in serve/web/web.go
chapter3.MBGraphHandler(w, r)   // colour PNG at /mandelimage.png
chapter3.MBGraphBWHandler(w, r) // B&W PNG at /mandelbwimage.png
```

- `MandelbrotImage` selects the rendering mode: `MBBlackAndWhite` (greyscale, Exercise 3.5) or
  `MBColor` (colour with super-sampling, Exercise 3.6). The colour mapping is the unexported `mbColor`.

View live: [the-gpl.com/mandel](https://the-gpl.com/mandel) · [the-gpl.com/mandelbw](https://the-gpl.com/mandelbw)

## 3-D Surface Plots

Plots `z = f(x, y)` as a wire-mesh SVG using an isometric projection.
Each surface function is a `func(float64, float64) float64` passed to `PlotOn3DSurface`.

```go
// Write a sinc SVG to stdout
chapter3.SincSVG(os.Stdout)

// Plot any custom function
chapter3.PlotOn3DSurface(os.Stdout, func(x, y float64) float64 {
    return math.Sin(x) * math.Cos(y)
})
```

| Function | Surface shape | Route |
|---|---|---|
| `Sinc(x, y float64) float64` | sin(r)/r ripple | `/sinc` |
| `Egg(x, y float64) float64` | egg-carton bumps | `/egg` |
| `Valley(x, y float64) float64` | valley / saddle | `/valley` |
| `Squares(x, y float64) float64` | (sin(x/π) + cos(y/π))², a grid of bumps | `/sq` |

SVG handlers (used by the web server):
`EggHandlerSVG`, `SincSVG`, `ValleyHandlerSVG`, `SquaresHandlerSVG` — each takes an `io.Writer`.

View live: [/sinc](https://the-gpl.com/sinc) · [/egg](https://the-gpl.com/egg) · [/valley](https://the-gpl.com/valley) · [/sq](https://the-gpl.com/sq)

## String Utilities (`tstrings/`)

```go
tstrings.Basename("a/b/c.go")         // "c"
tstrings.Comma("1234567")             // "1,234,567"
tstrings.CommaWithBuf("9876543")      // "9,876,543"  (bytes.Buffer version)
tstrings.IntsToString([]int{1, 2, 3}) // "[1, 2, 3]"
```

Also defines the `DayOfWeek` and `MonthOfYear` types, with constants made by `iota`, and two
interfaces for them:

```go
type DayOfWeekName interface {
    DayName() string
    Weekend() bool
    Weekday() bool
}

type MonthOfYearName interface {
    MonthName() string
}
```

## Running Tests

```bash
go test ./chapter3/...
go test -v ./chapter3/tstrings/...
```

## Viewing Locally

```bash
the-gpl server --port=8080   # from the repo root, or set GPL_PATH to it
# Then open:
# http://localhost:8080/mandel
# http://localhost:8080/sinc
```

## Go Features Demonstrated

- `complex128` arithmetic for fractal iteration
- `image`, `image/color`, `image/png` standard library
- `math` functions (`Sin`, `Cos`, `Pow`, `Hypot`, `IsInf`)
- SVG generation via `fmt.Fprintf` to `io.Writer`
- Named constants and `iota`
- `bytes.Buffer` vs string concatenation for performance
- Interface definitions with multiple methods
- `strings` and `strconv` standard library utilities
