package chapter8

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// listen serves handle on a free local port and returns the address.
func listen(t *testing.T, handle func(net.Conn)) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go handle(c)
		}
	}()
	return l.Addr().String()
}

// runClient runs Client with in and returns what it wrote. It fails the test
// if Client has not returned within five seconds: before #120 it never did.
func runClient(t *testing.T, addr string, in io.Reader) string {
	t.Helper()
	var out bytes.Buffer
	done := make(chan error, 1)
	go func() { done <- Client(addr, in, &out) }()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("Client did not return after the service closed the connection")
	}
	return out.String()
}

// openInput returns a reader that blocks until the test ends, like a terminal
// nobody types in.
func openInput(t *testing.T) io.Reader {
	r, w := io.Pipe()
	t.Cleanup(func() { _ = w.Close() })
	return r
}

// TestClient_serviceCloses checks Client returns when the service closes the
// connection, while its own input is still open: the clock client's case.
//
//	go test -run TestClient -v ./chapter8
func TestClient_serviceCloses(t *testing.T) {
	addr := listen(t, func(c net.Conn) {
		_, _ = io.WriteString(c, "10:00:00\n10:00:01\n")
		_ = c.Close()
	})
	assert.Equal(t, "10:00:00\n10:00:01\n", runClient(t, addr, openInput(t)))
}

// TestClient_echo checks Exercises 8.3 and 8.4 together: when the client's
// input ends, it closes its sending side, and the echo service sends every
// echo still running before it closes.
func TestClient_echo(t *testing.T) {
	addr := listen(t, func(c net.Conn) { reverbHandler(c, 10*time.Millisecond) })
	out := runClient(t, addr, strings.NewReader("Hello\nGo\n"))
	// Each line echoes in its own goroutine, so the two lines interleave.
	assert.ElementsMatch(t,
		[]string{"\tHELLO", "\tHello", "\thello", "\tGO", "\tGo", "\tgo"},
		strings.Split(strings.TrimSuffix(out, "\n"), "\n"))
}

var startBroadcast sync.Once

// TestClient_chat runs Client against the chat service. A second connection
// watches the room: it sees the client enter, speak and leave.
func TestClient_chat(t *testing.T) {
	startBroadcast.Do(func() { go broadcast() })
	addr := listen(t, chatHandler)

	watcher, err := net.Dial("tcp", addr)
	require.NoError(t, err)
	defer func() { _ = watcher.Close() }()
	require.NoError(t, watcher.SetReadDeadline(time.Now().Add(5*time.Second)))
	lines := bufio.NewScanner(watcher)
	next := func() string {
		t.Helper()
		require.True(t, lines.Scan(), "watcher: %v", lines.Err())
		return lines.Text()
	}
	me := watcher.LocalAddr().String()
	assert.Equal(t, "Welcome "+me+".", next())
	// The watcher's own message comes back only once it has joined the room.
	_, err = fmt.Fprintln(watcher, "ping")
	require.NoError(t, err)
	assert.Equal(t, me+": ping", next())

	out := runClient(t, addr, strings.NewReader("hi\n"))

	entered := regexp.MustCompile(`^(\S+) entered chat\.$`).FindStringSubmatch(next())
	require.Len(t, entered, 2)
	who := entered[1]
	assert.Equal(t, who+": hi", next())
	assert.Equal(t, who+" has left the chat.", next())
	// The client's own message reaches it before the service closes the connection.
	assert.Equal(t, "Welcome "+who+".\n"+who+": hi\n", out)
}
