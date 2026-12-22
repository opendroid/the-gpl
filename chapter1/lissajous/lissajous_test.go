package lissajous

import (
	"bytes"
	"errors"
	"image/gif"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var config = Config{
	Cycles:     2,
	Resolution: 0.000001,
	Size:       512,
	NFrames:    12,
	DelayMS:    10,
}

// cd lissajous
// go test -run TestLissajous -v
func TestLissajous(t *testing.T) {
	gifImageName := filepath.Join(t.TempDir(), "lis.gif")
	gifImage, err := os.Create(gifImageName)
	require.Nil(t, err)
	require.NotNil(t, gifImage)

	require.NoError(t, Lissajous(gifImage, config))
	require.NoError(t, gifImage.Close())
	checkImageSizeAndType(t, gifImageName, "gif", 1024, 1024)
}

// go test -run TestLissajous_Interface -v
func TestLissajous_Interface(t *testing.T) {

	// Call on config
	gifImageName := filepath.Join(t.TempDir(), "lis2.gif")
	gifImage, err := os.Create(gifImageName)
	require.Nil(t, err)
	require.NotNil(t, gifImage)
	require.NoError(t, config.Lissajous(gifImage))
	require.NoError(t, gifImage.Close())
	checkImageSizeAndType(t, gifImageName, "gif", 1024, 1024)
}

// checkImageSizeAndType helper function
func checkImageSizeAndType(t *testing.T, gifImageName string, imageType string, imageWidth int, imageLength int) {
	// Check if image was written for size
	gifImage, err := os.Open(gifImageName)
	require.Nil(t, err)
	require.NotNil(t, gifImage)
	exifInfo, err := gif.Decode(gifImage)
	require.Nil(t, err)
	require.NotNil(t, imageType)
	assert.Equal(t, "gif", imageType)
	require.NotNil(t, exifInfo)
	t.Logf("Size: %v", exifInfo.Bounds().Size())
	imageSize := exifInfo.Bounds().Size()
	assert.Equal(t, imageWidth, imageSize.X)
	assert.Equal(t, imageLength, imageSize.Y)
}

// TestLissajous_badConfig: a config that would draw nothing, or loop forever,
// is refused before anything is written.
func TestLissajous_badConfig(t *testing.T) {
	good := Config{Cycles: 1, Resolution: 0.01, Size: 4, NFrames: 1, DelayMS: 10}
	for name, change := range map[string]func(*Config){
		"Size 0":         func(c *Config) { c.Size = 0 },
		"Size negative":  func(c *Config) { c.Size = -3 },
		"NFrames 0":      func(c *Config) { c.NFrames = 0 },
		"Cycles 0":       func(c *Config) { c.Cycles = 0 },
		"Resolution 0":   func(c *Config) { c.Resolution = 0 },
		"Resolution NaN": func(c *Config) { c.Resolution = math.NaN() },
	} {
		t.Run(name, func(t *testing.T) {
			c := good
			change(&c)
			var buf bytes.Buffer
			assert.Error(t, Lissajous(&buf, c))
			assert.Error(t, c.Lissajous(&buf))
			assert.Zero(t, buf.Len(), "wrote %d bytes", buf.Len())
		})
	}
	var buf bytes.Buffer
	require.NoError(t, Lissajous(&buf, good))
	assert.True(t, strings.HasPrefix(buf.String(), "GIF89a"))
}

// failWriter fails every write.
type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

// TestLissajous_writeError: a failed write is returned, not dropped.
func TestLissajous_writeError(t *testing.T) {
	c := Config{Cycles: 1, Resolution: 0.01, Size: 4, NFrames: 1, DelayMS: 10}
	assert.ErrorContains(t, Lissajous(failWriter{}, c), "disk full")
	assert.ErrorContains(t, c.Lissajous(failWriter{}), "disk full")
}

// runCmd runs the lissajous command with args and returns its output and error.
func runCmd(args ...string) (string, error) {
	cmd := NewLissajousCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

// TestNewLissajousCmd checks the command's output and its errors (#143).
func TestNewLissajousCmd(t *testing.T) {
	dir := t.TempDir()

	t.Run("size is half the width", func(t *testing.T) {
		name := filepath.Join(dir, "small.gif")
		out, err := runCmd("--size=8", "--frames=1", "--cycles=1", "--file="+name)
		require.NoError(t, err, out)
		checkImageSizeAndType(t, name, "gif", 16, 16)
	})

	t.Run("file cannot be created", func(t *testing.T) {
		name := filepath.Join(dir, "no", "such", "dir", "x.gif")
		out, err := runCmd("--size=8", "--frames=1", "--file="+name)
		require.Error(t, err)
		assert.ErrorIs(t, err, fs.ErrNotExist)
		assert.Contains(t, err.Error(), name)
		assert.NotContains(t, out, "Usage:", "a file error is not a usage error")
	})

	for _, flag := range []string{"--size=0", "--frames=0", "--cycles=0", "--size=-3"} {
		t.Run(flag, func(t *testing.T) {
			name := filepath.Join(dir, "bad.gif")
			out, err := runCmd(flag, "--file="+name)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "must be at least 1")
			assert.Contains(t, out, "Usage:")
			assert.NoFileExists(t, name)
		})
	}

	t.Run("help says what size means", func(t *testing.T) {
		out, err := runCmd("--help")
		require.NoError(t, err)
		assert.Contains(t, out, "256 makes a 512x512 GIF")
	})
}
