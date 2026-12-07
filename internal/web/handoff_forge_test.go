package web

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/c360studio/ateam/internal/state"
)

// forgeHandoffRepo is a GitHub-remote repository on claude/pr-7 with a fake gh: PR #7 is open at the branch head
// unless FAKE_NO_PR is set, `gh pr comment` succeeds unless FAKE_COMMENT_FAIL or FAKE_COMMENT_SLEEP is set, and
// status writes fail unless FAKE_STATUS_OK is set. It returns the root, the head and the gh call log.
func forgeHandoffRepo(t *testing.T) (root, head, log string) {
	t.Helper()
	oldRead := state.HandoffCommentReadTimeout
	state.HandoffCommentReadTimeout = time.Minute
	t.Cleanup(func() { state.HandoffCommentReadTimeout = oldRead })
	for _, k := range []string{"ATEAM_FORGE", "GITEA_URL", "ATEAM_COMMIT_STATUSES", "FAKE_COMMENT_SLEEP", "FAKE_COMMENT_FAIL", "FAKE_NO_PR", "FAKE_STATUS_OK", "GH_TOKEN", "ATEAM_TOKEN_READ", "ATEAM_TOKEN_WRITE",
		"ATEAM_AGENT", "ATEAM_SESSION_ID", "CLAUDE_SESSION_ID", "CLAUDE_CODE_SESSION_ID", "CODEX_SESSION_ID", "GEMINI_SESSION_ID", "ANTIGRAVITY_CONVERSATION_ID", "HC_TERMINAL_ID", "HERDR_ENV", "HERDR_PANE_ID"} {
		t.Setenv(k, "")
	}
	root = t.TempDir()
	git := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "-b", "main")
	git("remote", "add", "origin", "https://github.com/o/r.git")
	git("commit", "-q", "--allow-empty", "-m", "init")
	git("update-ref", "refs/remotes/origin/main", "main")
	git("checkout", "-q", "-b", "claude/pr-7")
	git("commit", "-q", "--allow-empty", "-m", "work")
	head = git("rev-parse", "HEAD")

	bin := t.TempDir()
	log = filepath.Join(bin, "calls")
	script := "#!/bin/sh\n" +
		"{ for a in \"$@\"; do printf '%s|' \"$a\"; done; printf '\\n'; } >> '" + log + "'\n" +
		"case \"$*\" in\n" +
		"'pr comment'*) [ -n \"$FAKE_COMMENT_SLEEP\" ] && exec sleep \"$FAKE_COMMENT_SLEEP\"; [ -n \"$FAKE_COMMENT_FAIL\" ] && { echo 'HTTP 403' >&2; exit 1; }; echo 'https://github.com/o/r/pull/7#issuecomment-42';;\n" +
		"'pr list --head claude/pr-7 --state open'*) if [ -n \"$FAKE_NO_PR\" ]; then printf '[]'; else printf '%s' '[{\"number\":7,\"headRefOid\":\"" + head + "\",\"url\":\"https://github.com/o/r/pull/7\"}]'; fi;;\n" +
		"'pr view 7 --json comments'*) printf '%s' '[]';;\n" +
		"'api -X POST '*) [ -n \"$FAKE_STATUS_OK\" ] && { printf '{}'; exit 0; }; echo 'denied' >&2; exit 1;;\n" +
		"'api repos/'*) printf '%s' '{\"statuses\":[]}';;\n" +
		"*) printf '[]';;\nesac\n"
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return root, head, log
}

type handoffResult struct {
	Goal           string `json:"goal"`
	PRComment      string `json:"pr_comment"`
	CommitStatuses string `json:"commit_statuses"`
}

func forgeHandoff(t *testing.T, root, query, body string) (int, handoffResult, string) {
	t.Helper()
	srv, err := NewServer(root)
	if err != nil {
		t.Fatal(err)
	}
	rec := postHandoff(t, srv.Handler(), query, body)
	var res handoffResult
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	return rec.Code, res, rec.Body.String()
}

func ghCalls(t *testing.T, log string) string {
	t.Helper()
	data, err := os.ReadFile(log)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(data)
}

// spec: harness / Durable shared state and five-field handoff
func TestHandoffEndpointForgeEffects(t *testing.T) {
	const body = `{"goal":"g","agent":"claude","session_id":"S"}`

	t.Run("posted, statuses written", func(t *testing.T) {
		root, head, log := forgeHandoffRepo(t)
		t.Setenv("FAKE_STATUS_OK", "1")
		code, res, raw := forgeHandoff(t, root, "", body)
		if code != http.StatusOK || res.Goal != "g" || res.PRComment != "posted" || !strings.HasPrefix(res.CommitStatuses, "posted ") || !strings.HasSuffix(res.CommitStatuses, ", errors 0") {
			t.Fatalf("handoff = %d %s; want 200, posted, statuses with no errors", code, raw)
		}
		calls := ghCalls(t, log)
		if !strings.Contains(calls, "pr|comment|7|") || !strings.Contains(calls, "api|-X|POST|repos/o/r/statuses/"+head) {
			t.Fatalf("gh calls lack the comment or the status write on %s:\n%s", head, calls)
		}
		if st, _ := state.Load(root); st.Handoffs["claude@claude/pr-7"] == nil || st.Handoffs["claude@claude/pr-7"].Goal != "g" {
			t.Fatalf("handoff not saved: %+v", st.Handoffs)
		}
	})

	t.Run("a status error is reported, not a failure", func(t *testing.T) {
		root, head, _ := forgeHandoffRepo(t)
		code, res, raw := forgeHandoff(t, root, "", body)
		want := "error (ateam/handoff on " + head[:7] + ": gh exit 1; posted 0, unchanged 0, errors 1)"
		if code != http.StatusOK || res.PRComment != "posted" || res.CommitStatuses != want {
			t.Fatalf("handoff = %d %s; want 200, posted, commit_statuses %q", code, raw, want)
		}
	})

	for _, tc := range []struct {
		name, env, want string
	}{
		{"no open PR", "FAKE_NO_PR", "skipped (no open PR for branch)"},
		{"a failed post", "FAKE_COMMENT_FAIL", "skipped (gh pr comment 7: exit status 1 (HTTP 403))"},
	} {
		t.Run(tc.name+" writes no status", func(t *testing.T) {
			root, _, log := forgeHandoffRepo(t)
			t.Setenv(tc.env, "1")
			code, res, raw := forgeHandoff(t, root, "", body)
			if code != http.StatusOK || res.PRComment != tc.want || res.CommitStatuses != "" {
				t.Fatalf("handoff = %d %s; want 200, pr_comment %q, no statuses", code, raw, tc.want)
			}
			if calls := ghCalls(t, log); strings.Contains(calls, "api|-X|POST") {
				t.Fatalf("%s wrote a commit status:\n%s", tc.name, calls)
			}
		})
	}

	t.Run("an uncertain post writes no status", func(t *testing.T) {
		root, _, log := forgeHandoffRepo(t)
		t.Setenv("FAKE_COMMENT_SLEEP", "10")
		code, res, raw := forgeHandoff(t, root, "", body)
		if code != http.StatusOK || res.PRComment != "uncertain (gh pr comment 7 timed out: outcome unknown)" || res.CommitStatuses != "" {
			t.Fatalf("handoff = %d %s; want 200 and an uncertain post", code, raw)
		}
		if calls := ghCalls(t, log); strings.Contains(calls, "api|-X|POST") {
			t.Fatalf("an uncertain post wrote a commit status:\n%s", calls)
		}
	})

	t.Run("a refused save posts nothing", func(t *testing.T) {
		root, _, log := forgeHandoffRepo(t)
		if code, _, raw := forgeHandoff(t, root, "", body); code != http.StatusOK {
			t.Fatalf("first handoff = %d %s", code, raw)
		}
		if err := os.Remove(log); err != nil {
			t.Fatal(err)
		}
		code, _, raw := forgeHandoff(t, root, "", `{"goal":"other","agent":"claude","session_id":"T"}`)
		if code != http.StatusConflict {
			t.Fatalf("handoff into a held slot = %d %s, want 409", code, raw)
		}
		if calls := ghCalls(t, log); strings.Contains(calls, "pr|comment|") || strings.Contains(calls, "api|-X|POST") {
			t.Fatalf("a refused handoff called the forge:\n%s", calls)
		}
	})

	t.Run("a failed lease release posts nothing", func(t *testing.T) {
		root, _, log := forgeHandoffRepo(t)
		if _, err := state.WriteWriterLease(root, "claude", "S"); err != nil {
			t.Fatal(err)
		}
		// After the release is decided, turn the lease file into a non-empty directory so its removal fails.
		old := state.AfterLeaseDecision
		state.AfterLeaseDecision = func() {
			p := state.WriterLeasePath(root)
			_ = os.Remove(p)
			_ = os.MkdirAll(filepath.Join(p, "x"), 0o755)
		}
		t.Cleanup(func() { state.AfterLeaseDecision = old })
		code, _, raw := forgeHandoff(t, root, "", body)
		if code != http.StatusInternalServerError || !strings.Contains(raw, "handoff saved; writer lease not released") {
			t.Fatalf("handoff = %d %s; want 500 naming the saved handoff", code, raw)
		}
		if calls := ghCalls(t, log); strings.Contains(calls, "pr|comment|") || strings.Contains(calls, "api|-X|POST") {
			t.Fatalf("a failed lease release called the forge:\n%s", calls)
		}
	})
}
