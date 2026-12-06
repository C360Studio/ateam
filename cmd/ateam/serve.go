package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

// newBoardHTTPServer sets the board's connection I/O deadlines (#474). They bound reads and writes on the connection,
// not how long a handler runs: a handler may start before its body has arrived, and its body read then fails at the
// read deadline. The write deadline sits above approve's 60 s forge wait.
func newBoardHTTPServer(handler http.Handler) *http.Server {
	return &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      90 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
}

// announceListen prints the address the listener actually bound and, when other hosts can reach it, a warning.
func announceListen(out, errOut io.Writer, addr net.Addr) {
	fmt.Fprintf(out, "ATeam PM Board listening on http://%s\n", addr)
	tcp, ok := addr.(*net.TCPAddr)
	if !ok || !tcp.IP.IsLoopback() {
		fmt.Fprintf(errOut, "ateam serve: warning: %s is not a loopback address; the board is reachable from other hosts\n", addr)
	}
}
