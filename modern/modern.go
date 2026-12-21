// Package modern holds the content of the /modern page: what changed in Go
// since "The Go Programming Language" (Donovan and Kernighan, 2015), which
// was written for Go 1.5.
//
// Each [Change] names a book section, the Go release that changed it and, in
// Decls, the declarations in ch*_test.go that show the new way. Those files
// are ordinary tests: go test compiles every declaration, runs the tests and
// checks that each example prints its // Output: comment. The page shows the
// same source, read from the files embedded below, so the code on the page is
// the code that was tested.
package modern

import (
	"bytes"
	"embed"
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"strings"
	"sync"
)

//go:embed ch*_test.go
var sources embed.FS

// BookGo is the Go release the book was written for.
const BookGo = "1.5"

// ChapterTitles are the book's chapter titles, indexed by chapter number.
var ChapterTitles = [...]string{
	1:  "Tutorial",
	2:  "Program Structure",
	3:  "Basic Data Types",
	4:  "Composite Types",
	5:  "Functions",
	6:  "Methods",
	7:  "Interfaces",
	8:  "Goroutines and Channels",
	9:  "Concurrency with Shared Variables",
	10: "Packages and the Go Tool",
	11: "Testing",
	12: "Reflection",
	13: "Low-Level Programming",
}

// Change is one difference between Go as the book describes it and Go now.
// Before, Now and Title may mark code with backquotes.
type Change struct {
	ID      string   // anchor on the page; unique
	Chapter int      // book chapter, 1 to 13
	Section string   // book section where the topic appears, such as "5.6.1"
	Title   string   // what changed, in a few words
	Go      string   // the release that made the change, such as "1.22"
	Before  string   // how it was done before that release
	Now     string   // what to write now
	Decls   []string // declarations in ch*_test.go to show, in order; a method is "Type.Method"
	Shell   string   // commands to show after the code, if any
	Notes   string   // anchor in that release's notes on go.dev, such as "language"

	// Filled in by Changes from the embedded sources.
	Code   string // the declarations in Decls, as source; an example shows its body only
	Output string // what the examples in Decls print
}

// NotesURL returns the link to the release notes for c.
func (c Change) NotesURL() string {
	return "https://go.dev/doc/go" + c.Go + "#" + c.Notes
}

// Changes returns every change in book order, with Code and Output filled in.
// It reads and parses the embedded sources once.
var Changes = sync.OnceValues(func() ([]Change, error) {
	decls, err := parseSources()
	if err != nil {
		return nil, err
	}
	return fill(changes, decls)
})

// fill returns a copy of cs with Code and Output taken from decls.
func fill(cs []Change, decls map[string]decl) ([]Change, error) {
	out := make([]Change, len(cs))
	for i, c := range cs {
		var code, output []string
		for _, name := range c.Decls {
			d, ok := decls[name]
			if !ok {
				return nil, fmt.Errorf("change %q: no declaration %s in ch*_test.go", c.ID, name)
			}
			code = append(code, d.src)
			if d.output != "" {
				output = append(output, d.output)
			}
		}
		c.Code = strings.Join(code, "\n\n")
		c.Output = strings.Join(output, "\n")
		out[i] = c
	}
	return out, nil
}

// decl is one top-level declaration from a ch*_test.go file.
type decl struct {
	file   string // file name, such as "ch05_test.go"
	src    string // source to show
	output string // for an example, what it prints
}

// parseSources reads every embedded file and indexes its declarations by
// name: a function or type by its name, a method as "Type.Method".
func parseSources() (map[string]decl, error) {
	names, err := fs.Glob(sources, "ch*_test.go")
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	decls := map[string]decl{}
	for _, name := range names {
		src, err := sources.ReadFile(name)
		if err != nil {
			return nil, err
		}
		f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		outputs := map[string]string{}
		for _, ex := range doc.Examples(f) {
			outputs["Example"+ex.Name] = strings.TrimSuffix(ex.Output, "\n")
		}
		add := func(key string, d decl) error {
			if _, dup := decls[key]; dup {
				return fmt.Errorf("%s: %s declared twice", name, key)
			}
			decls[key] = d
			return nil
		}
		for _, node := range f.Decls {
			switch n := node.(type) {
			case *ast.FuncDecl:
				key := n.Name.Name
				if n.Recv != nil {
					key = recvName(n.Recv) + "." + key
				}
				d := decl{file: name}
				if out, ok := outputs[key]; ok && n.Recv == nil {
					d.src, err = exampleBody(fset, f, n)
					d.output = out
				} else {
					d.src, err = printNode(fset, f, n, docPos(n.Doc, n.Pos()))
				}
				if err != nil {
					return nil, err
				}
				if err := add(key, d); err != nil {
					return nil, err
				}
			case *ast.GenDecl:
				if n.Tok == token.IMPORT {
					continue
				}
				src, err := printNode(fset, f, n, docPos(n.Doc, n.Pos()))
				if err != nil {
					return nil, err
				}
				for _, spec := range n.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						err = add(s.Name.Name, decl{file: name, src: src})
					case *ast.ValueSpec:
						for _, id := range s.Names {
							if err = add(id.Name, decl{file: name, src: src}); err != nil {
								break
							}
						}
					}
					if err != nil {
						return nil, err
					}
				}
			}
		}
	}
	return decls, nil
}

// recvName returns the type name of a method receiver: "Stack" for
// (s *Stack[T]).
func recvName(recv *ast.FieldList) string {
	t := recv.List[0].Type
	if star, ok := t.(*ast.StarExpr); ok {
		t = star.X
	}
	switch x := t.(type) {
	case *ast.IndexExpr:
		t = x.X
	case *ast.IndexListExpr:
		t = x.X
	}
	if id, ok := t.(*ast.Ident); ok {
		return id.Name
	}
	return fmt.Sprintf("%T", t)
}

// docPos returns where a declaration starts, counting its doc comment.
func docPos(doc *ast.CommentGroup, pos token.Pos) token.Pos {
	if doc != nil {
		return doc.Pos()
	}
	return pos
}

// printNode formats n with the comments of f that lie between start and the
// end of n.
func printNode(fset *token.FileSet, f *ast.File, n ast.Node, start token.Pos) (string, error) {
	var comments []*ast.CommentGroup
	for _, c := range f.Comments {
		if c.Pos() >= start && c.End() <= n.End() {
			comments = append(comments, c)
		}
	}
	var buf bytes.Buffer
	cfg := printer.Config{Mode: printer.UseSpaces | printer.TabIndent, Tabwidth: 8}
	if err := cfg.Fprint(&buf, fset, &printer.CommentedNode{Node: n, Comments: comments}); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// exampleBody returns the statements of an example function, without the
// braces, one level less indented, and without its // Output: comment.
func exampleBody(fset *token.FileSet, f *ast.File, fn *ast.FuncDecl) (string, error) {
	var comments []*ast.CommentGroup
	for _, c := range f.Comments {
		if c.Pos() < fn.Body.Lbrace || c.End() > fn.Body.Rbrace {
			continue
		}
		text := strings.TrimSpace(c.Text())
		if strings.HasPrefix(text, "Output:") || strings.HasPrefix(text, "Unordered output:") {
			continue
		}
		comments = append(comments, c)
	}
	var buf bytes.Buffer
	cfg := printer.Config{Mode: printer.UseSpaces | printer.TabIndent, Tabwidth: 8}
	if err := cfg.Fprint(&buf, fset, &printer.CommentedNode{Node: fn.Body, Comments: comments}); err != nil {
		return "", err
	}
	lines := strings.Split(buf.String(), "\n")
	if len(lines) < 2 || lines[0] != "{" || lines[len(lines)-1] != "}" {
		return "", fmt.Errorf("%s: unexpected body layout", fn.Name.Name)
	}
	lines = lines[1 : len(lines)-1]
	for i, l := range lines {
		lines[i] = strings.TrimPrefix(l, "\t")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n"), nil
}
