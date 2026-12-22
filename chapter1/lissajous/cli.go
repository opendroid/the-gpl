package lissajous

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

// NewLissajousCmd creates the lissajous command
// eg: the-gpl lissajous --cycles=2 --size=256 --frames=10 --file="$HOME/Downloads/lis.gif"
func NewLissajousCmd() *cobra.Command {
	var cycles, size, frames int
	var outFileName string

	cmd := &cobra.Command{
		Use:   "lissajous",
		Short: "Generate Lissajous figures",
		Long: `Generates a GIF animation of Lissajous figures. The image is square, and
--size is half its width: --size=256 makes a 512x512 GIF.`,
		Example: "  the-gpl lissajous --cycles=2 --size=256 --frames=10 --file=lis.gif",
		RunE: func(cmd *cobra.Command, _ []string) error {
			for _, f := range []struct {
				name  string
				value int
			}{{"cycles", cycles}, {"size", size}, {"frames", frames}} {
				if f.value < 1 {
					return fmt.Errorf("--%s is %d; it must be at least 1", f.name, f.value)
				}
			}
			// The flags are fine, so a failure from here on is not a usage error.
			cmd.SilenceUsage = true
			return writeGIF(outFileName, cycles, size, frames)
		},
	}

	cmd.Flags().IntVar(&cycles, "cycles", 2, "number of cycles")
	cmd.Flags().IntVar(&size, "size", 512, "half the image's width in pixels: 256 makes a 512x512 GIF")
	cmd.Flags().IntVar(&frames, "frames", 10, "number of frames")
	cmd.Flags().StringVar(&outFileName, "file", "lis.gif", "name of output file")

	return cmd
}

// writeGIF writes the animation to the file name. If it cannot finish, it
// removes the file rather than leave a broken GIF behind.
func writeGIF(name string, cycles, size, frames int) error {
	f, err := os.Create(name)
	if err != nil {
		return fmt.Errorf("lissajous: %w", err)
	}
	err = saveSquareImage(cycles, size, frames, f)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return errors.Join(fmt.Errorf("lissajous: writing %s: %w", name, err), os.Remove(name))
	}
	return nil
}

// saveSquareImage writes the animation the command's flags describe to w.
func saveSquareImage(cycles, size, frames int, w io.Writer) error {
	config := Config{
		Cycles:     cycles,
		Resolution: 0.000001,
		Size:       size,
		NFrames:    frames,
		DelayMS:    10,
	}
	return Lissajous(w, config)
}
