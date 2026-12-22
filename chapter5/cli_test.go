package chapter5

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test_expandHome checks that a leading "~" becomes the home directory, as the
// --dir default "~/Downloads/" needs, and that other paths pass through (#137).
func Test_expandHome(t *testing.T) {
	home, err := os.UserHomeDir()
	require.NoError(t, err)
	tests := []struct{ in, want string }{
		{"~", home},
		{"~/Downloads/", filepath.Join(home, "Downloads")},
		{"/tmp/crawl", "/tmp/crawl"},
		{"crawl", "crawl"},
		{"~other/x", "~other/x"}, // another user's home is not expanded
		{"", ""},
	}
	for _, tt := range tests {
		got, err := expandHome(tt.in)
		assert.NoError(t, err, tt.in)
		assert.Equal(t, tt.want, got, tt.in)
	}
}

// Test_parseCmd_unknownType checks that an unknown --type is an error that
// lists the valid ones, rather than a run that prints nothing (#137).
func Test_parseCmd_unknownType(t *testing.T) {
	cmd := NewParseCmd()
	cmd.SetArgs([]string{"--type=nope"})
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), `unknown --type "nope"`)
	assert.Contains(t, err.Error(), parseTypes)
}
