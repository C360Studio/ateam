package gatecmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/c360studio/ateam/internal/review"
	"github.com/c360studio/ateam/internal/state"
)

// spec: openspec/specs/model-review/spec.md#Requirement: Portable enforcement and honest trust boundaries
func TestReviewTokenDoesNotReadDefaultAccountForCustomAPI(t *testing.T) {
	t.Setenv("GH_TOKEN", "")
	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("ATEAM_TOKEN_READ", "")
	t.Setenv("ATEAM_TOKEN_WRITE", "")
	t.Setenv("PATH", t.TempDir())
	token, err := Token(context.Background(), state.ForgeConfig{Provider: state.ForgeGitHub, BaseURL: "https://custom.example.invalid"})
	if err != nil || token != "" {
		t.Fatal(fmt.Sprintf("unexpected credential fallback: %q %v", token, err))
	}
}

// spec: openspec/specs/model-review/spec.md#Requirement: Portable enforcement and honest trust boundaries
// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
func TestReviewTokenEnvironment(t *testing.T) {
	for _, tc := range []struct {
		name                                            string
		provider                                        state.ForgeProvider
		gitea, alternate, gh, github, read, write, want string
	}{
		{name: "gitea read role first", provider: state.ForgeGitea, gitea: "primary", read: "fake-read", write: "fake-write", want: "fake-read"},
		{name: "github read role first", provider: state.ForgeGitHub, gh: "primary", read: "fake-read", write: "fake-write", want: "fake-read"},
		{name: "write role alone serves review reads", provider: state.ForgeGitHub, gh: "primary", write: " fake-write ", want: "fake-write"},
		{name: "gitea fallback", provider: state.ForgeGitea, alternate: " fallback \n", want: "fallback"},
		{name: "gitea whitespace fallback", provider: state.ForgeGitea, gitea: " \t", alternate: " fallback ", want: "fallback"},
		{name: "gitea primary", provider: state.ForgeGitea, gitea: " primary \n", alternate: "fallback", want: "primary"},
		{name: "gh primary", provider: state.ForgeGitHub, gh: " primary \n", github: "fallback", want: "primary"},
		{name: "github fallback", provider: state.ForgeGitHub, gh: " \t", github: " fallback \n", want: "fallback"},
		{name: "no token", provider: state.ForgeGitea},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GITEA_TOKEN", tc.gitea)
			t.Setenv("ATEAM_GITEA_TOKEN", tc.alternate)
			t.Setenv("GH_TOKEN", tc.gh)
			t.Setenv("GITHUB_TOKEN", tc.github)
			t.Setenv("ATEAM_TOKEN_READ", tc.read)
			t.Setenv("ATEAM_TOKEN_WRITE", tc.write)
			got, err := Token(context.Background(), state.ForgeConfig{Provider: tc.provider, BaseURL: "https://custom.example.invalid"})
			if err != nil || got != tc.want {
				t.Fatalf("token normalization/fallback mismatch: got %q want %q, err=%v", got, tc.want, err)
			}
		})
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Merge gate and CI workflow enforcement
func TestGateForgeSelection(t *testing.T) {
	// #143: ATEAM_FORGE wins; under Actions GITHUB_SERVER_URL picks the forge
	// (Gitea Actions sets it too); otherwise origin; with no origin, gh's GitHub.
	gitRepo := func(t *testing.T, origin string) string {
		t.Helper()
		dir := t.TempDir()
		for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", origin}} {
			if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
		}
		return dir
	}
	for _, tc := range []struct {
		name       string
		env        map[string]string
		actions    bool
		origin     string
		want       review.ForgeConfig
		wantSource string
		wantErr    string
	}{
		{name: "github actions", actions: true, env: map[string]string{"GITHUB_SERVER_URL": "https://github.com/", "GITHUB_REPOSITORY": "acme/widgets"},
			want: review.ForgeConfig{Provider: "github", BaseURL: "https://github.com", Owner: "acme", Repo: "widgets"}, wantSource: "GITHUB_SERVER_URL"},
		{name: "gitea actions", actions: true, env: map[string]string{"GITHUB_SERVER_URL": "https://gitea.example.test", "GITHUB_REPOSITORY": "acme/widgets"},
			want: review.ForgeConfig{Provider: "gitea", BaseURL: "https://gitea.example.test", Owner: "acme", Repo: "widgets"}, wantSource: "GITHUB_SERVER_URL"},
		{name: "explicit forge under actions", actions: true, env: map[string]string{"ATEAM_FORGE": "github", "GITHUB_SERVER_URL": "https://gitea.example.test", "GITHUB_REPOSITORY": "acme/widgets"},
			want: review.ForgeConfig{Provider: "github", BaseURL: "https://gitea.example.test", Owner: "acme", Repo: "widgets"}, wantSource: "ATEAM_FORGE"},
		{name: "malformed repository", actions: true, env: map[string]string{"GITHUB_SERVER_URL": "https://gitea.example.test", "GITHUB_REPOSITORY": "widgets"},
			wantErr: "GITHUB_REPOSITORY is not owner/repo"},
		{name: "unknown explicit forge", env: map[string]string{"ATEAM_FORGE": "gitlab"}, wantErr: "neither github nor gitea"},
		{name: "server url outside actions is not read", env: map[string]string{"GITHUB_SERVER_URL": "https://gitea.example.test", "GITHUB_REPOSITORY": "acme/widgets"},
			origin: "git@github.com:acme/widgets.git",
			want:   review.ForgeConfig{Provider: "github", BaseURL: "https://api.github.com", Owner: "acme", Repo: "widgets"}, wantSource: "origin"},
		{name: "gitea origin", origin: "https://gitea.example.test/acme/widgets.git",
			want: review.ForgeConfig{Provider: "gitea", BaseURL: "https://gitea.example.test", Owner: "acme", Repo: "widgets"}, wantSource: "origin"},
		{name: "no origin", want: review.ForgeConfig{Provider: "github"}, wantSource: "default: no origin forge"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, k := range []string{"ATEAM_FORGE", "GITEA_URL", "GITHUB_API_URL", "GITHUB_SERVER_URL", "GITHUB_REPOSITORY"} {
				t.Setenv(k, tc.env[k])
			}
			root := t.TempDir()
			if tc.origin != "" {
				root = gitRepo(t, tc.origin)
			}
			got, source, err := Forge(context.Background(), root, tc.actions)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.want || source != tc.wantSource {
				t.Fatalf("Forge = %+v, %q, %v; want %+v, %q", got, source, err, tc.want, tc.wantSource)
			}
		})
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Merge check runs on pull-request state events
func TestRequiredChecks(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want []string
	}{
		{"", nil},
		{" , ", nil},
		{"Required", []string{"Required"}},
		{"Required, Merge check ,", []string{"Required", "Merge check"}},
		{"CI / Required (pull_request),Merge check / Merge check (pull_request)", []string{"CI / Required (pull_request)", "Merge check / Merge check (pull_request)"}},
	} {
		if got := requiredChecks(tc.in); !slices.Equal(got, tc.want) {
			t.Errorf("requiredChecks(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// spec: harness / Gate verdicts are bound to the event head
func TestRunEventHead(t *testing.T) {
	// #593 (design D5): under Actions on a pull-request event the gate takes
	// the head from the event payload, and a run that cannot read it ends
	// unavailable before any forge read instead of judging the live head.
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	const sha = "99d19a4cfa55e59c62dd49f79bd420e653675767"
	good := write("good.json", `{"action":"synchronize","pull_request":{"number":7,"head":{"sha":"`+sha+`"}}}`)
	if got, err := eventHead(good); err != nil || got != sha {
		t.Fatalf("eventHead(payload) = %q, %v; want %s", got, err, sha)
	}
	for _, tc := range []struct{ name, event, path, want string }{
		{"path unset", "pull_request", "", "GITHUB_EVENT_PATH is unset"},
		{"file missing", "pull_request", filepath.Join(dir, "absent.json"), "the event payload cannot be read"},
		{"not JSON", "pull_request_target", write("bad.json", "not json"), "the event payload is not JSON"},
		{"no head", "pull_request", write("nohead.json", `{"pull_request":{"number":7}}`), "the event payload has no pull_request.head.sha"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GITHUB_ACTIONS", "true")
			t.Setenv("GITHUB_EVENT_NAME", tc.event)
			t.Setenv("GITHUB_EVENT_PATH", tc.path)
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			stdout := os.Stdout
			os.Stdout = w
			code := Run(t.TempDir(), []string{"7"})
			os.Stdout = stdout
			w.Close()
			out, _ := io.ReadAll(r)
			if code != 2 || !strings.Contains(string(out), "merge-check: unavailable: "+tc.want) {
				t.Fatalf("Run exit %d, want 2 naming %q:\n%s", code, tc.want, out)
			}
		})
	}
}

// The merge check reads its probe flag in either position and refuses an
// argument it does not use, so `task merge:check -- 12 13` never checks #12
// alone (#468 D3).
//
// spec: harness / Command-line help and doctor exit status
// spec: harness / Merge check required-checks option
func TestParseArgs(t *testing.T) {
	for _, tc := range []struct {
		args     []string
		awaiting bool
		pr       string
		checks   []string
		err      string
	}{
		{args: nil},
		{args: []string{"7"}, pr: "7"},
		{args: []string{"--awaiting", "7"}, awaiting: true, pr: "7"},
		{args: []string{"7", "--awaiting"}, awaiting: true, pr: "7"},
		{args: []string{"--awaiting"}, awaiting: true},
		{args: []string{"7", "8"}, err: `unexpected argument "8" after pull request 7`},
		{args: []string{"--bogus", "7"}, err: `unknown flag "--bogus"`},
		{args: []string{"-awaiting", "7"}, err: `unknown flag "-awaiting"`},
		{args: []string{"7", "--help"}, err: "help requested"},
		{args: []string{"help"}, err: "help requested"},
		// #721: --required-checks in both forms, before or after the pull request.
		{args: []string{"--required-checks", "CI Status Check", "12"}, pr: "12", checks: []string{"CI Status Check"}},
		{args: []string{"12", "--required-checks=Required, Gate files"}, pr: "12", checks: []string{"Required", "Gate files"}},
		{args: []string{"--awaiting", "--required-checks", "A,B", "12"}, awaiting: true, pr: "12", checks: []string{"A", "B"}},
		// The value is taken whole, so a check name that looks like a pull request is not one.
		{args: []string{"--required-checks", "12"}, checks: []string{"12"}},
		{args: []string{"--required-checks", "", "12"}, err: `--required-checks "" names no check`},
		{args: []string{"--required-checks= , ", "12"}, err: `--required-checks " , " names no check`},
		{args: []string{"12", "--required-checks"}, err: "--required-checks needs a comma-separated list of checks"},
		{args: []string{"--required-check", "A", "12"}, err: `unknown flag "--required-check"`},
	} {
		g, err := parseArgs(tc.args)
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != tc.err || (tc.err == "" && (g.awaiting != tc.awaiting || g.pr != tc.pr || !slices.Equal(g.checks, tc.checks))) {
			t.Errorf("parseArgs(%q) = %+v, %q; want %v, %q, %q, %q", tc.args, g, got, tc.awaiting, tc.pr, tc.checks, tc.err)
		}
	}
}

// --required-checks wins over ATEAM_REQUIRED_CHECKS, which still decides
// without it (#721).
//
// spec: harness / Merge check required-checks option
func TestPickChecks(t *testing.T) {
	for _, tc := range []struct {
		flag []string
		env  string
		want []string
	}{
		{nil, "", nil},
		{nil, "Required,Merge check", []string{"Required", "Merge check"}},
		{[]string{"CI Status Check"}, "", []string{"CI Status Check"}},
		{[]string{"Required", "Gate files"}, "Required", []string{"Required", "Gate files"}},
	} {
		if got := pickChecks(tc.flag, tc.env); !slices.Equal(got, tc.want) {
			t.Errorf("pickChecks(%q, %q) = %q, want %q", tc.flag, tc.env, got, tc.want)
		}
	}
}

// A usage error or help request answers before the forge lookup, which prints
// the merge-check: forge line.
//
// spec: harness / Command-line help and doctor exit status
// spec: harness / Merge check required-checks option
func TestRunArgumentsBeforeForge(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want int
	}{
		{[]string{"7", "8"}, 2},
		{[]string{"--bogus", "7"}, 2},
		{[]string{"--required-checks", "", "7"}, 2},
		{[]string{"7", "--required-checks"}, 2},
		{[]string{"--help"}, 0},
	} {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		saved := os.Stdout
		os.Stdout = w
		code := Run(t.TempDir(), tc.args)
		os.Stdout = saved
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		out, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		if code != tc.want || strings.Contains(string(out), "merge-check:") {
			t.Errorf("Run(%q) = %d, stdout %q; want %d and no forge lookup", tc.args, code, out, tc.want)
		}
	}
}
