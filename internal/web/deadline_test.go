package web

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/c360studio/ateam/internal/state"
)

// spec: openspec/specs/harness/spec.md#Requirement: Constant-time forge webhook verification and rate limiting
func TestStalledBodyReadReturnsWithoutChange(t *testing.T) {
	dir := t.TempDir()
	srv, err := NewServer(dir)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ts := httptest.NewUnstartedServer(srv.Handler())
	ts.Config.ReadTimeout = 300 * time.Millisecond // shortened stand-in for the 30 s board deadline
	ts.Start()
	defer ts.Close()

	conn, err := net.Dial("tcp", ts.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	part := `{"id":"ATEAM-7","title":"half`
	// Headers promise 200 bytes; only part of the body arrives, then the client stalls.
	fmt.Fprintf(conn, "POST /api/cards HTTP/1.1\r\nHost: %s\r\nContent-Type: application/json\r\nContent-Length: 200\r\n\r\n%s",
		testBoardHost, part)

	start := time.Now()
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	elapsed := time.Since(start)
	if elapsed > 3*time.Second {
		t.Fatalf("stalled body read took %v, want it bounded by the shortened read deadline", elapsed)
	}
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusRequestEntityTooLarge || resp.StatusCode == http.StatusOK {
			t.Fatalf("stalled body answered %d, want neither 413 nor 200", resp.StatusCode)
		}
	} else if !strings.Contains(err.Error(), "EOF") && !strings.Contains(err.Error(), "reset") {
		t.Fatalf("reading the response: %v", err)
	}
	st, err := state.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Cards) != 0 {
		t.Fatalf("a stalled body wrote %d cards", len(st.Cards))
	}
}
