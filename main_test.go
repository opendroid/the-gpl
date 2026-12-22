package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runMainArgs, when set, makes the test binary run main instead of the tests,
// with the arguments it holds, one per line. Test_commandsRunOutsideRepo uses it
// to run the CLI in a fresh process.
const runMainArgs = "THE_GPL_TEST_RUN_MAIN_ARGS"

func TestMain(m *testing.M) {
	if args, ok := os.LookupEnv(runMainArgs); ok {
		os.Args = append([]string{"the-gpl"}, strings.Split(args, "\n")...)
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// Test_commandsRunOutsideRepo runs commands other than server from an empty
// directory, as for someone who installed the CLI with go install. Package init
// functions run before any command, and the test binary starts in the repo
// root, so only a fresh process started elsewhere shows a command that needs
// the repo's files (#130). The test binary is that process: it runs main
// when runMainArgs is set.
func Test_commandsRunOutsideRepo(t *testing.T) {
	exe, err := os.Executable()
	require.NoError(t, err)

	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"bits", "--n=255"}, "There are 8 one bits in 0X00000000000000FF"},
		{[]string{"temp", "--c=100"}, "100.00°C is 212.00°F = 373.15K"},
		{[]string{"degrees", "--c=212F"}, "Celsius = 100.00°C"},
		{[]string{"count", "--text=Hello, 世界"}, "Bytes=13, Words=2, lines=1"},
		{[]string{"lissajous", "--frames=2", "--file=lis.gif"}, ""},
		{[]string{"dup"}, ""},
		{[]string{"__complete", "li"}, "lissajous\tGenerate Lissajous figures"},
	} {
		t.Run(tc.args[0], func(t *testing.T) {
			dir := t.TempDir()
			cmd := exec.Command(exe)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), runMainArgs+"="+strings.Join(tc.args, "\n"))
			out, err := cmd.CombinedOutput()
			require.NoError(t, err, "the-gpl %s in %s:\n%s", strings.Join(tc.args, " "), dir, out)
			assert.Contains(t, string(out), tc.want)
			if tc.args[0] == "lissajous" {
				gif, err := os.ReadFile(filepath.Join(dir, "lis.gif"))
				require.NoError(t, err)
				assert.True(t, strings.HasPrefix(string(gif), "GIF89a"), "lis.gif is not a GIF")
			}
		})
	}
}

// Test_commandErrorExitsNonZero: a command that fails exits 1 and prints its
// error once (#143). lissajous used to print the error and exit 0.
func Test_commandErrorExitsNonZero(t *testing.T) {
	exe, err := os.Executable()
	require.NoError(t, err)
	file := filepath.Join(t.TempDir(), "no", "such", "dir", "x.gif")
	cmd := exec.Command(exe)
	cmd.Env = append(os.Environ(), runMainArgs+"=lissajous\n--frames=1\n--file="+file)
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	require.ErrorAs(t, err, &exit, "output:\n%s", out)
	assert.Equal(t, 1, exit.ExitCode())
	assert.Equal(t, 1, strings.Count(string(out), "no such file or directory"), "output:\n%s", out)
	assert.NotContains(t, string(out), "Usage:")
}

// childEnv is this process's environment without GPL_PATH and the Google Cloud
// settings, so a server started by a test uses neither Firestore nor a key, plus extra.
func childEnv(extra ...string) []string {
	var env []string
	for _, kv := range os.Environ() {
		switch strings.SplitN(kv, "=", 2)[0] {
		case "GPL_PATH", "GOOGLE_CLOUD_PROJECT", "GOOGLE_APPLICATION_CREDENTIALS", "ANTHROPIC_API_KEY":
			continue
		}
		env = append(env, kv)
	}
	return append(env, extra...)
}

// Test_serverOutsideRepo_explains checks that the server, started outside a
// clone without GPL_PATH, exits and says how to start it.
func Test_serverOutsideRepo_explains(t *testing.T) {
	exe, err := os.Executable()
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe)
	cmd.Dir = t.TempDir()
	cmd.Env = childEnv(runMainArgs + "=server\n--port=0")
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	require.ErrorAs(t, err, &exit, "the server should exit:\n%s", out)
	assert.Equal(t, 1, exit.ExitCode())
	for _, want := range []string{"needs the site's files", "git clone https://github.com/opendroid/the-gpl", `export GPL_PATH=`} {
		assert.Contains(t, string(out), want)
	}
}

// Test_serverWithGPLPath starts the server from an empty directory with
// GPL_PATH set to the repo and checks that it serves a page and a stylesheet,
// which it reads from GPL_PATH.
func Test_serverWithGPLPath(t *testing.T) {
	exe, err := os.Executable()
	require.NoError(t, err)
	root, err := os.Getwd() // go test runs a package's tests in its directory, the repo root
	require.NoError(t, err)

	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := l.Addr().(*net.TCPAddr).Port
	require.NoError(t, l.Close())

	cmd := exec.Command(exe)
	cmd.Dir = t.TempDir()
	cmd.Env = childEnv(runMainArgs+fmt.Sprintf("=server\n--port=%d", port), "GPL_PATH="+root)
	// The server writes its log to a file, which the test reads only on failure:
	// reading a buffer the child's output is still being copied into would race.
	logPath := filepath.Join(t.TempDir(), "server.log")
	logFile, err := os.Create(logPath)
	require.NoError(t, err)
	defer func() { _ = logFile.Close() }()
	cmd.Stdout, cmd.Stderr = logFile, logFile
	serverLog := func() string {
		b, _ := os.ReadFile(logPath)
		return string(b)
	}
	require.NoError(t, cmd.Start())
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})

	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	get := func(path string) int {
		resp, err := http.Get(base + path)
		if err != nil {
			return 0
		}
		_ = resp.Body.Close()
		return resp.StatusCode
	}
	deadline := time.Now().Add(20 * time.Second)
	for get("/about") != http.StatusOK {
		if time.Now().After(deadline) {
			t.Fatalf("the server did not serve /about:\n%s", serverLog())
		}
		time.Sleep(50 * time.Millisecond)
	}
	assert.Equal(t, http.StatusOK, get("/public/css/redesign/main.css"))
	assert.Equal(t, http.StatusOK, get("/robots.txt"))
}
