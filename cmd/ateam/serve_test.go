package main

import (
	"bytes"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

// spec: openspec/specs/harness/spec.md#Requirement: Constant-time forge webhook verification and rate limiting
func TestBoardHTTPServerDeadlines(t *testing.T) {
	srv := newBoardHTTPServer(http.NotFoundHandler())
	if srv.ReadTimeout != 30*time.Second || srv.WriteTimeout != 90*time.Second || srv.IdleTimeout != 120*time.Second {
		t.Fatalf("deadlines read=%v write=%v idle=%v, want 30s 90s 120s", srv.ReadTimeout, srv.WriteTimeout, srv.IdleTimeout)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Constant-time forge webhook verification and rate limiting
func TestAnnounceListenPrintsBoundAddress(t *testing.T) {
	for _, tc := range []struct {
		addr     string
		wantWarn bool
	}{
		{"127.0.0.1:0", false},
		{":0", true}, // binds every interface, as `--addr :8420` does
	} {
		ln, err := net.Listen("tcp", tc.addr)
		if err != nil {
			t.Fatalf("listen %s: %v", tc.addr, err)
		}
		var out, errOut bytes.Buffer
		announceListen(&out, &errOut, ln.Addr())
		bound := ln.Addr().String()
		_ = ln.Close()
		if !strings.Contains(out.String(), "http://"+bound) {
			t.Fatalf("%s: printed %q, want the bound address %s", tc.addr, out.String(), bound)
		}
		if tc.addr == ":0" && strings.Contains(out.String(), "127.0.0.1") {
			t.Fatalf("%s: printed loopback %q for a listener on every interface", tc.addr, out.String())
		}
		warned := strings.Contains(errOut.String(), "not a loopback address") && strings.Contains(errOut.String(), bound)
		if warned != tc.wantWarn {
			t.Fatalf("%s: warning %q, want warning=%v", tc.addr, errOut.String(), tc.wantWarn)
		}
	}
}
