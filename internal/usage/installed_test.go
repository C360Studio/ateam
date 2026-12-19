package usage

import (
	"os"
	"path/filepath"
	"testing"
)

// spec: harness / Usage command
func TestNotInstalled(t *testing.T) {
	// Each service's command and folder, written out from the spec scenario.
	for _, svc := range []struct{ host, command, folder, moveVar string }{
		{"claude", "claude", ".claude", "CLAUDE_CONFIG_DIR"},
		{"codex", "codex", ".codex", "CODEX_HOME"},
		{"antigravity", "agy", ".gemini/antigravity-cli", ""},
	} {
		for _, tc := range []struct {
			name                           string
			command, folder, moved, noHome bool
			status                         string
			want                           bool
		}{
			{name: "no sign", status: StatusUnknown, want: true},
			{name: "command", command: true, status: StatusUnknown},
			{name: "folder", folder: true, status: StatusUnknown},
			{name: "reading", status: StatusOK},
			{name: "moved folder", moved: true, status: StatusUnknown},
			{name: "home unknown", noHome: true, status: StatusUnknown},
		} {
			if tc.moved && svc.moveVar == "" {
				continue
			}
			t.Run(svc.host+"/"+tc.name, func(t *testing.T) {
				home, bin := t.TempDir(), t.TempDir()
				t.Setenv("HOME", home)
				t.Setenv("PATH", bin)
				t.Setenv("CLAUDE_CONFIG_DIR", "")
				t.Setenv("CODEX_HOME", "")
				if tc.command {
					if err := os.WriteFile(filepath.Join(bin, svc.command), []byte("#!/bin/sh\n"), 0o755); err != nil {
						t.Fatal(err)
					}
				}
				if tc.folder {
					if err := os.MkdirAll(filepath.Join(home, svc.folder), 0o755); err != nil {
						t.Fatal(err)
					}
				}
				if tc.moved {
					t.Setenv(svc.moveVar, t.TempDir())
				}
				if tc.noHome {
					t.Setenv("HOME", "")
				}
				if got := notInstalled(Host{Host: svc.host, Status: tc.status}); got != tc.want {
					t.Errorf("notInstalled = %v, want %v", got, tc.want)
				}
			})
		}
	}

	// A folder that cannot be checked may exist: a home that is a file makes the check fail with ENOTDIR.
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", file)
	t.Setenv("PATH", t.TempDir())
	t.Setenv("CODEX_HOME", "")
	if notInstalled(Host{Host: "codex", Status: StatusUnknown}) {
		t.Error("a folder that cannot be checked counts as not installed")
	}

	// A folder moved to a place that does not exist is gone, whatever the default place holds.
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CODEX_HOME", filepath.Join(home, "gone"))
	if err := os.Mkdir(filepath.Join(home, ".codex"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !notInstalled(Host{Host: "codex", Status: StatusUnknown}) {
		t.Error("CODEX_HOME naming a missing folder still counts ~/.codex")
	}
}
