package chapter5

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

// NewParseCmd creates the parse command
// eg: the-gpl parse --type=links --site=https://www.yahoo.com
func NewParseCmd() *cobra.Command {
	var parseType string
	var site string
	var dir string

	cmd := &cobra.Command{
		Use:   "parse",
		Short: "HTML parsing utilities",
		Long:  `Parse a site for links, outline, images, scripts, css, pretty print, or crawl.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			switch parseType {
			case "outline":
				outline, err := ParseOutline(site)
				if err != nil {
					fmt.Printf("ExecCmd: HTML Outline error: %v\n", err)
				}
				printSlice(outline, "Outline for "+site)
			case "links":
				links, err := ParseLinks(site)
				if err != nil {
					fmt.Printf("ExecCmd: HTML Links error: %v\n", err)
				}
				printSlice(links, "Links in "+site)
			case "images":
				images, err := ParseImages(site)
				if err != nil {
					fmt.Printf("ExecCmd: HTML Images error: %v\n", err)
				}
				printSlice(images, "Images in "+site)
			case "scripts":
				images, err := ParseScripts(site)
				if err != nil {
					fmt.Printf("ExecCmd: HTML Scripts error: %v\n", err)
				}
				printSlice(images, "Scripts in "+site)
			case "css":
				images, err := ParseCss(site)
				if err != nil {
					fmt.Printf("ExecCmd: HTML CSS error: %v\n", err)
				}
				printSlice(images, "CSS in "+site)
			case "pretty":
				if err := PrettyHTML(os.Stdout, site); err != nil {
					fmt.Printf("ExecCmd: HTML Pretty error: %v\n", err)
				}
			case "crawl":
				d, err := expandHome(dir)
				if err != nil {
					return err
				}
				n, err := Crawl(site, d)
				if err != nil {
					fmt.Printf("ExecCmd: Crawl error: %v\n", err)
				}
				fmt.Printf("ExecCmd: Crawl %d pages fetched\n", n)
			default:
				return fmt.Errorf("unknown --type %q: use one of %s", parseType, parseTypes)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&parseType, "type", "outline", "one of: "+parseTypes)
	cmd.Flags().StringVar(&site, "site", "https://www.yahoo.com/", "page to parse, such as --site=https://go.dev")
	cmd.Flags().StringVar(&dir, "dir", "~/Downloads/", "where crawl saves pages; each site gets a folder named for its host")

	return cmd
}

// parseTypes lists the values --type accepts.
const parseTypes = "outline, links, images, scripts, css, pretty, crawl"

// expandHome replaces a leading "~" in dir with the user's home directory.
// A shell may leave "~" after the "=" in --dir=~/x unexpanded (bash does), and
// a default value never reaches a shell, so the command expands it itself.
func expandHome(dir string) (string, error) {
	if dir != "~" && !strings.HasPrefix(dir, "~/") {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("expand %s: %w", dir, err)
	}
	return filepath.Join(home, dir[1:]), nil
}

// printSlice prints a slice on stdout
func printSlice(a []string, message string) {
	fmt.Printf("%s:\n", message)
	for i, d := range a {
		fmt.Printf("%d: %s\n", i+1, d)
	}
}
