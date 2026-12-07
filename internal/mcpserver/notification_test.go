package mcpserver

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// spec: harness / Two-tool MCP context budget
func TestServeAnswersNoRequestWithoutID(t *testing.T) {
	// JSON-RPC 2.0: a request without an id is a notification and gets no response, whatever its method.
	input := `{"jsonrpc":"2.0","method":"tools/list"}` + "\n" +
		`{"jsonrpc":"2.0","method":"ping"}` + "\n" +
		`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n" +
		`{"jsonrpc":"2.0","id":7,"method":"ping"}` + "\n"
	var out bytes.Buffer
	if err := Serve(context.Background(), t.TempDir(), strings.NewReader(input), &out); err != nil {
		t.Fatalf("Serve: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 1 || !strings.Contains(lines[0], `"id":7`) {
		t.Fatalf("responses = %q; want exactly one, for id 7", lines)
	}
}
