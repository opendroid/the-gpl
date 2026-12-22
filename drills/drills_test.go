package drills

import (
	"bytes"
	"context"
	"flag"
	"go/format"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var update = flag.Bool("update", false, "rewrite each drill's expected output files from a fresh run")

// runTimeout bounds one `go run` of a drill.
const runTimeout = 2 * time.Minute

// TestDrills is the harness. It runs every drill under each older go line it
// lists and under the latest Go, and fails if the output differs from the file
// a page shows.
func TestDrills(t *testing.T) {
	latest := LatestGo()
	require.NotEmpty(t, latest, "cannot read the toolchain's Go version")
	for _, d := range drills {
		t.Run(d.ID, func(t *testing.T) {
			t.Parallel()
			code, err := fs.ReadFile(files, MainPath(d.ID))
			require.NoError(t, err)
			for _, v := range append(d.Older[:len(d.Older):len(d.Older)], latest) {
				t.Run("go"+v, func(t *testing.T) {
					got := runDrill(t, code, v)
					path := OutputPath(d.ID, v, v == latest)
					if *update {
						require.NoError(t, os.WriteFile(filepath.FromSlash(path), []byte(got), 0o644))
						return
					}
					want, err := fs.ReadFile(files, path)
					require.NoError(t, err, "no expected output: run go test ./drills -update, then read the file")
					assert.Equal(t, string(want), got, "%s under go %s printed something other than %s", d.ID, v, path)
				})
			}
		})
	}
}

// runDrill runs code as package main in a new module whose go.mod says
// `go v`, and returns what it printed to stdout.
func runDrill(t *testing.T, code []byte, v string) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module drill\n\ngo "+v+"\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "main.go"), code, 0o644))

	ctx, cancel := context.WithTimeout(t.Context(), runTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "run", ".")
	cmd.Dir = dir
	// go test puts its own GOROOT/bin first on PATH, so "go" is the toolchain
	// running this test. GOTOOLCHAIN=local stops it from switching to another
	// toolchain, GOWORK=off keeps out any go.work above the temp dir, and an
	// empty GOFLAGS keeps settings such as -mod=vendor from breaking the build.
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOWORK=off", "GOFLAGS=")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("go run under go %s: %v\n%s", v, err, stderr.String())
	}
	return stdout.String()
}

var (
	idRE = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	goRE = regexp.MustCompile(`^1\.(\d+)$`)
)

// Test_drillData checks each drill's fields.
func Test_drillData(t *testing.T) {
	latest := minor(t, LatestGo())
	ids := map[string]bool{}
	for i, d := range drills {
		assert.Regexp(t, idRE, d.ID)
		assert.False(t, ids[d.ID], "duplicate id %s", d.ID)
		ids[d.ID] = true

		assert.True(t, d.Chapter >= 1 && d.Chapter <= 13, "%s: chapter %d", d.ID, d.Chapter)
		if i > 0 {
			assert.LessOrEqual(t, drills[i-1].Chapter, d.Chapter, "%s: keep drills in chapter order", d.ID)
		}
		for field, text := range map[string]string{"Title": d.Title, "Question": d.Question, "Answer": d.Answer} {
			assert.NotEmpty(t, text, "%s: %s", d.ID, field)
			assert.Equal(t, 0, strings.Count(text, "`")%2, "%s: %s has an unpaired backquote", d.ID, field)
		}

		prev := 0
		for _, v := range d.Older {
			n := minor(t, v)
			assert.Greater(t, n, prev, "%s: list older go lines oldest first, each once", d.ID)
			assert.Less(t, n, latest, "%s: go %s is not older than the latest Go, %s", d.ID, v, LatestGo())
			prev = n
		}
	}
}

// minor returns N for a go line "1.N", and fails the test for anything else.
func minor(t *testing.T, v string) int {
	t.Helper()
	m := goRE.FindStringSubmatch(v)
	require.NotNil(t, m, "go line %q is not of the form 1.N", v)
	n, err := strconv.Atoi(m[1])
	require.NoError(t, err)
	return n
}

// Test_drillFiles checks the data and the embedded files agree: every file a
// drill needs is there, and every file there belongs to a drill.
func Test_drillFiles(t *testing.T) {
	if *update {
		t.Skip("output files are being rewritten; the embedded copies are stale until the next build")
	}
	want := map[string]bool{}
	for _, d := range drills {
		want[MainPath(d.ID)] = true
		want[OutputPath(d.ID, "", true)] = true
		for _, v := range d.Older {
			want[OutputPath(d.ID, v, false)] = true
		}
	}
	got := map[string]bool{}
	require.NoError(t, fs.WalkDir(files, "testdata", func(p string, e fs.DirEntry, err error) error {
		if err == nil && !e.IsDir() {
			got[p] = true
		}
		return err
	}))
	for p := range want {
		assert.True(t, got[p], "%s is missing; for an output file, run go test ./drills -update", p)
	}
	for p := range got {
		assert.True(t, want[p], "%s belongs to no drill in data.go", p)
	}
}

// Test_drillsFormatted checks each program is gofmt-ed, as shown on the page.
func Test_drillsFormatted(t *testing.T) {
	for _, d := range drills {
		code, err := fs.ReadFile(files, MainPath(d.ID))
		require.NoError(t, err)
		formatted, err := format.Source(code)
		if assert.NoError(t, err, d.ID) {
			assert.Equal(t, string(formatted), string(code), "%s: run gofmt -w %s", d.ID, MainPath(d.ID))
		}
	}
}

func Test_Load(t *testing.T) {
	if *update {
		t.Skip("output files are being rewritten")
	}
	ds, err := Load()
	require.NoError(t, err)
	require.Len(t, ds, len(drills))
	for _, d := range ds {
		assert.NotEmpty(t, d.Code, d.ID)
		if !assert.Len(t, d.Runs, len(d.Older)+1, d.ID) {
			continue
		}
		for i, r := range d.Runs {
			if i < len(d.Older) {
				assert.Equal(t, d.Older[i], r.Go)
				assert.False(t, r.Latest)
			} else {
				assert.Equal(t, LatestGo(), r.Go)
				assert.True(t, r.Latest)
			}
			assert.NotEmpty(t, r.Output, "%s under go %s prints nothing", d.ID, r.Go)
		}
	}
}

func Test_load_missingFile(t *testing.T) {
	fsys := fstest.MapFS{MainPath("x"): {Data: []byte("package main\n")}}
	_, err := load(fsys, []Drill{{ID: "x", Older: []string{"1.21"}}}, "1.27")
	assert.ErrorContains(t, err, OutputPath("x", "1.21", false))
	_, err = load(fsys, []Drill{{ID: "x"}}, "1.27")
	assert.ErrorContains(t, err, OutputPath("x", "", true))
	_, err = load(fsys, []Drill{{ID: "y"}}, "1.27")
	assert.ErrorContains(t, err, MainPath("y"))
}

func Test_LatestGo(t *testing.T) {
	assert.Regexp(t, goRE, LatestGo())
}
