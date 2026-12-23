package web

import (
	"go/scanner"
	"go/token"
	"html/template"
	"strings"
)

// Token classes for highlighted Go, styled in modern.css (.hl-k and so on).
const (
	hlKeyword  = "k" // keywords and predeclared types: func, map, string, error
	hlString   = "s" // string and rune literals
	hlNumber   = "n" // number literals, and nil, true, false and iota
	hlComment  = "c"
	hlFunc     = "f" // a name that is called or declared as a function
	hlTypeName = "t" // the package name, and an exported name after a dot that isn't called: atomic.Int32
)

// predeclaredTypes take the keyword color, as they read like part of the language.
var predeclaredTypes = map[string]bool{
	"any": true, "bool": true, "byte": true, "comparable": true, "complex64": true, "complex128": true,
	"error": true, "float32": true, "float64": true, "int": true, "int8": true, "int16": true,
	"int32": true, "int64": true, "rune": true, "string": true, "uint": true, "uint8": true,
	"uint16": true, "uint32": true, "uint64": true, "uintptr": true,
}

// predeclaredConsts take the number color.
var predeclaredConsts = map[string]bool{"nil": true, "true": true, "false": true, "iota": true}

// lexeme is one token of the source, with its byte range.
type lexeme struct {
	tok        token.Token
	start, end int
}

// lexGo splits Go source into the tokens go/scanner finds, in order, leaving
// out the semicolons the scanner inserts at line ends, which aren't in the
// source. The text between two tokens is white space.
func lexGo(src string) []lexeme {
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(src))
	var s scanner.Scanner
	s.Init(file, []byte(src), func(token.Position, string) {}, scanner.ScanComments)
	var out []lexeme
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			return out
		}
		if tok == token.SEMICOLON && lit == "\n" {
			continue // inserted, not in the source
		}
		start := file.Offset(pos)
		text := lit
		if text == "" {
			text = tok.String()
		}
		out = append(out, lexeme{tok: tok, start: start, end: start + len(text)})
	}
}

// highlightGo returns Go source as HTML, each token that has a class wrapped
// in a span. All text is escaped, and removing the spans gives back the source
// exactly (Test_highlightGo_roundTrip), so copying the code copies the source.
func highlightGo(src string) template.HTML {
	lex := lexGo(src)
	var b strings.Builder
	at := 0
	for i, l := range lex {
		if l.start < at || l.end > len(src) {
			// The scanner reported a token that isn't where its text is,
			// which only malformed source does: show the rest plain.
			break
		}
		b.WriteString(template.HTMLEscapeString(src[at:l.start]))
		text := src[l.start:l.end]
		if class := hlClass(lex, i, src); class != "" {
			b.WriteString(`<span class="hl-` + class + `">`)
			b.WriteString(template.HTMLEscapeString(text))
			b.WriteString(`</span>`)
		} else {
			b.WriteString(template.HTMLEscapeString(text))
		}
		at = l.end
	}
	b.WriteString(template.HTMLEscapeString(src[at:]))
	return template.HTML(b.String()) // #nosec G203 -- every piece of src is escaped above
}

// CodeBox is code as a page shows it (the "codebox" template): its HTML, the
// label shown with the copy button, and whether the two need a strip of their
// own above the code.
type CodeBox struct {
	HTML  template.HTML
	Lang  string // the label: "go" or "shell"
	Strip bool   // the first line is too long to share with the label and button
}

// codeBesideMax is the longest first line, in columns, that leaves room for the
// "go" label and the button beside it on a 320-pixel-wide phone. Every drill
// starts with "package main", 12 columns. A longer label leaves less room.
const codeBesideMax = 18

// newCodeBox returns Go source, highlighted.
func newCodeBox(src string) CodeBox {
	return codeBox(src, highlightGo(src), "go")
}

// newShellBox returns shell commands, escaped but not highlighted.
func newShellBox(src string) CodeBox {
	return codeBox(src, template.HTML(template.HTMLEscapeString(src)), "shell") // #nosec G203 -- escaped
}

// codeBox measures src's first line, counting a tab to the next multiple of 4
// as the page's tab-size does.
func codeBox(src string, h template.HTML, lang string) CodeBox {
	first, _, _ := strings.Cut(src, "\n")
	cols := 0
	for _, r := range first {
		if r == '\t' {
			cols += 4 - cols%4
		} else {
			cols++
		}
	}
	return CodeBox{HTML: h, Lang: lang, Strip: cols > codeBesideMax-(len(lang)-len("go"))}
}

// hlClass is the class of token i, or "" for plain text.
func hlClass(lex []lexeme, i int, src string) string {
	l := lex[i]
	switch {
	case l.tok.IsKeyword():
		return hlKeyword
	case l.tok == token.STRING || l.tok == token.CHAR:
		return hlString
	case l.tok == token.INT || l.tok == token.FLOAT || l.tok == token.IMAG:
		return hlNumber
	case l.tok == token.COMMENT:
		return hlComment
	case l.tok != token.IDENT:
		return ""
	}
	name := src[l.start:l.end]
	prev, next := token.ILLEGAL, token.ILLEGAL
	if i > 0 {
		prev = lex[i-1].tok
	}
	if i+1 < len(lex) {
		next = lex[i+1].tok
	}
	switch {
	case prev == token.PACKAGE:
		return hlTypeName
	case next == token.LPAREN && prev != token.PERIOD && predeclaredTypes[name]:
		return hlKeyword // a conversion such as string(b)
	case next == token.LPAREN:
		return hlFunc
	case predeclaredTypes[name] && prev != token.PERIOD:
		return hlKeyword
	case predeclaredConsts[name] && prev != token.PERIOD:
		return hlNumber
	case prev == token.PERIOD && token.IsExported(name):
		return hlTypeName
	}
	return ""
}
