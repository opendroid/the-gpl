package chapter8

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

// ReverbServer responds back on echo server:
func ReverbServer(port int) {
	address := fmt.Sprintf("localhost:%d", port)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		fmt.Printf("err in reverb port %v", err)
		return
	}

	// listener is available
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Printf("connection aborted: %v", err)
			continue
		}
		go reverbHandler(conn, ReverbDelay*time.Second)
	}
}

// reverbHandler echoes each line it reads from c, each in its own goroutine,
// delay apart. When c's input ends, it waits for the echoes still running
// before it closes c, so the client gets every one. Exercise 8.4.
func reverbHandler(c net.Conn, delay time.Duration) {
	defer func() {
		_ = c.Close()
		fmt.Printf("\nClosing reverb connection %s\n", c.LocalAddr())
	}() // Close connection when done
	fmt.Println("Starting reverb service connection.")
	var echoes sync.WaitGroup
	input := bufio.NewScanner(c)
	for input.Scan() {
		line := input.Text()
		echoes.Go(func() { reverb(c, line, delay) })
	}
	if err := input.Err(); err != nil {
		fmt.Printf("reverb input error: %v\n", err)
	}
	echoes.Wait()
}

// reverb back a string as on a connection
//
//	HELLO >> Hello >> hello
func reverb(c net.Conn, s string, delay time.Duration) {
	_, _ = fmt.Fprintf(c, "\t%s\n", strings.ToUpper(s))
	time.Sleep(delay)
	if len(s) > 1 {
		_, _ = fmt.Fprintf(c, "\t%s%s\n", strings.ToUpper(s[0:1]), strings.ToLower(s[1:]))
	}
	time.Sleep(delay)
	_, _ = fmt.Fprintf(c, "\t%s\n", strings.ToLower(s))
}
