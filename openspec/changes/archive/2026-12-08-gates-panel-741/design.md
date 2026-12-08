# Design: gates-panel-741

Drafted by claude (opus, medium) with the design skill, in the developer run that claimed #741 (no separate architect run).

## Context

Opened in this session at `origin/main` 4fd2db1:

- `/api/state` returns `DashboardPayload` with `State` (cards) and `Sessions` (`internal/web/server.go:38-48`), built per load in `buildDashboard` (`server.go:320-341`). The board loads it on mount (`ui/src/routes/+page.svelte:382-389`); Current Ops is the strip at `+page.svelte:459`, the tabs follow at `+page.svelte:577`.
- `BoardCard` already carries `Labels`, `HeadSHA`, `Rejections` and `RoundsContinue` (`internal/state/state.go:583-612`). `ateam review request` stops at `len(Rejections) >= 3 && RoundsContinue != len(Rejections)` (`cmd/ateam/reviewlaunch.go:404`).
- PR comments are read only for open PRs whose branch has a local worktree (`internal/state/forge.go:719-754`), into `setPRComments` (`forge.go:229-238`); open issues' comments come with `gh issue list` (`forge.go:640-683`), closed issues skip them (`forge.go:684`). `parseIssueComments` keeps bodies only (`forge.go:300`); gh's comment objects also carry `url` and `createdAt` (checked with `gh issue view 478 --json comments`).
- Each worktree's changes, with `approval.current` (the digest `spec-queue` prints) and OPEN-Q caveats, come from `ScanWorktreeChanges` (`internal/state/openspec.go:495-505`) through `/api/openspec` (`server.go:773-796`); the OpenSpec tab marks `openQ` rows in `specPanelRows` (`ui/src/lib/board.ts:133-149`) and offers Approve there.
- `WorktreeSession` carries path, branch and handoffs with their goal (`internal/state/sessions.go:11-31`); #273 fenced handoff text into an agent-written region.
- `touchedChanges` diffs a branch from its merge base with the base ref using `--name-only -M`, which drops a rename's old path (`internal/state/commitstatus.go:268-293`). The gate-file list is one line, `readonly gate='…'`, in `scripts/gate-files.sh:30`; the script checks both rename paths (`:131`), recognizes an approval at a comment's start (`:152`) and accepts a prefix of the head (`:161-162`).
- The developer contract opens every handoff Goal with its wake-up reason (`.agents/contracts/developer.md:23`). The judge contract asks for the question and answer in one comment but fixes no shape (`.agents/contracts/judge.md:7`); recent rulings open with `Question:` and carry a `Ruling:` line (PR #747 comments 7533095660, 7533217649). `judge.md` ships to adopters by embedding (`internal/bootstrap/embedded.go:15`).

## Goals / Non-Goals

Goals: one read-only panel listing each waiting owner gate the issue names, each with a link, and recent judge rulings.

Non-goals: writes, new endpoints, reading closed items' comments, coordinator changes.

## Decisions

### D1. Where the gate list is assembled

- **(a) Recommended: in `board.ts`, from what the board loads.** A pure `ownerGates(cards, sessions, worktreeChanges)` returns rows `{kind, title, link, facts, agentText}` for: an OPEN-Q change (digest from `approval.current`), a `question` handoff (D4), gate files owed (D3), a card labelled `status:needs-decision` or `status:blocked`, and a PR at the round limit (the rule at `reviewlaunch.go:404`, restated). The panel loads `/api/openspec` beside `/api/state`, reusing `specPanel.load`. Server additions are only the facts below. Cost: ~60 lines TS, ~70 lines Go. Forecloses nothing.
- (b) A Go `OwnerGates` sent as `gates` in `/api/state`. One home for the rules, but it scans every worktree's `openspec/` on every state load and has no other caller today.

Adopter seam: the round-limit rule now lives in two places; a test pins both to the same three-rejection fixture.

### D2. Where the panel sits

- **(a) Recommended: a `GatesPanel.svelte` section between Current Ops and the tabs**, always rendered, "Nothing is waiting on you." when empty, rulings in a second list below the gates.
- (b) A fourth tab. Cheaper layout, but a gate is unseen until the tab is opened, which defeats a watch view.

### D3. Gate files owed

- **(a) Recommended: from git and the forge, with `scripts/gate-files.sh`'s own semantics** (judge ruling, PR #750 comment 7534293258). For each open PR card whose branch has a local worktree, the server computes changed paths at the card's `HeadSHA`, never the worktree head (an unpushed commit must not change the file set), against its merge base with `origin/<default>`, listing both the old and new path of a rename (`git diff --name-status -M`, as the script reads `filename` and `previous_filename`, `scripts/gate-files.sh:131`), and matches them against the pattern read from the repository's `readonly gate=` line (`gate-files.sh:30`). A missing head object or base, a missing script or unparseable pattern, or a failed read sets `GateFilesUnknown`, shown as "gate files not checked", never an empty list. `setPRComments` adds `GateApprovedSHA` with the script's recognition (`gate-files.sh:152`): a comment whose body, after leading whitespace, begins `gate-change-approved: ` followed by 7–40 hex characters not followed by a letter or digit, lowercased, the newest such comment winning; a later line of an ordinary comment never counts. A known gate-file row clears only when the `gate-change-approved` label is on and `HeadSHA` starts with `GateApprovedSHA` (`gate-files.sh:161-162`). The row shows the live head and whether the newest review record approves, since the contract asks for the yes last.
- (b) Copy the pattern into Go with a pinning test: drifts from an adopter's edited script.
- (c) Parse the developer's `blocked` handoff: agent prose, and it names no head reliably.

### D4. Developer questions

- **(a) Recommended: the worktree's newest handoff whose Goal opens with `question`** (case-insensitive, then `:` or space). Facts: branch, PR link from the card on that branch. The goal renders only inside an agent-written box, as #273 does.
- (b) Also every `blocked` handoff: shows owner-owed actions too, but duplicates D3 rows and widens the list beyond the issue.

### D5. Judge rulings

- **(a) Recommended: comment shape `Question:` first line plus an unfenced `Ruling:` line, made binding in `judge.md`.** Sync records `Rulings []Ruling{Question, Ruling, URL, At}` per card from comments it already reads (open issues, open PRs with a local worktree), kept like the review fields on an unread sync. The panel shows the newest ten by `At`, states that scope, and renders question and ruling text as agent-written.
- (b) The same recognition with no contract sentence: works on today's comments, but nothing keeps judges to it.
- (c) Also read closed items' comments: complete history, at extra forge calls on every sync.

Adopter seam: an adopter's own judge prompt that skips the shape shows no rulings; gates are unaffected.

## Risks / Trade-offs

- Comments are read only where sync reads them, so a gate or ruling on a PR without a local worktree is missing; the panel says which items it covers.
- Proposal digests come from disk, as `spec-queue` in that worktree prints them, so uncommitted edits show their digest.
- One extra git diff per worktree per load, off the hook path.

## Migration Plan

None: additive fields and UI. Older boards ignore them.

## Open Questions

None beyond D1–D5 (recommended options marked). Judge ruling at sha256:3ada71d9cc0f (PR #750 comment 7534293258, codex gpt-6-astra medium) kept D1, D2, D4 and D5 and replaced D3's wording, now written into D3, task 2.1–2.2 and the spec delta.
