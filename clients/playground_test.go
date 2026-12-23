package clients

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// localPlay returns a client whose requests go to handler.
func localPlay(t *testing.T, handler http.HandlerFunc) *playground {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return newPlayground(srv.Client(), srv.URL+"/compile")
}

// TestPlayground_run checks the request Run sends and how it reads a reply
// shaped like the Playground's /compile.
func TestPlayground_run(t *testing.T) {
	const src = "package main\n\nfunc main() { println(1) }\n"
	play := localPlay(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/compile", r.URL.Path)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Equal(t, siteUserAgent, r.Header.Get("User-Agent"))
		var req struct {
			Body    string
			WithVet bool
		}
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&req))
		assert.Equal(t, src, req.Body)
		assert.False(t, req.WithVet)
		_, _ = w.Write([]byte(`{"Errors":"","Events":[` +
			`{"Message":"0\n","Kind":"stdout","Delay":0},` +
			`{"Message":"panic: boom\n","Kind":"stderr","Delay":1000000000}],` +
			`"Status":2,"IsTest":false,"TestsFailed":0}`))
	})

	got, err := play.Run(context.Background(), src)
	require.NoError(t, err)
	assert.Equal(t, PlayResult{
		Events: []PlayEvent{
			{Message: "0\n", Kind: "stdout"},
			{Message: "panic: boom\n", Kind: "stderr", Delay: time.Second},
		},
		Status: 2,
	}, got)
	assert.Equal(t, "0\npanic: boom\n", got.Output())
}

// TestPlayground_buildErrors: a program that doesn't build is a result, not an
// error, so the reader sees what the compiler said.
func TestPlayground_buildErrors(t *testing.T) {
	play := localPlay(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"Errors":"./prog.go:3:1: syntax error\n","Events":null,"Status":0}`))
	})
	got, err := play.Run(context.Background(), "package main\n\nfunc main( {}\n")
	require.NoError(t, err)
	assert.Equal(t, "./prog.go:3:1: syntax error\n", got.Errors)
	assert.Empty(t, got.Events)
}

// TestPlayground_upstreamErrors: a reply Run can't use is an error.
func TestPlayground_upstreamErrors(t *testing.T) {
	cases := []struct {
		name    string
		handler http.HandlerFunc
		want    string
	}{
		{"status", func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}, "500"},
		{"not JSON", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("<html>"))
		}, "decoding the reply"},
		{"too long", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"Errors":"` + strings.Repeat("x", playMaxReply) + `"}`))
		}, "too long"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := localPlay(t, tc.handler).Run(context.Background(), "package main")
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}

// TestPlayground_tooLong: a program over the limit is refused before any call.
func TestPlayground_tooLong(t *testing.T) {
	called := false
	play := localPlay(t, func(w http.ResponseWriter, r *http.Request) { called = true })
	_, err := play.Run(context.Background(), strings.Repeat("x", PlayMaxBytes+playSourceOverhead+1))
	require.Error(t, err)
	assert.False(t, called)
}

// TestPlayground_deadline: the context's deadline stops a slow Playground, and
// Run reports it as the deadline, not as a transport error.
func TestPlayground_deadline(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	play := localPlay(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := play.Run(ctx, "package main")
	assert.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Less(t, time.Since(start), 2*time.Second)
}

// TestPlaySource: no go line sends the program alone; a go line adds a go.mod
// in the Playground's txtar form.
func TestPlaySource(t *testing.T) {
	assert.Equal(t, "package main\n", PlaySource("package main\n", ""))
	assert.Equal(t, "package main\n-- go.mod --\nmodule play\n\ngo 1.21\n", PlaySource("package main\n", "1.21"))
	assert.Equal(t, "package main\n-- go.mod --\nmodule play\n\ngo 1.21\n", PlaySource("package main", "1.21"),
		"a program with no final newline still ends before the file marker")
	assert.LessOrEqual(t, len(PlaySource("", "1.100")), playSourceOverhead)
}
