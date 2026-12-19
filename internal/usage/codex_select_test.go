package usage

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var day8 = time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)

// stamp is a log timestamp s seconds after 2026-12-08T10:00:00Z.
func stamp(s float64) string {
	return day8.Add(time.Duration(s * float64(time.Second))).Format(time.RFC3339Nano)
}

// modified sets rel's modification time to s seconds after 2026-12-08T10:00:00Z.
func modified(t testing.TB, sessions, rel string, s float64) {
	t.Helper()
	at := day8.Add(time.Duration(s * float64(time.Second)))
	if err := os.Chtimes(filepath.Join(sessions, filepath.FromSlash(rel)), at, at); err != nil {
		t.Fatal(err)
	}
}

// countedSelect is selectCodex, also returning the files it opened in order.
func countedSelect(sessions string, rels []string) (h Host, opened []string) {
	h = selectCodexFiles(sessions, rels, func(sessions, rel string) (*codexEvent, error) {
		opened = append(opened, rel)
		return scanCodexUsage(sessions, rel)
	})
	return h, opened
}

// spec: harness / Subscription usage readings
func TestCodexStopsWhenNoOlderFileCanWin(t *testing.T) {
	type file struct {
		rel   string
		mod   float64 // seconds after 10:00:00
		lines []string
	}
	damaged := `{"payload":{"type":"token_count"`
	cases := []struct {
		name   string
		files  []file
		want   float64 // used_percent when reason is empty
		reason string
		opened string
	}{
		{"an appended file with an older event does not win (#742)", []file{
			{"rollout-a.jsonl", 600, []string{usageLine(stamp(0), limits("10")), otherLine(stamp(600))}},
			{"rollout-b.jsonl", 300, []string{usageLine(stamp(300), limits("50"))}},
		}, 50, "", "rollout-a.jsonl rollout-b.jsonl"},
		{"damage modified 3 s before the latest event is not opened", []file{
			{"rollout-a.jsonl", 10, []string{usageLine(stamp(10), limits("10"))}},
			{"rollout-b.jsonl", 7, []string{damaged}},
		}, 10, "", "rollout-a.jsonl"},
		{"damage modified 1 s before the latest event hides it", []file{
			{"rollout-a.jsonl", 10, []string{usageLine(stamp(10), limits("10"))}},
			{"rollout-b.jsonl", 9, []string{damaged}},
		}, 0, "rollout-b.jsonl line 1", "rollout-a.jsonl rollout-b.jsonl"},
		{"a file exactly 2 s older is still opened", []file{
			{"rollout-a.jsonl", 10, []string{usageLine(stamp(10), limits("10"))}},
			{"rollout-b.jsonl", 8, []string{usageLine(stamp(9.9), limits("20"))}},
		}, 10, "", "rollout-a.jsonl rollout-b.jsonl"},
		{"a coarse file time does not hide the later event", []file{
			{"rollout-a.jsonl", 10, []string{usageLine(stamp(10), limits("10"))}},
			{"rollout-b.jsonl", 9, []string{usageLine(stamp(10.5), limits("20"))}},
		}, 20, "", "rollout-a.jsonl rollout-b.jsonl"},
		{"equal timestamps go to the greater path, opened second", []file{
			{"rollout-a.jsonl", 20, []string{usageLine(stamp(10), limits("10"))}},
			{"rollout-b.jsonl", 10, []string{usageLine(stamp(10), limits("20"))}},
		}, 20, "", "rollout-a.jsonl rollout-b.jsonl"},
		{"with no usage event every file is opened", []file{
			{"rollout-a.jsonl", 90000, []string{otherLine(stamp(0))}},
			{"rollout-b.jsonl", 100, []string{usageLine(stamp(0), "null")}},
			{"rollout-c.jsonl", 0, []string{otherLine(stamp(0))}},
		}, 0, "no Codex usage events", "rollout-a.jsonl rollout-b.jsonl rollout-c.jsonl"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sessions := t.TempDir()
			var rels []string
			for _, f := range tc.files {
				rels = append(rels, writeLog(t, sessions, f.rel, f.lines...))
				modified(t, sessions, f.rel, f.mod)
			}
			h, opened := countedSelect(sessions, rels)
			if got := strings.Join(opened, " "); got != tc.opened {
				t.Errorf("opened %q, want %q", got, tc.opened)
			}
			if tc.reason != "" {
				if h.Status != StatusUnknown || !strings.Contains(h.Reason, tc.reason) {
					t.Fatalf("want unknown with %q, got %+v", tc.reason, h)
				}
				return
			}
			if got := usedPercent(t, h); got != tc.want {
				t.Fatalf("used_percent %v, want %v", got, tc.want)
			}
		})
	}
}

// spec: harness / Subscription usage readings
func TestCodexManyFilesOpensOnlyCandidates(t *testing.T) {
	sessions := t.TempDir()
	const n = 2000
	var rels []string
	for i := range n {
		// File i has its one event i minutes after 10:00 and was modified at that time.
		rel := writeLog(t, sessions, fmt.Sprintf("2026/12/08/rollout-%04d.jsonl", i), usageLine(stamp(float64(i*60)), limits("1")))
		modified(t, sessions, rel, float64(i*60))
		rels = append(rels, rel)
	}
	// The oldest log was resumed last, with no new reading: it is opened first and must not win.
	writeLog(t, sessions, rels[0], usageLine(stamp(0), limits("99")), otherLine(stamp(n*60)))
	modified(t, sessions, rels[0], n*60)
	writeLog(t, sessions, rels[n-1], usageLine(stamp((n-1)*60), limits("42")))
	modified(t, sessions, rels[n-1], (n-1)*60)
	h, opened := countedSelect(sessions, rels)
	if got := usedPercent(t, h); got != 42 {
		t.Fatalf("used_percent %v, want the last file's 42", got)
	}
	if want := rels[0] + " " + rels[n-1]; strings.Join(opened, " ") != want {
		t.Fatalf("opened %d files %v, want only %s", len(opened), opened[:min(len(opened), 5)], want)
	}
}

// spec: harness / Subscription usage readings
func TestCodexUsageScanIgnoresTokenDamage(t *testing.T) {
	sessions := t.TempDir()
	rel := writeLog(t, sessions, "rollout-d.jsonl", `{"type":"other"}`, usageLine(stamp(0), limits("12")), `{"broken`)
	if got := usedPercent(t, selectCodex(sessions, []string{rel})); got != 12 {
		t.Fatalf("used_percent %v, want 12: only lines naming token_count are judged for usage", got)
	}
	if f := scanCodexFile(sessions, rel); len(f.damage) != 2 {
		t.Fatalf("token scan damage = %+v, want the header and line 3", f.damage)
	}
}

// selectHistory builds random logs under the rule the stop relies on, that a file is modified no earlier than its last
// event less a coarse clock's lag, and compares the reading with the greatest event generated, never parsed.
func selectHistory(t testing.TB, seed int64, hits map[string]int) {
	r := rand.New(rand.NewSource(seed))
	sessions := t.TempDir()
	type event struct {
		ds, file, line int // ds is tenths of a second after 10:00:00
		pct            int
	}
	var best *event
	var rels []string
	pct := 0
	files := 1 + r.Intn(8)
	for f := range files {
		var body strings.Builder
		last := 0
		for line := range r.Intn(5) {
			ds := r.Intn(200)
			last = max(last, ds)
			at := stamp(float64(ds) / 10)
			switch r.Intn(4) {
			case 0:
				body.WriteString(otherLine(at) + "\n")
			case 1:
				body.WriteString(usageLine(at, "null") + "\n")
			default:
				pct++
				body.WriteString(usageLine(at, limits(fmt.Sprint(pct))) + "\n")
				// Files are generated in path order, so a later file, then a later line, wins a tie.
				if best == nil || ds >= best.ds {
					best = &event{ds, f, line, pct}
				}
			}
		}
		rel := fmt.Sprintf("rollout-%d.jsonl", f)
		if err := os.WriteFile(filepath.Join(sessions, rel), []byte(body.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		mod := last
		switch r.Intn(3) {
		case 0:
			mod = last / 20 * 20 // a file system that keeps even seconds
		case 1:
			mod += r.Intn(100) // appended to later
		}
		modified(t, sessions, rel, float64(mod)/10)
		rels = append(rels, rel)
	}
	r.Shuffle(len(rels), func(i, j int) { rels[i], rels[j] = rels[j], rels[i] })
	h, opened := countedSelect(sessions, rels)
	if best == nil {
		hits["none"]++
		if h.Status != StatusUnknown || len(opened) != files {
			t.Fatalf("seed %d: no event generated: got %+v after opening %d of %d", seed, h, len(opened), files)
		}
		return
	}
	if len(opened) < files {
		hits["stopped"]++
	}
	if opened[0] != fmt.Sprintf("rollout-%d.jsonl", best.file) {
		hits["not first"]++
	}
	if h.Status != StatusOK || *h.Windows[0].UsedPercent != float64(best.pct) {
		t.Fatalf("seed %d: got %+v, want event %+v; opened %v", seed, h, *best, opened)
	}
}

// spec: harness / Subscription usage readings
func TestCodexSelectHistories(t *testing.T) {
	hits := map[string]int{}
	for seed := int64(1); seed <= 500; seed++ {
		selectHistory(t, seed, hits)
	}
	for _, k := range []string{"none", "stopped", "not first"} {
		if hits[k] == 0 {
			t.Fatalf("no seed reached %q: %v", k, hits)
		}
	}
	t.Logf("seeds 1-500 reached %v", hits)
}

// spec: harness / Subscription usage readings
func FuzzCodexSelectHistories(f *testing.F) {
	for _, seed := range []int64{1, 7, 42} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, seed int64) { selectHistory(t, seed, map[string]int{}) })
}

// BenchmarkCodexColdRead reads 2,000 generated logs with nothing kept between iterations, as each ateam usage call does.
// spec: harness / Subscription usage readings
func BenchmarkCodexColdRead(b *testing.B) {
	sessions := b.TempDir()
	body := []byte(usageLine(stamp(0), limits("1")) + "\n" + strings.Repeat(otherLine(stamp(0))+"\n", 200))
	for i := range 2000 {
		rel := fmt.Sprintf("rollout-%04d.jsonl", i)
		if err := os.WriteFile(filepath.Join(sessions, rel), body, 0o644); err != nil {
			b.Fatal(err)
		}
		modified(b, sessions, rel, float64(-i*60))
	}
	for b.Loop() {
		rels, err := listRollouts(sessions)
		if err != nil {
			b.Fatal(err)
		}
		if h := selectCodex(sessions, rels); h.Status != StatusOK {
			b.Fatal(h.Reason)
		}
	}
}
