package state

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/c360studio/ateam/internal/review"
)

// recordHosts answers every request with an empty list and records its method and host, so nothing leaves the test.
type recordHosts struct {
	mu   sync.Mutex
	sent []string
}

func (r *recordHosts) RoundTrip(req *http.Request) (*http.Response, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sent = append(r.sent, req.Method+" "+req.URL.Host)
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("[]")), Request: req}, nil
}

// take returns the hosts sent to since the last call, and fails nothing itself.
func (r *recordHosts) take() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := strings.Join(r.sent, "\n")
	r.sent = nil
	return out
}

// explicitForgeRepo is a checkout on origin with an empty gh, recorded HTTP and no forge environment.
func explicitForgeRepo(t *testing.T, origin string) (root string, sent *recordHosts, ghLog string) {
	t.Helper()
	for _, k := range []string{"ATEAM_FORGE", "GITEA_URL", "GITHUB_API_URL", "ATEAM_TOKEN_WRITE", "GITEA_TOKEN"} {
		t.Setenv(k, "")
	}
	t.Setenv("ATEAM_TOKEN_READ", "fake-read")
	root = t.TempDir()
	gitOrigin(t, root, "init", "-q")
	gitOrigin(t, root, "remote", "add", "origin", origin)
	original := http.DefaultTransport
	sent = &recordHosts{}
	http.DefaultTransport = sent
	t.Cleanup(func() { http.DefaultTransport = original })
	return root, sent, installForgeCLI(t, "gh", ghEmptyLists)
}

func gitOrigin(t *testing.T, root string, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

// giteaSends are the six places internal/state sends a request to a Gitea.
var giteaSends = map[string]func(cfg ForgeConfig) error{
	"board":      func(cfg ForgeConfig) error { _, err := SyncForgeBoard(context.Background(), ".", cfg); return err },
	"milestones": func(cfg ForgeConfig) error { _, err := SyncForgeMilestones(context.Background(), ".", cfg); return err },
	"statuses": func(cfg ForgeConfig) error {
		_, err := PublishCommitStatuses(context.Background(), ".", cfg, strings.Repeat("1", 40), []CommitStatus{{Context: "c", State: "success"}})
		return err
	},
	"handoff": func(cfg ForgeConfig) error {
		_, err := PostPRHandoffComment(context.Background(), ".", cfg, "claude/x", "body")
		return err
	},
	"labels": func(cfg ForgeConfig) error {
		_, err := BootstrapForgeLabels(context.Background(), ".", cfg)
		return err
	},
	"review rounds": func(cfg ForgeConfig) error {
		_, err := ReadReviewRounds(context.Background(), review.ForgeConfig{Provider: string(cfg.Provider), BaseURL: cfg.BaseURL, Owner: cfg.Owner, Repo: cfg.Repo, Token: "t"}, 7, review.Policy{})
		return errors.Unwrap(err)
	},
}

// Every Gitea send refuses a GitHub address before a request, and still reaches a Gitea.
//
// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
func TestGiteaSendsRefuseGitHubAddress(t *testing.T) {
	_, sent, _ := explicitForgeRepo(t, "https://github.com/o/a.git")
	const want = "the Gitea address is GitHub's, so nothing was sent: set GITEA_URL to your Gitea server, or correct base_url in the forges list if you committed or saved one"
	for name, send := range giteaSends {
		for _, base := range []string{"https://github.com", "https://api.github.com", "https://github\u3002com", "https://GitHub.com.:443"} {
			err := send(ForgeConfig{Provider: ForgeGitea, BaseURL: base, Owner: "o", Repo: "a"})
			if got := sent.take(); got != "" || err == nil || err.Error() != want {
				t.Errorf("%s to %s: sent %q, err %v; want nothing sent and %q", name, base, got, err, want)
			}
		}
		_ = send(ForgeConfig{Provider: ForgeGitea, BaseURL: "https://b\u00fccher.example.test:3000/git", Owner: "o", Repo: "a"})
		if got := sent.take(); !strings.Contains(got, "example.test:3000") {
			t.Errorf("%s did not reach an internationalized Gitea address: %q", name, got)
		}
	}
}

// A forge list that names github.com as a Gitea stays a valid settings file: were it refused while parsed, sync and
// handoff would fall back to origin and send it the token.
//
// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
func TestListedGitHubAddressNeverFallsBackToOrigin(t *testing.T) {
	bad := ForgeConfig{Provider: ForgeGitea, BaseURL: "https://github.com", Owner: "o", Repo: "a"}
	for _, source := range []string{"settings", "saved"} {
		t.Run(source, func(t *testing.T) {
			root, sent, _ := explicitForgeRepo(t, "https://gitea.example.test/o/a.git")
			targetSources[source](t, root, bad)
			if _, err := Sync(context.Background(), root, ""); err == nil || !strings.Contains(err.Error(), "GITEA_URL") {
				t.Errorf("sync error %v, want one naming GITEA_URL", err)
			}
			st, err := RefreshWithBestEffortSync(context.Background(), root, 0)
			if err != nil || st.Forge != bad {
				t.Fatalf("forge %+v, err %v; want the listed one", st.Forge, err)
			}
			if _, err := PostPRHandoffComment(context.Background(), root, st.Forge, "claude/x", "body"); err == nil {
				t.Error("handoff was posted")
			}
			if got := sent.take(); got != "" {
				t.Errorf("sent %q, want nothing", got)
			}
		})
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
func TestSyncForgeFlagKeepsTokenOffGitHub(t *testing.T) {
	root, sent, _ := explicitForgeRepo(t, "https://github.com/o/a.git")
	if _, err := Sync(context.Background(), root, ForgeGitea); err == nil || !strings.Contains(err.Error(), "the Gitea address is GitHub's") {
		t.Errorf("err %v", err)
	}
	if got := sent.take(); got != "" {
		t.Errorf("sent %q, want nothing", got)
	}
}

// GitHub chosen over an origin on a server named gitea: nothing is sent to either forge, and the error says what to do.
//
// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
func TestGitHubOverGiteaOriginStops(t *testing.T) {
	root, sent, ghLog := explicitForgeRepo(t, "https://gitea.example.test/o/a.git")
	t.Setenv("ATEAM_FORGE", "github")
	const want = "ATEAM_FORGE is github, but origin is missing or on a server named gitea, so it names no GitHub repository: unset ATEAM_FORGE, or, for sync, pickup and handoff, name the repository in the forges list of .agents/ateam.json"
	st, err := Refresh(context.Background(), root, false)
	if err != nil {
		t.Fatal(err)
	}
	initGitea := st.Forge
	initGitea.Provider = ForgeGitea // what init --gitea does with the detected forge
	_, syncErr := Sync(context.Background(), root, "")
	_, postErr := PostPRHandoffComment(context.Background(), root, st.Forge, "claude/x", "body")
	_, labelErr := BootstrapForgeLabels(context.Background(), root, initGitea)
	for name, err := range map[string]error{"sync": syncErr, "handoff": postErr, "init --gitea": labelErr} {
		if err == nil || err.Error() != want {
			t.Errorf("%s: err %v, want %q", name, err, want)
		}
	}
	if st, err = RefreshWithBestEffortSync(context.Background(), root, 0); err != nil || st.BoardSyncError != want {
		t.Errorf("pickup: %v, sync error %q, want %q", err, st.BoardSyncError, want)
	}
	if got := sent.take(); got != "" {
		t.Errorf("sent %q, want nothing", got)
	}
	if calls, err := os.ReadFile(ghLog); !os.IsNotExist(err) {
		t.Errorf("gh was run: %s", calls)
	}
}

// A forge remembered from an earlier sync is read only while ATEAM_FORGE is unset; a list wins over ATEAM_FORGE.
//
// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
func TestExplicitForgeForgetsTheOther(t *testing.T) {
	const gitea, github = "https://gitea.example.test/o/a.git", "https://github.com/o/a.git"
	for _, tc := range []struct {
		name, first, second, forge string
		wantGitea, wantGitHub      bool
	}{
		{"unset reads both", gitea, github, "", true, true},
		{"another value reads both", gitea, github, "gitlab", true, true},
		{"github drops the remembered gitea", gitea, github, "github", false, true},
		{"gitea drops the remembered github", github, gitea, "gitea", true, false},
		{"github over a gitea origin drops the remembered github repository", github, gitea, "github", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, sent, ghLog := explicitForgeRepo(t, tc.first)
			if _, err := Sync(context.Background(), root, ""); err != nil {
				t.Fatal(err)
			}
			sent.take()
			_ = os.Remove(ghLog)
			gitOrigin(t, root, "remote", "set-url", "origin", tc.second)
			t.Setenv("ATEAM_FORGE", tc.forge)
			if _, err := RefreshWithBestEffortSync(context.Background(), root, time.Nanosecond); err != nil {
				t.Fatal(err)
			}
			_, ghErr := os.Stat(ghLog)
			if got := sent.take(); (got != "") != tc.wantGitea || (ghErr == nil) != tc.wantGitHub {
				t.Errorf("gitea requests %q, gh run %v; want gitea %v, github %v", got, ghErr == nil, tc.wantGitea, tc.wantGitHub)
			}
		})
	}
	listed := ForgeConfig{Provider: ForgeGitea, BaseURL: "https://listed.example.test", Owner: "o", Repo: "b"}
	for _, source := range []string{"settings", "saved"} {
		t.Run(source+" list wins", func(t *testing.T) {
			root, sent, ghLog := explicitForgeRepo(t, github)
			targetSources[source](t, root, listed)
			t.Setenv("ATEAM_FORGE", "github")
			res, err := Sync(context.Background(), root, "")
			if err != nil || res.Forge != listed || !strings.Contains(sent.take(), "GET listed.example.test") {
				t.Errorf("forge %+v, err %v; want the listed Gitea read", res.Forge, err)
			}
			if _, err := os.Stat(ghLog); source == "settings" && !os.IsNotExist(err) {
				t.Error("gh was run against the list")
			}
		})
	}
}

// What was cached from the other forge goes with it: its cards, milestones and sync time, also when the chosen forge
// cannot be read. With ATEAM_FORGE unset they stay, which shows that the first sync did cache them.
//
// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
func TestExplicitForgeForgetsCachedData(t *testing.T) {
	const ghOne = `case "$*" in *comments*) exit 1;; "issue list"*"--state open"*) printf '[{"number":9,"title":"GH issue","state":"OPEN"}]';; ` +
		`api*milestones*) printf '[{"title":"GH","state":"open","open_issues":1,"closed_issues":1}]';; *) printf '[]';; esac` + "\n"
	const github, giteaHost = "https://github.com/o/a.git", "https://gitea.example.test/o/old.git"
	commands := map[string]func(root string) error{
		"sync":    func(root string) error { _, err := Sync(context.Background(), root, ""); return err },
		"refresh": func(root string) error { _, err := Refresh(context.Background(), root, false); return err },
		"pickup": func(root string) error {
			_, err := RefreshWithBestEffortSync(context.Background(), root, time.Nanosecond)
			return err
		},
	}
	for _, tc := range []struct {
		name, first, second, forge string
		kept, unreadable           bool
	}{
		{"unset keeps the gitea", giteaHost, github, "", true, false},
		{"github forgets the gitea", giteaHost, github, "github", false, false},
		{"github on the same gitea origin forgets it", giteaHost, giteaHost, "github", false, true},
		{"unset keeps the github repository", github, giteaHost, "", true, false},
		{"gitea forgets the github repository", github, giteaHost, "gitea", false, false},
	} {
		for command, run := range commands {
			t.Run(tc.name+"/"+command, func(t *testing.T) {
				p := startGiteaPair(t, "", "old", "", "new")
				installForgeCLI(t, "gh", ghOne)
				root := t.TempDir()
				gitOrigin(t, root, "init", "-q")
				gitOrigin(t, root, "remote", "add", "origin", tc.first)
				point := func(origin string) {
					gitOrigin(t, root, "remote", "set-url", "origin", origin)
					t.Setenv("GITEA_URL", "")
					if origin == giteaHost {
						t.Setenv("GITEA_URL", p.old.BaseURL)
					}
				}
				point(tc.first)
				other, card, title := ForgeGitea, "GT-7", "Old"
				if tc.first == github {
					other, card, title = ForgeGitHub, "GH-9", "GH"
				}
				cached := func() (bool, bool, bool) {
					st, err := Load(root)
					if err != nil {
						t.Fatal(err)
					}
					hasCard := slices.ContainsFunc(st.Cards, func(c BoardCard) bool { return c.ID == card })
					m := st.ForgeMilestones[other]
					return hasCard, m != nil && len(m.Items) == 1 && m.Items[0].Title == title, !st.ForgeSyncedAt[other].IsZero()
				}
				if _, err := Sync(context.Background(), root, ""); err != nil {
					t.Fatal(err)
				}
				if c, m, s := cached(); !c || !m || !s {
					t.Fatalf("first sync cached card %v, milestones %v, time %v; want all", c, m, s)
				}
				point(tc.second)
				t.Setenv("ATEAM_FORGE", tc.forge)
				if err := run(root); (err != nil) != (tc.unreadable && command == "sync") {
					t.Fatalf("%s: %v", command, err)
				}
				if c, m, s := cached(); c != tc.kept || m != tc.kept || s != tc.kept {
					t.Errorf("after the choice: card %v, milestones %v, time %v; want all %v", c, m, s, tc.kept)
				}
			})
		}
	}
}
