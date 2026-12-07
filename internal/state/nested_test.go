package state

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// spec: harness / Durable shared state and five-field handoff
func TestNestedStateNotice(t *testing.T) {
	root := t.TempDir()
	api := filepath.Join(root, "services", "api")
	services := filepath.Join(root, "services")
	write := func(dir, body string) string {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(dir, ".ateam"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(CacheFilePath(dir), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return body
	}
	// Two slots, one on a branch nothing else names: every slot is shown, none filtered.
	apiBody := write(api, `{"handoffs":{"claude@feat":{"goal":"api work","agent":"claude","branch":"feat","updated_at":"2026-01-01T00:00:00Z"},"codex@main":{"goal":"older api work","agent":"codex","branch":"main","updated_at":"2026-01-01T00:00:00Z"}}}`)
	write(services, `{"handoffs":`) // malformed
	write(root, `{"handoffs":{"claude@main":{"goal":"root work","agent":"claude","branch":"main"}}}`)

	got := NestedStateNotice(api, root)
	for _, want := range []string{
		"Nested state (no longer read since #621): " + filepath.Join(api, ".ateam") + "\n",
		"    handoff: api work (claude@feat, ",
		"    handoff: older api work (codex@main, ",
		"Nested state (no longer read since #621): " + filepath.Join(services, ".ateam") + "\n",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("notice from services/api lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "root work") || strings.Count(got, "Nested state") != 2 {
		t.Fatalf("notice names the root's own state or a wrong count:\n%s", got)
	}
	// The malformed ancestor shows its path alone: exactly two handoff lines in all, both from services/api.
	if n := strings.Count(got, "    handoff: "); n != 2 {
		t.Fatalf("handoff lines = %d, want 2:\n%s", n, got)
	}
	if after, _ := os.ReadFile(CacheFilePath(api)); string(after) != apiBody {
		t.Fatal("the notice changed the nested state file")
	}
	if entries, _ := os.ReadDir(filepath.Join(api, ".ateam")); len(entries) != 1 {
		t.Fatalf("nested .ateam holds %d entries after the notice, want only state.json", len(entries))
	}

	// From the root, or outside it, there is no notice.
	for _, cwd := range []string{root, t.TempDir()} {
		if got := NestedStateNotice(cwd, root); got != "" {
			t.Fatalf("notice from %s = %q, want none", cwd, got)
		}
	}
}
