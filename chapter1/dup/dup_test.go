package dup

import (
	"bufio"
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCounter: counts add up across inputs, each line lists the inputs it is
// in once, unique lines are left out, and the order is fixed.
func TestCounter(t *testing.T) {
	var c Counter // the zero value is ready
	require.NoError(t, c.Add("a.txt", strings.NewReader("go\nrust\nzig\ngo\n")))
	require.NoError(t, c.Add("b.txt", strings.NewReader("zig\r\nc\nzig")))
	require.NoError(t, c.Add("a.txt", strings.NewReader("c\n")))
	assert.Equal(t, []Line{
		{Text: "zig", Count: 3, Files: []string{"a.txt", "b.txt"}},
		{Text: "c", Count: 2, Files: []string{"b.txt", "a.txt"}},
		{Text: "go", Count: 2, Files: []string{"a.txt"}},
	}, c.Duplicates())
}

// TestCounter_noDuplicates: no line repeats, or there is no input at all.
func TestCounter_noDuplicates(t *testing.T) {
	var c Counter
	assert.Empty(t, c.Duplicates())
	require.NoError(t, c.Add("x", strings.NewReader("a\nb\nc\n")))
	assert.Empty(t, c.Duplicates())
}

// TestCounter_Files: changing a returned Line does not change the Counter.
func TestCounter_Files(t *testing.T) {
	var c Counter
	require.NoError(t, c.Add("x", strings.NewReader("a\na\n")))
	c.Duplicates()[0].Files[0] = "changed"
	assert.Equal(t, []string{"x"}, c.Duplicates()[0].Files)
}

// TestCounter_longLines: lines past bufio.Scanner's 64 KiB default are read,
// and one past MaxLineBytes is an error, with the lines before it counted.
func TestCounter_longLines(t *testing.T) {
	long := strings.Repeat("x", 100<<10)
	var c Counter
	require.NoError(t, c.Add("x", strings.NewReader(long+"\n"+long+"\n")))
	require.Len(t, c.Duplicates(), 1)
	assert.Equal(t, 2, c.Duplicates()[0].Count)

	var d Counter
	err := d.Add("x", strings.NewReader("a\na\n"+strings.Repeat("y", MaxLineBytes+1)+"\n"))
	assert.ErrorIs(t, err, bufio.ErrTooLong)
	assert.Equal(t, []Line{{Text: "a", Count: 2, Files: []string{"x"}}}, d.Duplicates())
}

// failReader returns its data, then an error.
type failReader struct{ data *strings.Reader }

func (r failReader) Read(p []byte) (int, error) {
	if r.data.Len() == 0 {
		return 0, errors.New("disk failed")
	}
	return r.data.Read(p)
}

// TestCounter_readError: a read error is returned.
func TestCounter_readError(t *testing.T) {
	var c Counter
	assert.ErrorContains(t, c.Add("x", failReader{strings.NewReader("a\na\n")}), "disk failed")
}

// run runs the dup command in dir with args and stdin, and returns its
// output, error output and error.
func run(t *testing.T, dir, stdin string, args ...string) (string, string, error) {
	t.Helper()
	t.Chdir(dir)
	cmd := NewDupCmd()
	var out, errOut bytes.Buffer
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), errOut.String(), err
}

// TestNewDupCmd checks the command's output and errors.
func TestNewDupCmd(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.txt"), []byte("go\nrust\nzig\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "b.txt"), []byte("go\nzig\nzig\n"), 0o644))

	t.Run("standard input", func(t *testing.T) {
		out, _, err := run(t, dir, "go\nrust\ngo\n")
		require.NoError(t, err)
		assert.Equal(t, "2\tgo\n", out)
	})

	t.Run("files", func(t *testing.T) {
		out, _, err := run(t, dir, "ignored\nignored\n", "a.txt", "b.txt")
		require.NoError(t, err)
		assert.Equal(t, "3\tzig\ta.txt, b.txt\n2\tgo\ta.txt, b.txt\n", out)
	})

	t.Run("a missing file", func(t *testing.T) {
		out, errOut, err := run(t, dir, "", "a.txt", "missing.txt", "b.txt")
		require.ErrorIs(t, err, fs.ErrNotExist)
		assert.Contains(t, err.Error(), "missing.txt")
		assert.Equal(t, "3\tzig\ta.txt, b.txt\n2\tgo\ta.txt, b.txt\n", out, "the other files are still counted")
		assert.NotContains(t, errOut, "Usage:")
	})

	t.Run("a directory", func(t *testing.T) {
		_, _, err := run(t, dir, "", ".")
		assert.Error(t, err)
	})
}
