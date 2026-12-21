// Package drills holds the site's idiom drills: short Go programs, each with a
// question about it and an answer in our own words.
//
// Every drill runs under the latest Go, which is the toolchain running its
// tests, and its output is testdata/<id>/output.txt. A drill whose point is how
// older Go behaved also lists those go lines in Older, with one
// testdata/<id>/output-go1.N.txt each. Programs and outputs are compiled into
// the binary, so a page shows exactly the files the harness in drills_test.go
// checks. The harness runs each drill in a module of its own whose go.mod names
// the version, and fails if the output differs from the file. Moving to a new
// Go release needs no data change: the harness reruns every drill under it and
// flags any whose output changed.
//
// The files live under testdata so that go build, go vet and the linters skip
// them: a drill may show code that is only correct under an older go line.
package drills

import (
	"embed"
	"fmt"
	"io/fs"
	"regexp"
	"runtime"
	"sync"
)

//go:embed testdata
var files embed.FS

// Drill is one idiom drill.
type Drill struct {
	ID       string
	Chapter  int      // the book chapter it belongs to
	Title    string   // a short name, plain text
	Older    []string // older go lines to compare with, oldest first, such as "1.21"; usually none
	Question string   // what the reader is asked about the program
	Answer   string   // the explanation shown after they answer

	// Code and Runs are filled in by Load.
	Code string // the program, testdata/<id>/main.go
	Runs []Run  // one per entry in Older, then one for the latest Go
}

// Run is a drill's checked output under one go line.
type Run struct {
	Go     string // such as "1.27"
	Latest bool   // whether Go is the latest version, the one this binary was built with
	Output string
}

// Load returns the drills with their programs and checked outputs.
var Load = sync.OnceValues(func() ([]Drill, error) {
	latest := LatestGo()
	if latest == "" {
		return nil, fmt.Errorf("drills: cannot read a Go version from %q", runtime.Version())
	}
	return load(files, drills, latest)
})

// load fills each drill's Code and Runs from fsys, which is laid out like testdata.
func load(fsys fs.FS, ds []Drill, latest string) ([]Drill, error) {
	out := make([]Drill, len(ds))
	for i, d := range ds {
		code, err := fs.ReadFile(fsys, MainPath(d.ID))
		if err != nil {
			return nil, fmt.Errorf("drill %s: %w", d.ID, err)
		}
		d.Code = string(code)
		d.Runs = nil
		for _, v := range append(d.Older[:len(d.Older):len(d.Older)], latest) {
			isLatest := v == latest
			b, err := fs.ReadFile(fsys, OutputPath(d.ID, v, isLatest))
			if err != nil {
				return nil, fmt.Errorf("drill %s: %w", d.ID, err)
			}
			d.Runs = append(d.Runs, Run{Go: v, Latest: isLatest, Output: string(b)})
		}
		out[i] = d
	}
	return out, nil
}

var versionRE = regexp.MustCompile(`^go(1\.\d+)`)

// LatestGo returns the go line drills run under by default: the version of the
// toolchain this binary was built with, without its patch number, such as
// "1.27". It returns "" for a version it cannot read, such as a development build.
func LatestGo() string {
	if m := versionRE.FindStringSubmatch(runtime.Version()); m != nil {
		return m[1]
	}
	return ""
}

// MainPath is the path of a drill's program, relative to this package.
func MainPath(id string) string { return "testdata/" + id + "/main.go" }

// OutputPath is the path of a drill's expected output under go line v,
// relative to this package. The latest Go's output has no version in its name,
// so a new release reuses it.
func OutputPath(id, v string, latest bool) string {
	if latest {
		return "testdata/" + id + "/output.txt"
	}
	return "testdata/" + id + "/output-go" + v + ".txt"
}
