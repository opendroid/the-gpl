package modern_test

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestFields(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"two words", "go fmt", []string{"go", "fmt"}},
		{"extra spaces", "  go  ", []string{"go"}},
		{"empty", "", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { // run one case: go test -run TestFields/empty
			if got := strings.Fields(tc.in); !slices.Equal(got, tc.want) {
				t.Errorf("Fields(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func FuzzCut(f *testing.F) {
	f.Add("key=value", "=") // seed inputs; plain go test runs these too
	f.Add("no separator", ",")
	f.Fuzz(func(t *testing.T, s, sep string) {
		before, after, found := strings.Cut(s, sep)
		if found && before+sep+after != s {
			t.Errorf("Cut(%q, %q): %q + %q does not rebuild s", s, sep, before, after)
		}
		if !found && before != s {
			t.Errorf("Cut(%q, %q) = %q, want s unchanged", s, sep, before)
		}
	})
}

func BenchmarkFields(b *testing.B) {
	s := strings.Repeat("go ", 100) // setup: runs once, outside the timing
	for b.Loop() {
		strings.Fields(s)
	}
}

func TestHelpers(t *testing.T) {
	dir := t.TempDir()          // deleted when the test ends
	t.Setenv("APP_ENV", "test") // restored when the test ends
	t.Chdir(dir)                // so is the working directory
	t.Cleanup(func() { t.Log("cleanups run last, newest first") })

	if err := os.WriteFile("out.txt", []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := t.Context().Err(); err != nil { // canceled just before cleanups
		t.Fatal(err)
	}
}

func TestTimeoutInstantly(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		ctx, cancel := context.WithTimeout(t.Context(), time.Hour)
		defer cancel()

		<-ctx.Done() // returns at once: the bubble's fake clock jumps ahead
		if got := time.Since(start); got != time.Hour {
			t.Errorf("waited %v, want 1h", got)
		}
		if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
			t.Errorf("err = %v", ctx.Err())
		}
	})
}
