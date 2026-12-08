package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/c360studio/ateam/internal/state"
)

// spec: harness / Read-only session facts per worktree on the board
func TestStateCarriesWorktreeSessions(t *testing.T) {
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t"} {
		t.Setenv(k, v)
	}
	repo := t.TempDir()
	linked := filepath.Join(t.TempDir(), "wt")
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"commit", "-q", "--allow-empty", "-m", "init"},
		{"worktree", "add", "-q", "-b", "claude/x", linked},
	} {
		if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	srv, err := NewServer(repo)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, testBoardURL+"/api/state", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/state = %d: %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		State      *json.RawMessage `json:"state"`
		ActiveRepo string           `json:"active_repo"`
		Sessions   []struct {
			Path   string `json:"path"`
			Branch string `json:"branch"`
			Lease  struct {
				State string `json:"state"`
			} `json:"lease"`
			Prune struct {
				Owner    string `json:"owner"`
				Reason   string `json:"reason"`
				Checkout string `json:"checkout"`
				Command  string `json:"command"`
			} `json:"prune"`
		} `json:"sessions"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.State == nil || payload.ActiveRepo == "" {
		t.Fatalf("existing fields missing: state %v, active_repo %q", payload.State != nil, payload.ActiveRepo)
	}
	if len(payload.Sessions) != 2 {
		t.Fatalf("sessions = %+v, want the main tree and the linked worktree", payload.Sessions)
	}
	s := payload.Sessions[1]
	if s.Branch != "claude/x" || s.Lease.State != "none" || s.Prune.Owner != "claude" ||
		s.Prune.Reason != "no commits yet" || s.Prune.Checkout != payload.ActiveRepo ||
		s.Prune.Command != "ateam state prune --agent claude --dry-run" {
		t.Fatalf("linked worktree session = %+v", s)
	}
}

// spec: harness / Read-only session facts per worktree on the board
func TestStateSessionsKeepEveryWorktreesHandoffs(t *testing.T) {
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t"} {
		t.Setenv(k, v)
	}
	git := func(dir string, args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	writeCache := func(dir string, handoffs map[string]state.Handoff) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(dir, ".ateam"), 0o755); err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(map[string]any{"handoffs": handoffs})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(state.CacheFilePath(dir), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	type session struct {
		Path     string `json:"path"`
		Handoffs []struct {
			Key          string   `json:"key"`
			Goal         string   `json:"goal"`
			StaleReasons []string `json:"stale_reasons"`
		} `json:"handoffs"`
	}
	get := func(root string) map[string]session {
		t.Helper()
		srv, err := NewServer(root)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodGet, testBoardURL+"/api/state", nil)
		req.RemoteAddr = "127.0.0.1:12345"
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/state = %d: %s", rec.Code, rec.Body.String())
		}
		var payload struct {
			Sessions []session `json:"sessions"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		out := map[string]session{}
		for _, s := range payload.Sessions {
			rp, err := filepath.EvalSymlinks(s.Path)
			if err != nil {
				t.Fatal(err)
			}
			out[rp] = s
		}
		return out
	}
	resolved := func(p string) string {
		r, err := filepath.EvalSymlinks(p)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	goals := func(s session) []string {
		var g []string
		for _, h := range s.Handoffs {
			g = append(g, h.Key+"="+h.Goal)
		}
		return g
	}
	now := time.Now().UTC()

	repo := t.TempDir()
	git(repo, "init", "-q", "-b", "main")
	git(repo, "commit", "-q", "--allow-empty", "-m", "init")
	git(repo, "checkout", "-q", "-b", "codex/x")
	head := git(repo, "rev-parse", "HEAD")
	shared := filepath.Join(t.TempDir(), "shared")
	git(repo, "worktree", "add", "-q", "-b", "claude/y", shared)
	detA := filepath.Join(t.TempDir(), "detA")
	detB := filepath.Join(t.TempDir(), "detB")
	git(repo, "worktree", "add", "-q", "--detach", detA)
	git(repo, "worktree", "add", "-q", "--detach", detB)

	// Selected attached checkout: its own handoff is stale (checkpoint is not HEAD) and still shown, with the
	// reason. It also holds an older copy of the shared claude/y slot, whose linked worktree has a newer one.
	writeCache(repo, map[string]state.Handoff{
		"codex@codex/x":   {Goal: "selected stale goal", Agent: "codex", Branch: "codex/x", CheckpointSHA: "1111111", UpdatedAt: now.Add(-time.Hour)},
		"claude@claude/y": {Goal: "older shared copy", Agent: "claude", Branch: "claude/y", UpdatedAt: now.Add(-2 * time.Hour)},
	})
	writeCache(shared, map[string]state.Handoff{
		"claude@claude/y": {Goal: "newer shared copy", Agent: "claude", Branch: "claude/y", UpdatedAt: now.Add(-time.Minute)},
	})
	writeCache(detA, map[string]state.Handoff{"codex@HEAD": {Goal: "detached A", Agent: "codex", Branch: "HEAD", UpdatedAt: now.Add(-time.Minute)}})
	writeCache(detB, map[string]state.Handoff{"codex@HEAD": {Goal: "detached B", Agent: "codex", Branch: "HEAD", UpdatedAt: now.Add(-time.Minute)}})

	got := get(repo)
	sel := got[resolved(repo)]
	const drift = "HEAD drifted from 1111111 -> "
	if len(sel.Handoffs) != 1 || sel.Handoffs[0].Goal != "selected stale goal" || len(sel.Handoffs[0].StaleReasons) != 1 ||
		!strings.HasPrefix(sel.Handoffs[0].StaleReasons[0], drift) || len(sel.Handoffs[0].StaleReasons[0]) < len(drift)+7 ||
		!strings.HasPrefix(head, strings.TrimPrefix(sel.Handoffs[0].StaleReasons[0], drift)) {
		t.Errorf("selected stale handoff = %+v, want its goal and the drift reason to %s", sel.Handoffs, head)
	}
	if g := goals(got[resolved(shared)]); len(g) != 1 || g[0] != "claude@claude/y=newer shared copy" {
		t.Errorf("shared slot = %v, want the linked worktree's newer copy", g)
	}

	// Two detached worktrees each hold codex@HEAD: selecting A shows A's slot on A and B's own slot on B.
	got = get(detA)
	if g := goals(got[resolved(detA)]); len(g) != 1 || g[0] != "codex@HEAD=detached A" {
		t.Errorf("selected detached A = %v", g)
	}
	if g := goals(got[resolved(detB)]); len(g) != 1 || g[0] != "codex@HEAD=detached B" {
		t.Errorf("linked detached B = %v, want its own codex@HEAD slot", g)
	}
}
