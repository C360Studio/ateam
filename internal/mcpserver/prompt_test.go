package mcpserver

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// spec: openspec/specs/harness/spec.md#Requirement: Two-tool MCP context budget
func TestPromptGetServesOnlyListedNames(t *testing.T) {
	root := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(".agents/skills/pickup/SKILL.md", "pickup skill")
	// Each file below is what an unchecked name would read, so a refusal shows the check, not a missing file.
	write("README/SKILL.md", "outside the skills folder")      // name "../../README"
	write(".agents/skills/SKILL.md", "the skills folder root") // name ""
	write(".agents/skills/nope/SKILL.md", "an unlisted skill") // name "nope"

	get := func(name string) rpcResponse {
		params, _ := json.Marshal(map[string]string{"name": name})
		return handleRPC(context.Background(), root, rpcRequest{JSONRPC: "2.0", ID: 1, Method: "prompts/get", Params: params}, nil, "abc1234")
	}
	for _, name := range []string{"../../README", "", "nope"} {
		resp := get(name)
		if resp.Error == nil || resp.Error.Code != -32602 || !strings.Contains(resp.Error.Message, "unknown prompt") {
			t.Fatalf("prompts/get %q = %+v, want error -32602 unknown prompt", name, resp)
		}
	}
	resp := get("pickup")
	data, _ := json.Marshal(resp.Result)
	if resp.Error != nil || !strings.Contains(string(data), "pickup skill") {
		t.Fatalf("prompts/get pickup = %+v, want the pickup skill text", resp)
	}
}
