package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Correct: a manifest copied from an older release gets one warning per fix it
// lacks, naming release and issue. Wrong: it passes silently (#536), or a local
// edit that keeps every required token warns.
//
// spec: harness / Doctor warns on stale host manifests
func TestCheckHostManifests(t *testing.T) {
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	shippedHerdrCLI := read("../../.agents/hosts/herdr-cli.toml")
	shippedEnjoy := read("../../.agents/hosts/enjoy.toml")
	const suffix = "; compare with the shipped .agents/hosts/"
	beforeUpdateCheck := strings.Replace(shippedHerdrCLI, " -c check_for_update_on_startup=false", "", 1)
	enjoyLiteral := strings.Replace(shippedEnjoy, "Finish with {notify}", "Finish with ateam review notify", 1)
	enjoyBefore600 := strings.Replace(shippedEnjoy, "git show origin/HEAD:<path>", "git show <path>", 1)
	adapted := strings.Replace(shippedHerdrCLI, "[launch]\ntool = \"", "[launch]\ntool = \"never launch gemini here; use effort high or above; ", 1)
	for _, s := range []string{beforeUpdateCheck, enjoyLiteral, enjoyBefore600, adapted} {
		if s == shippedHerdrCLI || s == shippedEnjoy {
			t.Fatal("fixture edit did not apply; the shipped manifest text moved")
		}
	}

	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name:  "v0.4.3 herdr",
			files: map[string]string{"herdr.toml": read("testdata/hostmanifests/herdr-v0.4.3.toml")},
			want: []string{
				".agents/hosts/herdr.toml spells out ateam review notify; write {notify} (required since v0.4.11, #516)" + suffix + "herdr.toml",
				".agents/hosts/herdr.toml launch lacks --from naming the reviewer (required since v0.4.11, #516)" + suffix + "herdr.toml",
				".agents/hosts/herdr.toml codex launch lacks -a never -s workspace-write (required since v0.4.11, #515)" + suffix + "herdr.toml",
				".agents/hosts/herdr.toml is a herdr CLI manifest; herdr.toml now means the herdr app (hc), so move it to herdr-cli.toml (required since v0.4.12, #537 #558)" + suffix + "herdr.toml",
			},
		},
		{
			name:  "v0.4.11 herdr",
			files: map[string]string{"herdr.toml": read("testdata/hostmanifests/herdr-v0.4.11.toml")},
			want: []string{
				".agents/hosts/herdr.toml is a herdr CLI manifest; herdr.toml now means the herdr app (hc), so move it to herdr-cli.toml (required since v0.4.12, #537 #558)" + suffix + "herdr.toml",
			},
		},
		{
			name:  "herdr-cli before #567",
			files: map[string]string{"herdr-cli.toml": beforeUpdateCheck},
			want: []string{
				".agents/hosts/herdr-cli.toml codex launch lacks -c check_for_update_on_startup=false (required since v0.4.12, #567)" + suffix + "herdr-cli.toml",
			},
		},
		{
			name:  "enjoy spelling out the notify command",
			files: map[string]string{"enjoy.toml": enjoyLiteral},
			want: []string{
				".agents/hosts/enjoy.toml spells out ateam review notify; write {notify} (required since v0.4.11, #516)" + suffix + "enjoy.toml",
			},
		},
		{
			name:  "enjoy before #600",
			files: map[string]string{"enjoy.toml": enjoyBefore600},
			want: []string{
				".agents/hosts/enjoy.toml launch does not say to read the review-pr skill from origin/HEAD (required since v0.4.14, #600)" + suffix + "enjoy.toml",
			},
		},
		{
			name:  "local adaptation keeping every token",
			files: map[string]string{"herdr-cli.toml": adapted},
		},
		{
			name:  "malformed",
			files: map[string]string{"enjoy.toml": "[launch\nsecret = \"do not echo\"\n"},
			want:  []string{".agents/hosts/enjoy.toml: " + errManifest.Error()},
		},
		{name: "no hosts directory"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if tc.files != nil {
				dir := filepath.Join(root, ".agents", "hosts")
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				for name, body := range tc.files {
					if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
			if got := checkHostManifests(root); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("warnings:\n got %q\nwant %q", got, tc.want)
			}
		})
	}

	t.Run("shipped manifests", func(t *testing.T) {
		if got := checkHostManifests("../.."); len(got) != 0 {
			t.Fatalf("shipped manifests warn: %q", got)
		}
	})
}
