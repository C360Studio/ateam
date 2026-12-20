package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/c360studio/ateam/internal/state"
)

// sentHosts answers every request with an empty list and records its host, so nothing leaves the test.
type sentHosts struct {
	mu    sync.Mutex
	hosts map[string]bool
}

func (s *sentHosts) RoundTrip(r *http.Request) (*http.Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.hosts == nil {
		s.hosts = map[string]bool{}
	}
	s.hosts[r.URL.Host] = true
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("[]")), Request: r}, nil
}

// Every command that sends a token with the forge from the state cache works it out again first, so a cache written
// before ATEAM_FORGE was set sends nothing to the forge it holds (PR #824 review round 1).
//
// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
func TestCommandsIgnoreTheCachedForge(t *testing.T) {
	commands := map[string]func(f statusFixture){
		"sync":    func(f statusFixture) { runState(f.wt, []string{"sync"}) },
		"pickup":  func(f statusFixture) { runState(f.wt, []string{"pickup"}) },
		"board":   func(f statusFixture) { runState(f.wt, []string{"board"}) },
		"handoff": func(f statusFixture) { runState(f.wt, []string{"handoff", "--goal", "g"}) },
		"notify": func(f statusFixture) {
			record := filepath.Join(f.wt, "record.md")
			writeLaunchFile(t, f.wt, "record.md", "reviewed-by: codex (gpt-6-astra, xhigh)\nReviewed at "+f.head[:7]+"\nVerdict: APPROVE\n")
			reviewNotify(context.Background(), f.wt, []string{"--record", record, "--return-to", "impl-1", "7"}, envOf(nil), &bytes.Buffer{}, (&recorder{}).run)
		},
	}
	const gitea, github = "https://gitea.example.test/o/r.git", "https://github.com/o/r.git"
	for _, tc := range []struct {
		name, cached, origin, forge string
		wantGitea, wantGitHub       bool
	}{
		{"github chosen, origin still the gitea", gitea, gitea, "github", false, false},
		{"github chosen, origin moved to github.com", gitea, github, "github", false, true},
		{"gitea chosen, origin moved to the gitea", github, gitea, "gitea", true, false},
	} {
		for name, run := range commands {
			t.Run(name+"/"+tc.name, func(t *testing.T) {
				f := newStatusFixture(t, `{"statuses":[]}`)
				sent := &sentHosts{}
				original := http.DefaultTransport
				http.DefaultTransport = sent
				t.Cleanup(func() { http.DefaultTransport = original })
				gitRun(t, f.wt, "remote", "set-url", "origin", tc.cached)
				if _, err := state.Refresh(context.Background(), f.wt, false); err != nil {
					t.Fatal(err)
				}
				gitRun(t, f.wt, "remote", "set-url", "origin", tc.origin)
				t.Setenv("ATEAM_FORGE", tc.forge)
				captureStderr(t, func() int { run(f); return 0 })
				ghCalls, err := os.ReadFile(f.log)
				if err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
				if got := len(sent.hosts) > 0; got != tc.wantGitea || (len(ghCalls) > 0) != tc.wantGitHub {
					t.Errorf("gitea hosts %v, gh calls %q; want gitea %v, github %v", sent.hosts, ghCalls, tc.wantGitea, tc.wantGitHub)
				}
			})
		}
	}
}
