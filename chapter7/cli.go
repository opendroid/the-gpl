package chapter7

import (
	"flag"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// NewDegreesCmd creates the degrees command. Each flag reads a temperature with
// its unit and prints it in the flag's own unit.
// eg: the-gpl degrees --c=212F --k=0C
func NewDegreesCmd() *cobra.Command {
	// The flags are the flag.Value types in tempConv.go, registered on a
	// standard library FlagSet as the book does. Cobra reads them through pflag,
	// which takes the FlagSet as it is.
	fs := flag.NewFlagSet("degrees", flag.ContinueOnError)
	celsius := CelsiusFlag("c", 0, "a temperature to show in Celsius, such as 212F or 300K", fs)
	fahrenheit := FahrenheitFlag("f", 0, "a temperature to show in Fahrenheit, such as 100C", fs)
	kelvin := KelvinFlag("k", 0, "a temperature to show in Kelvin, such as 0C", fs)

	cmd := &cobra.Command{
		Use:   "degrees",
		Short: "Convert temperatures between Celsius, Fahrenheit and Kelvin",
		Long: `Reads each temperature with its unit, such as 212F, 100C or 300K, and prints
it in the unit its flag names: --c for Celsius, --f for Fahrenheit, --k for Kelvin.`,
		Example: "  the-gpl degrees --c=212F --k=0C",
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			shown := false
			if cmd.Flags().Changed("c") {
				_, _ = fmt.Fprintf(out, "Celsius = %s\n", *celsius)
				shown = true
			}
			if cmd.Flags().Changed("f") {
				_, _ = fmt.Fprintf(out, "Fahrenheit = %s\n", *fahrenheit)
				shown = true
			}
			if cmd.Flags().Changed("k") {
				_, _ = fmt.Fprintf(out, "Kelvin = %s\n", *kelvin)
				shown = true
			}
			if !shown {
				return cmd.Help()
			}
			return nil
		},
	}
	cmd.Flags().AddGoFlagSet(fs)
	return cmd
}

// NewCountCmd creates the count command
// eg: the-gpl count --text="some text"
func NewCountCmd() *cobra.Command {
	var text string

	cmd := &cobra.Command{
		Use:   "count",
		Short: "Count bytes, words and lines",
		Long: `Counts the bytes, words and lines in a text. A character outside ASCII
takes more than one byte in UTF-8, so the byte count can exceed the number of characters.`,
		Run: func(cmd *cobra.Command, _ []string) {
			b, w, l := CountCharsWordsLines(strings.NewReader(text))
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Text:%s\nBytes=%d, Words=%d, lines=%d\n", text, b, w, l)
		},
	}

	cmd.Flags().StringVar(&text, "text", "The quick brown 狐狸\n jumps over the lazy 狗", "the text to count")

	return cmd
}
