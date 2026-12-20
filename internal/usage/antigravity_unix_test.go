//go:build unix

package usage

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeAgy puts an executable agy running script on an otherwise empty PATH.
func fakeAgy(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if script != "" {
		if err := os.WriteFile(filepath.Join(dir, "agy"), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
}

// spec: harness / Subscription usage readings
func TestReadAntigravityRunsAgy(t *testing.T) {
	fixture, err := filepath.Abs("testdata/agy-usage.json")
	if err != nil {
		t.Fatal(err)
	}
	noReset, err := filepath.Abs("testdata/agy-usage-no-reset.json")
	if err != nil {
		t.Fatal(err)
	}
	withWeekly := func(bucket string) string {
		return `{"command":{"data":{"groups":[{"name":"Gemini Models","buckets":[{"window":"weekly","remaining_fraction":0.5,"reset_time":"2026-12-20T11:08:50Z"},` + bucket + `]}]}}}`
	}
	// Two good Gemini limits beside another group, so a bad group cannot hide behind a good one (PR #826 round 1).
	const twoGood = `"buckets":[{"window":"weekly","remaining_fraction":0.5},{"window":"5h","remaining_fraction":0.5}]`
	beside := func(group string) string {
		return `echo '{"command":{"data":{"groups":[{"name":"Gemini Models",` + twoGood + `},` + group + `]}}}'`
	}
	only := func(group string) string { return `echo '{"command":{"data":{"groups":[` + group + `]}}}'` }
	readAt := time.Date(2026, 12, 8, 22, 18, 0, 0, time.UTC)
	cases := []struct {
		name, script, reason string
		timeout              time.Duration
	}{
		{"recorded output", `[ "$1 $2" = "usage --json" ] || exit 9; exec /bin/cat '` + fixture + `'`, "", 5 * time.Second},
		{"recorded output, limits without a reset time", "exec /bin/cat '" + noReset + "'", "", 5 * time.Second},
		{"not installed", "", "agy usage failed", 5 * time.Second},
		{"non-zero exit", "echo '{}'; exit 3", "agy usage failed", 5 * time.Second},
		{"not JSON", "echo 'please log in'", "unparseable agy usage output", 5 * time.Second},
		{"null reset_time on a disabled limit", "echo '" + withWeekly(`{"window":"5h","remaining_fraction":1,"disabled":true,"reset_time":null}`) + "'", `null reset_time or disabled`, 5 * time.Second},
		{"null disabled", "echo '" + withWeekly(`{"window":"5h","remaining_fraction":1,"disabled":null,"reset_time":"2026-12-19T22:28:20Z"}`) + "'", `null reset_time or disabled`, 5 * time.Second},
		{"malformed reset_time then a valid one", "echo '" + withWeekly(`{"window":"5h","remaining_fraction":1,"reset_time":1,"RESET_TIME":"2026-12-19T22:28:20Z"}`) + "'", "unparseable agy usage output", 5 * time.Second},
		{"named other group with broken buckets", beside(`{"name":"Other","buckets":[{"window":5,"remaining_fraction":"x"}]}`), "", 5 * time.Second},
		{"name then null", only(`{"name":"Gemini Models","name":null,` + twoGood + `}`), "group 0 has no name", 5 * time.Second},
		{"name then NAME null", only(`{"name":"Gemini Models","NAME":null,` + twoGood + `}`), "group 0 has no name", 5 * time.Second},
		{"empty group beside a good one", beside(`{}`), "group 1 has no name", 5 * time.Second},
		{"null group beside a good one", beside(`null`), "group 1 has no name", 5 * time.Second},
		{"null name beside a good one", beside(`{"name":null,` + twoGood + `}`), "group 1 has no name", 5 * time.Second},
		{"empty name beside a good one", beside(`{"name":"",` + twoGood + `}`), "group 1 has no name", 5 * time.Second},
		{"null buckets beside a good one", beside(`{"name":"Gemini Models","buckets":null}`), "has no buckets", 5 * time.Second},
		{"missing buckets beside a good one", beside(`{"name":"Gemini Models"}`), "has no buckets", 5 * time.Second},
		{"empty buckets beside a good one", beside(`{"name":"Gemini Models","buckets":[]}`), "has no buckets", 5 * time.Second},
		{"hangs", "exec /bin/sleep 5", "did not finish within 200ms", 200 * time.Millisecond},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fakeAgy(t, tc.script)
			r := NewReader()
			r.now = func() time.Time { return readAt }
			r.agyTimeout = tc.timeout
			start := time.Now()
			h := r.readAntigravity(context.Background())
			if elapsed := time.Since(start); elapsed > 3*time.Second {
				t.Fatalf("readAntigravity took %s", elapsed)
			}
			if h.Host != "antigravity" || h.Source != "agy usage --json" || h.Stability != "documented" {
				t.Fatalf("host labels = %+v", h)
			}
			if tc.reason == "" {
				if h.Status != StatusOK || h.ReadAt == nil || !h.ReadAt.Equal(readAt) || len(h.Windows) != 2 {
					t.Fatalf("want ok with 2 windows read at %v, got %+v", readAt, h)
				}
				return
			}
			if h.Status != StatusUnknown || !strings.Contains(h.Reason, tc.reason) {
				t.Fatalf("want unknown with %q, got %+v", tc.reason, h)
			}
			if h.ReadAt != nil || h.Windows != nil {
				t.Fatalf("unknown host carries a reading: %+v", h)
			}
		})
	}
}

// spec: harness / Subscription usage readings
func TestReportEncodesWhenOneSourceTimeCannotBe(t *testing.T) {
	fixture, err := filepath.Abs("testdata/agy-usage.json")
	if err != nil {
		t.Fatal(err)
	}
	fakeAgy(t, "exec /bin/cat '"+fixture+"'")
	home := t.TempDir()
	t.Setenv("CODEX_HOME", home)
	// A Codex reset at year 10000 must make only Codex unknown; the report still encodes with Antigravity ok (R1).
	writeLog(t, filepath.Join(home, "sessions"), "2026/12/08/rollout-r.jsonl",
		usageLine("2026-12-08T10:00:00Z", `{"primary":{"used_percent":5,"window_minutes":300,"resets_at":253402300800}}`))
	rep := NewReader().Read(context.Background())
	if _, err := json.Marshal(rep); err != nil {
		t.Fatalf("report does not encode: %v", err)
	}
	byHost := map[string]Host{}
	for _, h := range rep.Hosts {
		byHost[h.Host] = h
	}
	if len(rep.Hosts) != 3 {
		t.Fatalf("hosts = %+v", rep.Hosts)
	}
	if c := byHost["codex"]; c.Status != StatusUnknown || !strings.Contains(c.Reason, "resets_at cannot be reported") || c.Windows != nil || c.ReadAt != nil {
		t.Fatalf("codex = %+v, want unknown with no figure", c)
	}
	if a := byHost["antigravity"]; a.Status != StatusOK || len(a.Windows) != 2 {
		t.Fatalf("antigravity = %+v, want ok with 2 windows", a)
	}
}
