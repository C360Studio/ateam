package mcpserver

import (
	"context"
	"io"
	"net/http"
	"os"
	"os/exec"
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

// The MCP actions that send a token work the forge out again, as the CLI does (PR #824 review round 1).
//
// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
func TestMCPActionsIgnoreTheCachedForge(t *testing.T) {
	const gitea, github = "https://gitea.example.test/o/r.git", "https://github.com/o/r.git"
	for _, tc := range []struct {
		name, cached, origin, forge string
		wantGitea, wantGitHub       bool
	}{
		{"github chosen, origin still the gitea", gitea, gitea, "github", false, false},
		{"github chosen, origin moved to github.com", gitea, github, "github", false, true},
		{"gitea chosen, origin moved to the gitea", github, gitea, "gitea", true, false},
	} {
		for _, args := range []string{`{"action":"sync"}`, `{"action":"pickup"}`, `{"action":"handoff","goal":"g"}`} {
			t.Run(args+"/"+tc.name, func(t *testing.T) {
				root, _, ghLog := mcpStatusRepo(t)
				sent := &sentHosts{}
				original := http.DefaultTransport
				http.DefaultTransport = sent
				t.Cleanup(func() { http.DefaultTransport = original })
				if out, err := exec.Command("git", "-C", root, "remote", "set-url", "origin", tc.cached).CombinedOutput(); err != nil {
					t.Fatalf("git remote set-url: %v: %s", err, out)
				}
				if _, err := state.Refresh(context.Background(), root, false); err != nil {
					t.Fatal(err)
				}
				if out, err := exec.Command("git", "-C", root, "remote", "set-url", "origin", tc.origin).CombinedOutput(); err != nil {
					t.Fatalf("git remote set-url: %v: %s", err, out)
				}
				t.Setenv("ATEAM_FORGE", tc.forge)
				callState(t, root, args)
				ghCalls, err := os.ReadFile(ghLog)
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
