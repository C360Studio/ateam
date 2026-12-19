package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/c360studio/ateam/internal/state"
)

// callState sends one ateam_state call per argument object and returns each result's text and isError.
func callState(t *testing.T, dir string, calls ...string) ([]string, []bool) {
	t.Helper()
	var lines []string
	for i, args := range calls {
		lines = append(lines, fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":"ateam_state","arguments":%s}}`, i+1, args))
	}
	var out bytes.Buffer
	if err := Serve(context.Background(), dir, strings.NewReader(strings.Join(lines, "\n")+"\n"), &out); err != nil {
		t.Fatalf("Serve: %v", err)
	}
	var texts []string
	var errs []bool
	dec := json.NewDecoder(&out)
	for range calls {
		var resp struct {
			Result struct {
				Content []struct {
					Text string `json:"text"`
				} `json:"content"`
				IsError bool `json:"isError"`
			} `json:"result"`
		}
		if err := dec.Decode(&resp); err != nil {
			t.Fatalf("decode response: %v\n%s", err, out.String())
		}
		if len(resp.Result.Content) != 1 {
			t.Fatalf("want one content item, got %+v", resp.Result)
		}
		texts = append(texts, resp.Result.Content[0].Text)
		errs = append(errs, resp.Result.IsError)
	}
	return texts, errs
}

// spec: harness / Prefix-clean coordinator invocations
func TestMCPNextAndQueueCheckMatchCLI(t *testing.T) {
	gh := state.ForgeConfig{Provider: state.ForgeGitHub, Owner: "o", Repo: "r"}
	dir := t.TempDir()
	st := &state.State{
		Mode:             state.ModeOn,
		Forge:            gh,
		Forges:           []state.ForgeConfig{gh},
		ForgesConfigured: true,
		ForgeSyncedAt:    map[state.ForgeProvider]time.Time{state.ForgeGitHub: time.Now()},
		BoardSyncedAt:    time.Now(),
		Cards: []state.BoardCard{
			{ID: "GH-4", Number: 4, Type: "issue", Forge: "github", Column: "todo", Title: "issue 4", Milestone: "v1 a", MilestoneDescription: "Order: #4"},
			{ID: "GH-5", Number: 5, Type: "issue", Forge: "github", Column: "todo", Title: "issue 5", Milestone: "v1 b", MilestoneDescription: "Order: #5"},
		},
	}
	st.SetForgeMilestones(state.ForgeGitHub, []state.MilestoneCount{{Title: "v1 a", ClosedIssues: 3}, {Title: "v1 b"}}, nil)
	if err := state.Save(dir, st); err != nil {
		t.Fatal(err)
	}
	texts, errs := callState(t, dir,
		`{"action":"next","milestone":"v1 a"}`,
		`{"action":"next","milestone":"nope"}`,
		`{"action":"next","milestone":"v1"}`,
		`{"action":"next"}`,
		`{"action":"queue_check"}`,
	)
	const progress = "milestones:\n  v1 a  ████████████████████  3 of 3 closed\n  v1 b  ░░░░░░░░░░░░░░░░░░░░  0 of 0 closed\n"
	// Expected texts are the CLI's stdout for the same cache (cmd/ateam TestStateNextUnresolvedMilestoneFails).
	for i, tc := range []struct {
		want    string
		wantErr bool
	}{
		{"milestone: v1 a\nnext: #4 issue 4\n" + progress, false},
		{"next: none (no such milestone: nope)\n" + progress, true},
		{`next: none (ambiguous milestone: v1 matches "v1 a", "v1 b")` + "\n" + progress, true},
		{"next: none (milestone order ambiguous)\n" + progress, false},
		// Q6: both milestones report no open issues in their listing (OpenIssues 0), so each reads finished.
		{"Q6 v1 a open, with no open issues left: finished, not closed\nQ6 v1 b open, with no open issues left: finished, not closed\n", false},
	} {
		if !strings.HasPrefix(texts[i], tc.want) || errs[i] != tc.wantErr {
			t.Errorf("call %d = %q (isError %v); want prefix %q (isError %v)", i, texts[i], errs[i], tc.want, tc.wantErr)
		}
	}
}

// spec: harness / Prefix-clean coordinator invocations
func TestMCPNextAndQueueCheckUnsyncedAreErrors(t *testing.T) {
	binDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(binDir, "gh"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	dir := t.TempDir()
	if _, err := state.Update(dir, func(cur *state.State) error {
		return cur.UpsertForge(state.ForgeConfig{Provider: state.ForgeGitHub, Owner: "o", Repo: "r"})
	}); err != nil {
		t.Fatal(err)
	}
	texts, errs := callState(t, dir, `{"action":"next"}`, `{"action":"queue_check"}`, `{"action":"sync"}`)
	for i, name := range []string{"next", "queue_check"} {
		if !errs[i] || !strings.Contains(texts[i], "not synced") || !strings.Contains(texts[i], "WARNING: forge sync failed, computed from the cache") {
			t.Errorf("%s = %q (isError %v); want a not-synced tool error with the sync warning", name, texts[i], errs[i])
		}
	}
	if !errs[2] || !strings.HasPrefix(texts[2], "sync: ") {
		t.Errorf("sync with a failing gh = %q (isError %v); want a sync tool error", texts[2], errs[2])
	}
}

// spec: harness / Prefix-clean coordinator invocations
func TestMCPSyncReportsLikeCLI(t *testing.T) {
	dir := t.TempDir()
	texts, errs := callState(t, dir, `{"action":"sync"}`)
	if errs[0] {
		t.Fatalf("sync on a local forge = %q, want success", texts[0])
	}
	var got struct {
		Synced *int `json:"synced"`
		Forge  struct {
			Provider string `json:"provider"`
		} `json:"forge"`
	}
	if err := json.Unmarshal([]byte(texts[0]), &got); err != nil || got.Synced == nil || *got.Synced != 0 {
		t.Fatalf("sync = %q (decode err %v); want the CLI's JSON with synced 0", texts[0], err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".ateam", "state.json")); err != nil {
		t.Fatalf("sync saved no cache: %v", err)
	}
}
