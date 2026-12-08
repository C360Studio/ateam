//go:build unix

package usage

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeAgy puts an executable agy running script on an otherwise empty PATH.
func fakeAgy(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if script != "" {
		if err := os.WriteFile(filepath.Join(dir, "agy"), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
}

// spec: harness / Subscription usage readings
func TestReadAntigravityRunsAgy(t *testing.T) {
	fixture, err := filepath.Abs("testdata/agy-usage.json")
	if err != nil {
		t.Fatal(err)
	}
	readAt := time.Date(2026, 12, 8, 22, 18, 0, 0, time.UTC)
	cases := []struct {
		name, script, reason string
		timeout              time.Duration
	}{
		{"recorded output", `[ "$1 $2" = "usage --json" ] || exit 9; exec /bin/cat '` + fixture + `'`, "", 5 * time.Second},
		{"not installed", "", "agy usage failed", 5 * time.Second},
		{"non-zero exit", "echo '{}'; exit 3", "agy usage failed", 5 * time.Second},
		{"not JSON", "echo 'please log in'", "unparseable agy usage output", 5 * time.Second},
		{"hangs", "exec /bin/sleep 5", "did not finish within 200ms", 200 * time.Millisecond},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fakeAgy(t, tc.script)
			r := NewReader()
			r.now = func() time.Time { return readAt }
			r.agyTimeout = tc.timeout
			start := time.Now()
			h := r.readAntigravity(context.Background())
			if elapsed := time.Since(start); elapsed > 3*time.Second {
				t.Fatalf("readAntigravity took %s", elapsed)
			}
			if h.Host != "antigravity" || h.Source != "agy usage --json" || h.Stability != "documented" {
				t.Fatalf("host labels = %+v", h)
			}
			if tc.reason == "" {
				if h.Status != StatusOK || h.ReadAt == nil || !h.ReadAt.Equal(readAt) || len(h.Windows) != 4 {
					t.Fatalf("want ok with 4 windows read at %v, got %+v", readAt, h)
				}
				return
			}
			if h.Status != StatusUnknown || !strings.Contains(h.Reason, tc.reason) {
				t.Fatalf("want unknown with %q, got %+v", tc.reason, h)
			}
			if h.ReadAt != nil || h.Windows != nil {
				t.Fatalf("unknown host carries a reading: %+v", h)
			}
		})
	}
}
