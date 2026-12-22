package dup

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// NewDupCmd creates the dup command.
// eg: printf 'go\nrust\ngo\n' | the-gpl dup
func NewDupCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "dup [file ...]",
		Short: "Print lines that occur more than once",
		Long: `Counts the lines of each file, or of standard input when no file is named,
and prints each line that occurs more than once with its count, the most
frequent first. Given files, it also prints the files each line occurs in
(Exercise 1.4). A file it can't read is reported, and the rest are still
counted.`,
		Example: "  printf 'go\\nrust\\ngo\\n' | the-gpl dup\n  the-gpl dup notes.txt todo.txt",
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			var c Counter
			var errs []error
			if len(args) == 0 {
				if err := c.Add("-", cmd.InOrStdin()); err != nil {
					errs = append(errs, fmt.Errorf("dup: reading standard input: %w", err))
				}
			}
			for _, name := range args {
				if err := addFile(&c, name); err != nil {
					errs = append(errs, err)
				}
			}
			if err := write(cmd.OutOrStdout(), c.Duplicates(), len(args) > 0); err != nil {
				errs = append(errs, err)
			}
			return errors.Join(errs...)
		},
	}
}

// addFile counts the lines of the named file.
func addFile(c *Counter, name string) error {
	f, err := os.Open(name)
	if err != nil {
		return fmt.Errorf("dup: %w", err)
	}
	defer func() { _ = f.Close() }() // read only: Close has nothing to report
	if err := c.Add(name, f); err != nil {
		return fmt.Errorf("dup: reading %s: %w", name, err)
	}
	return nil
}

// write prints one line per duplicate: its count, a tab and the line, then,
// if withFiles, a tab and the files it occurs in.
func write(out io.Writer, dups []Line, withFiles bool) error {
	w := bufio.NewWriter(out)
	for _, d := range dups {
		if withFiles {
			_, _ = fmt.Fprintf(w, "%d\t%s\t%s\n", d.Count, d.Text, strings.Join(d.Files, ", "))
		} else {
			_, _ = fmt.Fprintf(w, "%d\t%s\n", d.Count, d.Text)
		}
	}
	return w.Flush() // a bufio.Writer keeps its first error, so Flush reports it
}
