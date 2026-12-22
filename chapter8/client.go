package chapter8

import (
	"io"
	"net"
)

// Client connects to the service at addr, sends it what it reads from in, and
// writes what the service sends back to out. It returns when the service
// closes the connection, so it works with the clock, echo and chat services.
//
// When in ends first, Client closes only its sending side. The service sees
// the end of input, and replies it is still sending arrive before it closes:
// after Ctrl-D the echo client prints its last echoes, then exits. Exercise 8.3.
func Client(addr string, in io.Reader, out io.Writer) error {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	go func() {
		_, _ = io.Copy(conn, in)
		if tcp, ok := conn.(*net.TCPConn); ok {
			_ = tcp.CloseWrite()
		}
	}()
	_, err = io.Copy(out, conn)
	return err
}
