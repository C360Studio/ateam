package state

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/quick"
	"unicode/utf8"
)

// FuzzScanHoldsMarkdown exercises ScanHolds and ParseTasksMarkdown across valid, stray-hold,
// and invalid-UTF-8 Markdown task files: a crash and consistency check against oracleTasksMarkdown,
// which shares the parser's task-line pattern, so it is not an independent oracle.
// TestParseTasksMarkdownSpecExamples holds the literal expected cases.
// spec: openspec/specs/harness/spec.md#Requirement: OpenSpec queue and stray Hold detection
func FuzzScanHoldsMarkdown(f *testing.F) {
	f.Add([]byte("# Change\n\n## 1. Tasks\n- [ ] 1.1 Open task\n  Hold: waiting on #42\n"))
	f.Add([]byte("# Change\n\n## 1. Tasks\n- [x] 1.1 Done task\n  Hold: resolved\n"))
	f.Add([]byte("# Change\n\n## 1. Tasks\n- [~] 1.1 Wontdo task\n  Hold: skipped\n"))
	f.Add([]byte("# Change\n\n## 1. Tasks\nHold: stray hold outside task\n- [ ] 1.1 Open task\n"))
	f.Add([]byte{0xff, 0xfe, 0xfd})

	f.Fuzz(func(t *testing.T, raw []byte) {
		root := t.TempDir()
		tasksPath := filepath.Join(root, "openspec", "changes", "c1", "tasks.md")
		if err := os.MkdirAll(filepath.Dir(tasksPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(tasksPath, raw, 0o600); err != nil {
			t.Fatal(err)
		}

		holds, err := ScanHolds(root)
		if !utf8.Valid(raw) {
			if err == nil {
				t.Fatalf("expected error for invalid UTF-8 input")
			}
			return
		}

		wantOpenHolds, wantStray := oracleTasksMarkdown(string(raw))
		if wantStray {
			if err == nil {
				t.Fatalf("expected ScanHolds to fail closed on stray Hold: outside task block\ninput:\n%s", string(raw))
			}
			return
		}
		if err != nil {
			t.Fatalf("unexpected ScanHolds error: %v", err)
		}
		if len(holds) != wantOpenHolds {
			t.Fatalf("ScanHolds count = %d, oracle want %d\ninput:\n%s", len(holds), wantOpenHolds, string(raw))
		}
	})
}

// oracleTasksMarkdown is a line-oriented consistency model for tasks.md Hold: rules. It reuses
// production's taskLineRe and restates the parser's task-block rules, so a wrong rule in both passes.
func oracleTasksMarkdown(doc string) (openHoldTasks int, hasStrayHold bool) {
	normalized := strings.ReplaceAll(doc, "\r\n", "\n")
	var (
		belowFirstHeading bool
		inTask            bool
		taskIsOpen        bool
		taskDepth         int
		taskHasHold       bool
	)
	flushTask := func() {
		if inTask && taskIsOpen && taskHasHold {
			openHoldTasks++
		}
		inTask = false
		taskIsOpen = false
		taskHasHold = false
	}

	for _, line := range strings.Split(normalized, "\n") {
		trimmedLeft := strings.TrimLeft(line, " \t")
		depth := len(line) - len(trimmedLeft)

		if m := taskLineRe.FindStringSubmatch(line); len(m) == 4 {
			flushTask()
			inTask = true
			taskIsOpen = m[2] == " " || m[2] == "~"
			taskDepth = depth
		} else if inTask && strings.TrimSpace(line) != "" && depth <= taskDepth {
			flushTask()
		}

		if !inTask {
			if belowFirstHeading && strings.Contains(line, "Hold:") {
				hasStrayHold = true
			}
		} else if strings.Contains(line, "Hold:") {
			taskHasHold = true
		}

		if strings.HasPrefix(line, "## ") {
			belowFirstHeading = true
		}
	}
	flushTask()
	return openHoldTasks, hasStrayHold
}

// FuzzReadFastGitHeadRefs exercises ReadFastGitHead across loose refs, packed-refs, detached HEADs,
// and linked worktrees (`gitdir:` + `commondir`).
// spec: openspec/specs/harness/spec.md#Requirement: Fast Git identity across worktrees
func FuzzReadFastGitHeadRefs(f *testing.F) {
	f.Add("refs/heads/gemini/test", "0123456789abcdef0123456789abcdef01234567", true, true)
	f.Add("refs/heads/main", "fedcba9876543210fedcba9876543210fedcba98", false, false)
	f.Add("", "abcdef0123456789abcdef0123456789abcdef01", false, true)

	f.Fuzz(func(t *testing.T, refName, sha string, useWorktree, usePacked bool) {
		cleanSHA := sanitizeHexSHA(sha)
		cleanRef := sanitizeRefName(refName)

		root := t.TempDir()
		gitDir := filepath.Join(root, ".git")
		commonDir := gitDir
		workRoot := root

		if useWorktree {
			commonDir = filepath.Join(root, "main-repo", ".git")
			gitDir = filepath.Join(commonDir, "worktrees", "wt1")
			workRoot = filepath.Join(root, "wt1")
			if err := os.MkdirAll(gitDir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(workRoot, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(workRoot, ".git"), []byte("gitdir: "+gitDir+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(gitDir, "commondir"), []byte("../..\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		} else if err := os.MkdirAll(gitDir, 0o755); err != nil {
			t.Fatal(err)
		}

		if cleanRef == "" {
			// Detached HEAD
			if err := os.WriteFile(filepath.Join(gitDir, "HEAD"), []byte(cleanSHA+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		} else {
			if err := os.WriteFile(filepath.Join(gitDir, "HEAD"), []byte("ref: "+cleanRef+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if usePacked {
				packed := fmt.Sprintf("# pack-refs with: peeled fully-peeled sorted\n%s %s\n", cleanSHA, cleanRef)
				if err := os.WriteFile(filepath.Join(commonDir, "packed-refs"), []byte(packed), 0o600); err != nil {
					t.Fatal(err)
				}
			} else {
				refFile := filepath.Join(commonDir, filepath.FromSlash(cleanRef))
				if err := os.MkdirAll(filepath.Dir(refFile), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(refFile, []byte(cleanSHA+"\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}

		gotBranch, gotSHA := ReadFastGitHead(workRoot)
		wantBranch := "HEAD"
		if cleanRef != "" {
			wantBranch = strings.TrimPrefix(cleanRef, "refs/heads/")
		}
		wantSHA := cleanSHA[:7]
		if gotBranch != wantBranch || gotSHA != wantSHA {
			t.Fatalf("ReadFastGitHead() = (%q, %q), want (%q, %q)", gotBranch, gotSHA, wantBranch, wantSHA)
		}
	})
}

func sanitizeHexSHA(in string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(in) {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') {
			b.WriteRune(r)
		}
	}
	for b.Len() < 40 {
		b.WriteString("0123456789abcdef")
	}
	return b.String()[:40]
}

func sanitizeRefName(in string) string {
	trimmed := strings.TrimSpace(in)
	if trimmed == "" {
		return ""
	}
	var segs []string
	for _, part := range strings.Split(trimmed, "/") {
		var clean strings.Builder
		for _, r := range part {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
				clean.WriteRune(r)
			}
		}
		if clean.Len() > 0 {
			segs = append(segs, clean.String())
		}
	}
	if len(segs) == 0 {
		return "refs/heads/main"
	}
	if segs[0] == "refs" && len(segs) >= 3 && segs[1] == "heads" {
		return strings.Join(segs, "/")
	}
	return "refs/heads/" + strings.Join(segs, "/")
}

// refDecision is the reference model of the decision a returned card b keeps over its cached copy prev, written from
// the scenario "A decision removed from an issue leaves the cache" (#479); hits counts each rule it applies.
func refDecision(prev, b BoardCard, branchHits map[string]int) string {
	prevMarker := strings.HasPrefix(prev.Decision, "resolved -> ")
	switch {
	case b.Decision != "":
		branchHits["read"]++
		return b.Decision
	case b.Column == "needs-decision" && prevMarker:
		branchHits["marker cleared"]++
		return ""
	case b.Column != "needs-decision" && prev.Column == "needs-decision":
		branchHits["marker written"]++
		return "resolved -> " + b.Column
	case prevMarker:
		branchHits["marker kept"]++
		return prev.Decision
	case prev.Decision == "":
		return ""
	case b.Type == "pr":
		branchHits["pr dropped"]++
		return ""
	case b.CommentsUnread || b.Column == "done":
		branchHits["unread or closed kept"]++
		return prev.Decision
	default:
		branchHits["read and dropped"]++
		return ""
	}
}

// genSyncCard generates the i-th card of a sync batch: any column, an optional decision line, read or unread comments,
// and a PR in the third slot so PR and issue IDs never collide across steps.
func genSyncCard(rng *rand.Rand, forgeName, prefix string, step, i int) BoardCard {
	b := BoardCard{
		ID:             fmt.Sprintf("%s-%d", prefix, i+1),
		Type:           "issue",
		Title:          fmt.Sprintf("%s step %d item %d", forgeName, step, i+1),
		Column:         []string{"in-progress", "needs-decision", "done"}[rng.Intn(3)],
		CommentsUnread: rng.Intn(2) == 1,
		Forge:          forgeName,
		HoldReason:     fmt.Sprintf("hold-%d", step%2),
	}
	if rng.Intn(3) == 0 {
		b.Decision = fmt.Sprintf("Decision: step %d", step)
	}
	if i == 2 {
		b.ID, b.Type = fmt.Sprintf("%s-PR-%d", prefix, i+1), "pr"
	}
	return b
}

// TestPropMergeForgeCardsHistory checks State.MergeForgeCards across generated histories of
// demo/local card insertions and remote forge syncs for consistency with a reference model. The model's
// prune and keep rules restate the production rules, so TestMergeForgeCardsSyncRules pins them with
// literal histories; its decision rule (refDecision) is written from the scenario.
// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestPropMergeForgeCardsHistory(t *testing.T) {
	var assertionsRun int
	branchHits := map[string]int{}

	seededDemos := []BoardCard{
		{ID: "ATEAM-1", Number: 1, Title: "Universal CLI lifecycle hooks (Claude, Codex, Gemini) <5ms", Column: "done", Type: "epic", Agent: "gemini", Branch: "gemini/universal-hooks", Milestone: "v0.1 Foundation", Forge: "github"},
		{ID: "ATEAM-2", Number: 2, Title: "2-Tool multiplexed MCP server (ateam_state, ateam_task) <300 tokens", Column: "done", Type: "issue", Agent: "gemini", Branch: "gemini/mcp-server", Milestone: "v0.1 Foundation", Forge: "github"},
		{ID: "ATEAM-3", Number: 3, Title: "OpenSpec spec:queue / spec:check & Dual-Forge (GitHub + Gitea) sync", Column: "done", Type: "issue", Agent: "gemini", Branch: "gemini/openspec-gitea", Milestone: "v0.1 Foundation", Forge: "github"},
		{ID: "ATEAM-4", Number: 4, Title: "Agentic benchmark suite (Coding Discipline + Handoff Continuity tiers)", Column: "done", Type: "issue", Agent: "claude", Branch: "claude/bench-suite", Milestone: "v0.1 Foundation", Forge: "github"},
		{ID: "ATEAM-5", Number: 5, Title: "Cross-repo automatic PR merge-check & dual-forge webhook enforcement", Column: "done", Type: "issue", Agent: "gemini", Branch: "gemini/dual-forge-webhooks", Milestone: "v0.2 Rollout", Forge: "gitea"},
	}

	prop := func(seed int64, steps uint8) bool {
		rng := rand.New(rand.NewSource(seed))
		numSteps := int(steps%12) + 3 // 3..14 steps per history

		var st State
		var refCards []BoardCard
		refIsDemo := make(map[string]bool)

		for step := 0; step < numSteps; step++ {
			op := rng.Intn(4)
			switch op {
			case 0: // Insert legitimate local ATEAM-* card (including cards that reuse a demo title or branch)
				id := fmt.Sprintf("ATEAM-LOCAL-%d", rng.Intn(4)+1)
				title := fmt.Sprintf("Local %d", step)
				branch := ""
				if step%2 == 0 {
					title = "Universal CLI lifecycle hooks (Claude, Codex, Gemini) <5ms"
					branch = "gemini/universal-hooks"
				}
				card := BoardCard{ID: id, Title: title, Branch: branch, Column: "backlog", Forge: "local", HoldReason: "hold-local"}
				st.Cards = append(filterOutID(st.Cards, id), card)
				refCards = append(filterOutID(refCards, id), card)
				delete(refIsDemo, id)
			case 3: // Insert legacy demo ATEAM-1..5 card (must be pruned on next MergeForgeCards)
				card := seededDemos[rng.Intn(len(seededDemos))]
				st.Cards = append(filterOutID(st.Cards, card.ID), card)
				refCards = append(filterOutID(refCards, card.ID), card)
				refIsDemo[card.ID] = true
			case 1, 2: // Sync remote forge batch (prunes legacy demo cards & stale same-forge cards; preserves local & other-forge cards)
				forgeName := "github"
				prefix := "gh"
				if op == 2 {
					forgeName = "gitea"
					prefix = "gt"
				}
				batchSize := rng.Intn(4)
				var batch []BoardCard
				batchByID := make(map[string]BoardCard, batchSize)
				for i := 0; i < batchSize; i++ {
					b := genSyncCard(rng, forgeName, prefix, step, i)
					batch = append(batch, b)
					batchByID[b.ID] = b
				}
				var nextRef []BoardCard
				seenRef := make(map[string]bool)
				for _, prev := range refCards {
					if refIsDemo[prev.ID] {
						delete(refIsDemo, prev.ID)
						continue
					}
					if b, ok := batchByID[prev.ID]; ok {
						if b.HoldReason == "" && prev.HoldReason != "" {
							b.HoldReason = prev.HoldReason
						}
						b.Decision = refDecision(prev, b, branchHits)
						nextRef = append(nextRef, b)
						seenRef[prev.ID] = true
						continue
					}
					if strings.HasPrefix(prev.ID, "ATEAM-") || prev.Forge == "" || prev.Forge == "local" || prev.Forge != forgeName {
						nextRef = append(nextRef, prev)
						seenRef[prev.ID] = true
					}
				}
				for _, b := range batch {
					if !seenRef[b.ID] && !refIsDemo[b.ID] {
						nextRef = append(nextRef, b)
						seenRef[b.ID] = true
					}
				}
				st.MergeForgeCards(batch, ForgeProvider(forgeName))
				refCards = nextRef
			}

			if len(st.Cards) != len(refCards) {
				return false
			}
			for i, gotCard := range st.Cards {
				w := refCards[i]
				if w.ID != gotCard.ID || w.Title != gotCard.Title || w.Column != gotCard.Column || w.HoldReason != gotCard.HoldReason || w.Decision != gotCard.Decision {
					return false
				}
			}
			assertionsRun++
		}
		return true
	}

	cfg := &quick.Config{
		MaxCount: 100,
		Rand:     rand.New(rand.NewSource(1320)),
	}
	if err := quick.Check(prop, cfg); err != nil {
		t.Fatalf("MergeForgeCards property failed: %v", err)
	}
	if assertionsRun < 300 {
		t.Fatalf("assertion activation check failed: only %d step assertions executed, want >= 300", assertionsRun)
	}
	for _, b := range []string{"read", "marker cleared", "marker written", "marker kept", "pr dropped", "unread or closed kept", "read and dropped"} {
		if branchHits[b] == 0 {
			t.Fatalf("decision branch %q never reached: %v", b, branchHits)
		}
	}
}

func filterOutID(cards []BoardCard, id string) []BoardCard {
	var out []BoardCard
	for _, c := range cards {
		if c.ID == id {
			continue
		}
		out = append(out, c)
	}
	return out
}
