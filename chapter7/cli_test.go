package chapter7

import (
	"bytes"
	"flag"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test_temperatureFlags checks that each flag type reads a temperature with its
// unit and converts it to its own unit, and refuses one with no unit.
func Test_temperatureFlags(t *testing.T) {
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	fs.SetOutput(new(bytes.Buffer))
	c := CelsiusFlag("c", 0, "", fs)
	f := FahrenheitFlag("f", 0, "", fs)
	k := KelvinFlag("k", 0, "", fs)
	require.NoError(t, fs.Parse([]string{"-c=212F", "-f=100°C", "-k=0c"}))
	assert.Equal(t, "100.00°C", c.String())
	assert.Equal(t, "212.00°F", f.String())
	assert.Equal(t, "273.15°K", k.String())

	err := fs.Parse([]string{"-c=37"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), `invalid temperature "37"`)
}

// Test_degreesCmd checks that the command converts what each flag reads and
// prints only the flags that were given (#131).
func Test_degreesCmd(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--c=212F"}, "Celsius = 100.00°C\n"},
		{[]string{"--c=212F", "--k=0C"}, "Celsius = 100.00°C\nKelvin = 273.15°K\n"},
		{[]string{"--f=-40C"}, "Fahrenheit = -40.00°F\n"},
		{[]string{"-k", "-273.15C"}, "Kelvin = 0.00°K\n"},
	} {
		var out bytes.Buffer
		cmd := NewDegreesCmd()
		cmd.SetOut(&out)
		cmd.SetArgs(tc.args)
		require.NoError(t, cmd.Execute(), "%v", tc.args)
		assert.Equal(t, tc.want, out.String(), "%v", tc.args)
	}
}

func Test_degreesCmd_errorsAndHelp(t *testing.T) {
	var out bytes.Buffer
	cmd := NewDegreesCmd()
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"--c=37"})
	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), `invalid temperature "37"`)

	out.Reset()
	cmd = NewDegreesCmd()
	cmd.SetOut(&out)
	cmd.SetArgs(nil)
	require.NoError(t, cmd.Execute())
	assert.Contains(t, out.String(), "--c temperature")
	assert.Contains(t, out.String(), "the-gpl degrees --c=212F --k=0C")
}

// Test_countCmd checks that the first count is labelled as bytes (#131).
func Test_countCmd(t *testing.T) {
	var out bytes.Buffer
	cmd := NewCountCmd()
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--text=Hello, 世界"})
	require.NoError(t, cmd.Execute())
	assert.Equal(t, "Text:Hello, 世界\nBytes=13, Words=2, lines=1\n", out.String())
}
