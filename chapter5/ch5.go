// Package chapter5 covers Chapter 5 of The Go Programming Language: Functions.
//
// Demonstrates recursion, first-class functions, closures, variadic arguments,
// multiple return values, and error handling through HTML parsing and web crawling examples.
package chapter5

import (
	"fmt"
	"io"
	"strings"

	"golang.org/x/net/html"
)

// E51FindLinks collects all href values from the HTML parse tree rooted at n.
// Uses recursive traversal (FirstChild + NextSibling) instead of a loop. Exercise 5.1.
func E51FindLinks(href []string, n *html.Node) []string {
	if n == nil { // Terminal node reached. Return
		return href
	}
	if n.Type == html.ElementNode && n.Data == "a" {
		for _, a := range n.Attr {
			if a.Key == "href" {
				if strings.Contains(a.Val, "javascript:") {
					continue
				}
				href = append(href, a.Val)
			}
		}
	}
	href = E51FindLinks(href, n.FirstChild)
	href = E51FindLinks(href, n.NextSibling)
	return href
}

// Exercise 5.7: Develop startElement and endElement into a general HTML pretty-printer.
// Print comment nodes, text nodes, and the attributes of each element (<a href='...'>).
// Use short forms like <img/> instead of <img> </img> when an element has no children.
// Write a test to ensure that the output can be parsed successfully. (See Chapter 11.)

// tabSize number of spaces per tab
const tabSize = 2

// voidElements never have children, so they print in the short form <br/>.
// HTML ignores the slash on any other HTML element: <div/> opens a div that
// swallows what follows. So an empty div prints as <div></div>.
var voidElements = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true,
	"img": true, "input": true, "keygen": true, "link": true, "meta": true,
	"param": true, "source": true, "track": true, "wbr": true,
}

// rawTextElements hold text that the parser does not unescape, such as a
// script's "a && b", so their text prints as it is.
var rawTextElements = map[string]bool{
	"iframe": true, "noembed": true, "noframes": true, "noscript": true,
	"plaintext": true, "script": true, "style": true, "xmp": true,
}

// prettyPrinter holds the indent depth and the first write error, so the
// start and end callbacks of forEachNode need no package state.
type prettyPrinter struct {
	w     io.Writer
	depth int
	err   error
}

// E57PrettyPrint writes the HTML tree rooted at n to w: one tag, comment or
// line of text per line, indented by depth. Text keeps its words but not its
// spacing. Parsing the output and printing it again gives the same output.
// Exercise 5.7.
func E57PrettyPrint(w io.Writer, n *html.Node) error {
	p := &prettyPrinter{w: w}
	forEachNode(n, p.start, p.end)
	return p.err
}

// line writes s on its own line at the current depth.
func (p *prettyPrinter) line(s string) {
	if p.err == nil {
		_, p.err = fmt.Fprintf(p.w, "%*s%s\n", p.depth*tabSize, "", s)
	}
}

// start prints n's opening tag, comment, doctype or text.
func (p *prettyPrinter) start(n *html.Node) {
	switch n.Type {
	case html.DoctypeNode:
		p.line("<!DOCTYPE " + doctype(n) + ">")
	case html.CommentNode:
		p.line("<!--" + n.Data + "-->")
	case html.ElementNode:
		tag := n.Data + attributes(n)
		switch {
		case n.FirstChild != nil:
			p.line("<" + tag + ">")
			p.depth++
		case voidElements[n.Data] || n.Namespace != "": // SVG and MathML honour the slash
			p.line("<" + tag + "/>")
		default:
			p.line("<" + tag + "></" + n.Data + ">")
		}
	case html.TextNode:
		raw := n.Parent != nil && n.Parent.Type == html.ElementNode && rawTextElements[n.Parent.Data]
		for _, text := range strings.Split(n.Data, "\n") {
			text = strings.TrimSpace(text)
			if text == "" {
				continue
			}
			if !raw {
				text = html.EscapeString(text)
			}
			p.line(text)
		}
	}
}

// end prints the closing tag of an element that has children.
func (p *prettyPrinter) end(n *html.Node) {
	if n.Type == html.ElementNode && n.FirstChild != nil {
		p.depth--
		p.line("</" + n.Data + ">")
	}
}

// attributes returns n's attributes as ` key="value"` pairs, values escaped.
func attributes(n *html.Node) string {
	var b strings.Builder
	for _, a := range n.Attr {
		key := a.Key
		if a.Namespace != "" {
			key = a.Namespace + ":" + key
		}
		fmt.Fprintf(&b, ` %s="%s"`, key, html.EscapeString(a.Val))
	}
	return b.String()
}

// doctype returns the doctype's name, with its public and system ids if any.
func doctype(n *html.Node) string {
	var public, system string
	for _, a := range n.Attr {
		switch a.Key {
		case "public":
			public = a.Val
		case "system":
			system = a.Val
		}
	}
	switch {
	case public != "" && system != "":
		return fmt.Sprintf("%s PUBLIC %q %q", n.Data, public, system)
	case public != "":
		return fmt.Sprintf("%s PUBLIC %q", n.Data, public)
	case system != "":
		return fmt.Sprintf("%s SYSTEM %q", n.Data, system)
	}
	return n.Data
}

// Expand replaces each $var token in s by calling f("var") and returns the result.
// Exercise 5.9.
func Expand(s string, f func(string) string) string {
	chars := strings.Split(s, " ")
	for i, word := range chars {
		if strings.HasPrefix(word, "$") {
			chars[i] = f(word[1:])
		}
	}
	return strings.Join(chars, " ")
}
