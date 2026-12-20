package usage

import (
	"context"
	"testing"
)

// spec: harness / Subscription usage readings
func TestReadAllListsThreeHostsInOrder(t *testing.T) {
	t.Setenv("PATH", t.TempDir())       // no agy
	t.Setenv("CODEX_HOME", t.TempDir()) // no Codex logs
	isolateHome(t)                      // no status line cache
	rep := NewReader().Read(context.Background())
	want := []string{"claude", "codex", "antigravity"}
	if len(rep.Hosts) != len(want) {
		t.Fatalf("hosts = %+v", rep.Hosts)
	}
	for i, h := range rep.Hosts {
		if h.Host != want[i] || h.Status != StatusUnknown || h.Reason == "" || h.ReadAt != nil || h.Windows != nil {
			t.Fatalf("host %d = %+v, want %s unknown with a reason and no reading", i, h, want[i])
		}
	}
}
