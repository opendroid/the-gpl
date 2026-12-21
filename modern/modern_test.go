package modern

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// latestMinor is the newest Go release the page covers. Raise it when adding
// a change from a newer release.
const latestMinor = 27

var (
	idRE      = regexp.MustCompile(`^[a-z0-9-]+$`)
	goRE      = regexp.MustCompile(`^1\.(\d+)$`)
	anchorRE  = regexp.MustCompile(`^[a-z0-9_.-]+$`)
	sectionRE = regexp.MustCompile(`^\d+(\.\d+)+$`)
	fileRE    = regexp.MustCompile(`^ch(\d\d)_test\.go$`)
)

// Test_Changes_load checks the embedded sources parse and every change gets
// its code.
func Test_Changes_load(t *testing.T) {
	cs, err := Changes()
	require.NoError(t, err)
	require.Len(t, cs, len(changes))
	for _, c := range cs {
		if len(c.Decls) > 0 {
			assert.NotEmpty(t, c.Code, c.ID)
		}
	}
}

// Test_changes_fields checks each change is complete and well formed.
func Test_changes_fields(t *testing.T) {
	ids := map[string]bool{}
	for _, c := range changes {
		assert.Regexp(t, idRE, c.ID)
		assert.False(t, ids[c.ID], "duplicate id %s", c.ID)
		ids[c.ID] = true

		assert.True(t, c.Chapter >= 1 && c.Chapter < len(ChapterTitles), "%s: chapter %d", c.ID, c.Chapter)
		assert.Regexp(t, sectionRE, c.Section, c.ID)
		assert.True(t, strings.HasPrefix(c.Section, fmt.Sprintf("%d.", c.Chapter)), "%s: section %s is not in chapter %d", c.ID, c.Section, c.Chapter)

		m := goRE.FindStringSubmatch(c.Go)
		if assert.NotNil(t, m, "%s: Go %q", c.ID, c.Go) {
			minor, _ := strconv.Atoi(m[1])
			assert.True(t, minor > 5 && minor <= latestMinor, "%s: Go 1.%d is not after the book's Go %s", c.ID, minor, BookGo)
		}
		assert.Regexp(t, anchorRE, c.Notes, c.ID)
		assert.Equal(t, "https://go.dev/doc/go"+c.Go+"#"+c.Notes, c.NotesURL())

		for field, text := range map[string]string{"Title": c.Title, "Before": c.Before, "Now": c.Now} {
			assert.NotEmpty(t, text, "%s: %s", c.ID, field)
			assert.Equal(t, 0, strings.Count(text, "`")%2, "%s: %s has an unpaired backquote", c.ID, field)
		}
	}
}

// Test_changes_bookOrder checks the changes follow the book: by chapter, then
// by section within a chapter.
func Test_changes_bookOrder(t *testing.T) {
	for i := 1; i < len(changes); i++ {
		a, b := changes[i-1], changes[i]
		assert.False(t, sectionLess(b.Section, a.Section), "%s (§%s) comes after %s (§%s)", b.ID, b.Section, a.ID, a.Section)
	}
}

// sectionLess reports whether book section a comes before b ("5.6" < "5.6.1" < "5.7").
func sectionLess(a, b string) bool {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		x, _ := strconv.Atoi(as[i])
		y, _ := strconv.Atoi(bs[i])
		if x != y {
			return x < y
		}
	}
	return len(as) < len(bs)
}

func Test_sectionLess(t *testing.T) {
	assert.True(t, sectionLess("5.6", "5.6.1"))
	assert.True(t, sectionLess("5.6.1", "5.7"))
	assert.True(t, sectionLess("9.8.3", "10.5"))
	assert.False(t, sectionLess("10.5", "9.8.3"))
	assert.False(t, sectionLess("5.6", "5.6"))
}

// Test_decls_allShown checks every declaration in ch*_test.go is shown by
// exactly one change of the same chapter, so nothing tested is hidden and
// nothing shown is untested.
func Test_decls_allShown(t *testing.T) {
	decls, err := parseSources()
	require.NoError(t, err)
	used := map[string]string{}
	for _, c := range changes {
		for _, name := range c.Decls {
			d, ok := decls[name]
			if !assert.True(t, ok, "%s: no declaration %s", c.ID, name) {
				continue
			}
			assert.Empty(t, used[name], "%s is shown by both %s and %s", name, used[name], c.ID)
			used[name] = c.ID
			m := fileRE.FindStringSubmatch(d.file)
			if assert.NotNil(t, m, d.file) {
				ch, _ := strconv.Atoi(m[1])
				assert.Equal(t, c.Chapter, ch, "%s shows %s from %s", c.ID, name, d.file)
			}
		}
	}
	for name, d := range decls {
		assert.NotEmpty(t, used[name], "%s in %s is shown by no change", name, d.file)
		if strings.HasPrefix(name, "Example") {
			assert.NotEmpty(t, d.output, "%s has no // Output: comment, so go test would not run it", name)
		}
	}
}

// Test_exampleBody checks an example shows its body only, without the braces
// or the // Output: comment, and keeps its other comments.
func Test_exampleBody(t *testing.T) {
	cs, err := Changes()
	require.NoError(t, err)
	byID := map[string]Change{}
	for _, c := range cs {
		byID[c.ID] = c
	}

	loop := byID["loopvar"]
	assert.True(t, strings.HasPrefix(loop.Code, "var prints []func()\n"), loop.Code)
	assert.Contains(t, loop.Code, "// each closure gets its own s")
	assert.NotContains(t, loop.Code, "Output:")
	assert.NotContains(t, loop.Code, "func Example")
	assert.Equal(t, "a\nb\nc", loop.Output)

	// A method keeps its doc comment, and declarations are joined in order.
	gm := byID["generic-methods"]
	assert.True(t, strings.HasPrefix(gm.Code, "// MapTo is a generic method"), gm.Code)
	assert.Contains(t, gm.Code, "func (s *Stack[T]) MapTo[U any](f func(T) U) []U {")
	assert.Equal(t, "[1 20]", gm.Output)

	// A test function is shown whole and has no output.
	st := byID["subtests"]
	assert.True(t, strings.HasPrefix(st.Code, "func TestFields(t *testing.T) {"), st.Code)
	assert.Empty(t, st.Output)

	// A //go:embed directive stays with its variable.
	assert.Contains(t, byID["embed"].Code, "//go:embed testdata/hello.txt\nvar greeting string")
}

func Test_fill_unknownDecl(t *testing.T) {
	_, err := fill([]Change{{ID: "x", Decls: []string{"NoSuchThing"}}}, map[string]decl{})
	assert.ErrorContains(t, err, "NoSuchThing")
}
