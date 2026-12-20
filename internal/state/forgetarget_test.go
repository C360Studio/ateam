package state

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// giteaPair serves two repositories from one server, /<mount>/api/v1/repos/<owner>/<repo>, each with one open issue
// and one open milestone titled "Old" or "New". onOldMilestones runs inside the old repository's first milestones
// read, the last call of a sync, so a target change there always falls between the fetch and the publish.
type giteaPair struct {
	old, new        ForgeConfig
	onOldMilestones atomic.Pointer[func()]
	newFails        atomic.Bool
	// oldFailure, when set, makes every read of the old repository fail once it has run.
	oldFailure atomic.Pointer[func()]
	// oldPulls are the old repository's pull requests; posted counts the statuses sent to the new one by context.
	oldPulls []map[string]any
	posted   map[string]int
}

func startGiteaPair(t *testing.T, oldPath, oldRepo, newPath, newRepo string) *giteaPair {
	t.Helper()
	for _, k := range []string{"ATEAM_FORGE", "GITEA_URL", "GITHUB_API_URL", "ATEAM_TOKEN_READ", "ATEAM_TOKEN_WRITE", "GITEA_TOKEN"} {
		t.Setenv(k, "")
	}
	p := &giteaPair{posted: map[string]int{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		title, rest := "", ""
		// Compared with case: the server tells /Team from /team.
		if s, ok := strings.CutPrefix(r.URL.Path, oldPath+"/api/v1/repos/o/"+oldRepo+"/"); ok {
			title, rest = "Old", s
		} else if s, ok := strings.CutPrefix(r.URL.Path, newPath+"/api/v1/repos/o/"+newRepo+"/"); ok {
			title, rest = "New", s
		}
		first := r.URL.Query().Get("page") == "" || r.URL.Query().Get("page") == "1"
		if f := p.oldFailure.Load(); title == "Old" && f != nil {
			(*f)()
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		switch {
		case title == "" || title == "New" && p.newFails.Load():
			w.WriteHeader(http.StatusInternalServerError)
		case rest == "milestones" && first:
			if f := p.onOldMilestones.Swap(nil); title == "Old" && f != nil {
				(*f)()
			}
			_ = json.NewEncoder(w).Encode([]map[string]any{{"title": title, "state": "open", "open_issues": 1, "closed_issues": 1}})
		case rest == "issues" && first && r.URL.Query().Get("state") == "open":
			_ = json.NewEncoder(w).Encode([]map[string]any{{"number": 7, "title": title + " issue", "state": "open"}})
		case title == "Old" && rest == "pulls" && first:
			out := []map[string]any{}
			for _, pull := range p.oldPulls {
				if pull["state"] == r.URL.Query().Get("state") {
					out = append(out, pull)
				}
			}
			_ = json.NewEncoder(w).Encode(out)
		case title == "New" && r.Method == http.MethodPost && strings.HasPrefix(rest, "statuses/"):
			var status struct{ Context string }
			_ = json.NewDecoder(r.Body).Decode(&status)
			p.posted[status.Context]++
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte("{}"))
		case strings.HasPrefix(rest, "commits/") && strings.HasSuffix(rest, "/status"):
			_, _ = w.Write([]byte(`{"statuses":[]}`))
		default:
			_, _ = w.Write([]byte("[]"))
		}
	}))
	t.Cleanup(srv.Close)
	p.old = ForgeConfig{Provider: ForgeGitea, BaseURL: srv.URL + oldPath, Owner: "o", Repo: oldRepo}
	p.new = ForgeConfig{Provider: ForgeGitea, BaseURL: srv.URL + newPath, Owner: "o", Repo: newRepo}
	return p
}

// targetSources are the three places a forge target comes from; saved is the list an earlier release's board left in the cache. set changes it there; load has a command read it
// into the cache, as ateam state status does.
var targetSources = map[string]func(t *testing.T, root string, cfg ForgeConfig){
	"settings": func(t *testing.T, root string, cfg ForgeConfig) {
		data, err := json.Marshal(map[string]any{"version": 1, "commit_statuses": false, "forges": []ForgeConfig{cfg}})
		if err == nil {
			err = os.MkdirAll(filepath.Join(root, ".agents"), 0o755)
		}
		if err == nil {
			err = os.WriteFile(filepath.Join(root, ".agents", "ateam.json"), data, 0o644)
		}
		if err != nil {
			t.Error(err)
		}
	},
	"saved": func(t *testing.T, root string, cfg ForgeConfig) {
		if _, err := Update(root, func(st *State) error { return saveForge(st, cfg) }); err != nil {
			t.Error(err)
		}
	},
	"origin": func(t *testing.T, root string, cfg ForgeConfig) {
		if err := os.Setenv("GITEA_URL", cfg.BaseURL); err != nil { // startGiteaPair's Setenv restores it
			t.Error(err)
		}
		_ = exec.Command("git", "-C", root, "init", "-q").Run()
		_ = exec.Command("git", "-C", root, "remote", "remove", "origin").Run()
		if out, err := exec.Command("git", "-C", root, "remote", "add", "origin", "https://gitea.example.test/"+cfg.Owner+"/"+cfg.Repo+".git").CombinedOutput(); err != nil {
			t.Errorf("git remote add: %v: %s", err, out)
		}
	},
}

var syncWriters = map[string]func(root string) error{
	"best effort": func(root string) error {
		st, err := RefreshWithBestEffortSync(context.Background(), root, 30*time.Second)
		if err == nil && st.BoardSyncError != "" {
			err = errors.New(st.BoardSyncError)
		}
		return err
	},
	"explicit": func(root string) error { _, err := Sync(context.Background(), root, ForgeGitea); return err },
	"refresh with sync": func(root string) error {
		_, err := Refresh(context.Background(), root, true)
		return err
	},
}

const (
	oldCounts = "milestones:\n  Old  ██████████░░░░░░░░░░  1 of 2 closed\n"
	newCounts = "milestones:\n  New  ██████████░░░░░░░░░░  1 of 2 closed\n"
)

// Every writer, every place a target is configured, and both ways two repositories can differ on one server. The
// expected counts are the server's literals.
//
// spec: harness / Milestone progress beside the next issue
func TestForgeTargetSwitch(t *testing.T) {
	ctx := context.Background()
	pairs := map[string][4]string{"mount case": {"/Team", "r", "/team", "r"}, "repository": {"", "old", "", "new"}}
	for pairName, pair := range pairs {
		for source, set := range targetSources {
			for writer, sync := range syncWriters {
				name := pairName + "/" + source + "/" + writer
				t.Run("sequential/"+name, func(t *testing.T) {
					p, root := startGiteaPair(t, pair[0], pair[1], pair[2], pair[3]), t.TempDir()
					set(t, root, p.old)
					if err := sync(root); err != nil {
						t.Fatal(err)
					}
					st, err := Load(root)
					if err != nil || st.FormatMilestones() != oldCounts {
						t.Fatalf("before the switch: %v, %q", err, st.FormatMilestones())
					}
					set(t, root, p.new)
					p.newFails.Store(true)
					if err := sync(root); err == nil {
						t.Error("a failing read of the new repository reported success")
					}
					if st, err = Refresh(ctx, root, false); err != nil {
						t.Fatal(err)
					}
					if got := st.FormatMilestones(); got != "milestones: unavailable (not read)\n" || st.ComputeNext().None != NextNotSynced {
						t.Errorf("after a failed read: %q, next %+v; want nothing of the old repository", got, st.ComputeNext())
					}
					p.newFails.Store(false)
					if st, err = RefreshWithBestEffortSync(ctx, root, 30*time.Second); err != nil || st.FormatMilestones() != newCounts {
						t.Errorf("next call: %v, %q; want %q", err, st.FormatMilestones(), newCounts)
					}
				})
				t.Run("in flight/"+name, func(t *testing.T) {
					p, root := startGiteaPair(t, pair[0], pair[1], pair[2], pair[3]), t.TempDir()
					set(t, root, p.old)
					change := func() {
						set(t, root, p.new)
						if _, err := Refresh(ctx, root, false); err != nil {
							t.Error(err)
						}
					}
					p.onOldMilestones.Store(&change)
					if err := sync(root); err == nil || !strings.Contains(err.Error(), "was being read") {
						t.Errorf("error = %v, want the dropped read named", err)
					}
					st, err := Load(root)
					if err != nil {
						t.Fatal(err)
					}
					if st.Forge != p.new || len(st.Cards) != 0 || st.ForgeMilestones[ForgeGitea] != nil || !st.SyncedAtFor(p.new).IsZero() || !st.BoardSyncedAt.IsZero() {
						t.Errorf("cache after the dropped read: forge %+v, cards %d, milestones %+v, synced %v, board synced %v; want the new target, due, with nothing read",
							st.Forge, len(st.Cards), st.ForgeMilestones[ForgeGitea], st.SyncedAtFor(p.new), st.BoardSyncedAt)
					}
					if st, err = RefreshWithBestEffortSync(ctx, root, 30*time.Second); err != nil || st.FormatMilestones() != newCounts {
						t.Errorf("next call: %v, %q; want %q", err, st.FormatMilestones(), newCounts)
					}
				})
			}
		}
	}
}

// A cache written before path case was kept names /Team and /team alike, so it vouches for neither.
//
// spec: harness / Milestone progress beside the next issue
func TestLegacyPathTargetNeedsFreshRead(t *testing.T) {
	p, root := startGiteaPair(t, "/Team", "r", "/team", "r"), t.TempDir()
	now := time.Now()
	st := &State{Mode: ModeOn, Forge: p.new, Forges: []ForgeConfig{p.new}, ForgesConfigured: true, BoardSyncedAt: now,
		ForgeSyncedAt:   map[ForgeProvider]time.Time{ForgeGitea: now},
		ForgeSyncTarget: map[ForgeProvider]string{ForgeGitea: "gitea|" + strings.ToLower(p.old.BaseURL) + "|o|r"}}
	st.SetForgeMilestones(ForgeGitea, []MilestoneCount{{Title: "Old", OpenIssues: 1, ClosedIssues: 1}}, nil)
	if err := Save(root, st); err != nil {
		t.Fatal(err)
	}
	if got := st.FormatMilestones(); got != "milestones: unavailable (not read)\n" {
		t.Errorf("legacy cache = %q, want unavailable", got)
	}
	if st, err := RefreshWithBestEffortSync(context.Background(), root, 30*time.Second); err != nil || st.FormatMilestones() != newCounts {
		t.Errorf("next call: %v, %q; want %q", err, st.FormatMilestones(), newCounts)
	}
}

// Each field of a target, as the forge tells two repositories apart.
//
// spec: harness / Milestone progress beside the next issue
func TestForgeTargetKeyFields(t *testing.T) {
	gt := ForgeConfig{Provider: ForgeGitea, BaseURL: "https://h.example.test/Team", Owner: "o", Repo: "r"}
	gh := ForgeConfig{Provider: ForgeGitHub, Owner: "o", Repo: "r"}
	with := func(c ForgeConfig, f func(*ForgeConfig)) ForgeConfig { f(&c); return c }
	for _, tc := range []struct {
		name string
		a, b ForgeConfig
		same bool
	}{
		{"scheme and host case", gt, with(gt, func(c *ForgeConfig) { c.BaseURL = "HTTPS://H.Example.TEST/Team/" }), true},
		{"owner and repository case", gt, with(gt, func(c *ForgeConfig) { c.Owner, c.Repo = "O", "R" }), true},
		{"GitHub address left blank", gh, with(gh, func(c *ForgeConfig) { c.BaseURL = "https://api.github.com" }), true},
		{"GitHub repository left to the checkout", ForgeConfig{Provider: ForgeGitHub}, ForgeConfig{Provider: ForgeGitHub, BaseURL: "https://api.github.com"}, true},
		{"path case", gt, with(gt, func(c *ForgeConfig) { c.BaseURL = "https://h.example.test/team" }), false},
		{"path", gt, with(gt, func(c *ForgeConfig) { c.BaseURL = "https://h.example.test" }), false},
		{"scheme", gt, with(gt, func(c *ForgeConfig) { c.BaseURL = "http://h.example.test/Team" }), false},
		{"port", gt, with(gt, func(c *ForgeConfig) { c.BaseURL = "https://h.example.test:3000/Team" }), false},
		{"host", gt, with(gt, func(c *ForgeConfig) { c.BaseURL = "https://i.example.test/Team" }), false},
		{"owner", gt, with(gt, func(c *ForgeConfig) { c.Owner = "p" }), false},
		{"repository", gt, with(gt, func(c *ForgeConfig) { c.Repo = "s" }), false},
		{"repository no longer named", gh, ForgeConfig{Provider: ForgeGitHub}, false},
		{"server no longer named", gt, ForgeConfig{Provider: ForgeGitea}, false},
	} {
		for _, pair := range [][2]ForgeConfig{{tc.a, tc.b}, {tc.b, tc.a}} {
			st := &State{Forge: pair[0], Forges: []ForgeConfig{pair[0]}, ForgesConfigured: true}
			if err := st.PublishForgeRead(pair[0], false, nil, nil, nil); err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
			if fresh := !st.SyncedAtFor(pair[1]).IsZero(); fresh != tc.same {
				t.Errorf("%s: a read of %+v is fresh for %+v = %v, want %v", tc.name, pair[0], pair[1], fresh, tc.same)
			}
			st.Forge, st.Forges = pair[1], []ForgeConfig{pair[1]}
			if err := st.PublishForgeRead(pair[0], false, nil, nil, nil); (err == nil) != tc.same {
				t.Errorf("%s: publish %+v under %+v: %v, want accepted %v", tc.name, pair[0], pair[1], err, tc.same)
			}
		}
	}
}

// A provider taken out of the configuration during its read has no target left to store the read under.
//
// spec: harness / Milestone progress beside the next issue
func TestForgeReadDroppedWhenProviderRemoved(t *testing.T) {
	for writer, sync := range syncWriters {
		t.Run(writer, func(t *testing.T) {
			p, root := startGiteaPair(t, "", "old", "", "new"), t.TempDir()
			targetSources["saved"](t, root, p.old)
			remove := func() {
				if _, err := Update(root, saveNoForge); err != nil {
					t.Error(err)
				}
			}
			p.onOldMilestones.Store(&remove)
			if err := sync(root); err == nil || !strings.Contains(err.Error(), "was being read") {
				t.Errorf("error = %v, want the dropped read named", err)
			}
			st, err := Load(root)
			if err != nil || len(st.Cards) != 0 || len(st.ForgeMilestones) != 0 || len(st.ForgeSyncedAt) != 0 || len(st.Forges) != 0 {
				t.Errorf("cache after the dropped read: %v, cards %d, milestones %v, synced %v, forges %v; want nothing read", err, len(st.Cards), st.ForgeMilestones, st.ForgeSyncedAt, st.Forges)
			}
		})
	}
}
