# Design: gate-instruction-docs-606

## Context

Read this session at `17fb68e`:

- `internal/review/gate.go:837-847` — `gateIsDoc`: a `.md` name, or an `openspec/` `.yml`/`.yaml`/`.json` name, is a document unless under `.claude/agents/`, `.agents/contracts/`, `.agents/skills/review-pr/` or `.claude/skills/review-pr/` (#325, #467). Callers: `gateCodeNames` (`:862-870`, decides code PR, the awaiting probe and the review requirement), `gateCommitAllowed` (`:889`, `:899`, which commits after the record keep it valid).
- `internal/state/commitstatus.go:646-653` — `statusIsDoc`, a copy "of gateIsDoc" added in #414 (`ee725ee`); callers `:602`, `:620` decide whether `ateam/review-record` carries a record forward to the head. `internal/state` already imports `internal/review` (`commitstatus.go:23`), so the copy is not needed to avoid an import cycle.
- `.agents/contracts/reviewer.md:3` — the reviewer reads `AGENTS.md` and protocol §§ 1-4. `.gemini/settings.json:3` makes Gemini load `AGENTS.md`; Codex and Gemini also load nested `AGENTS.md`, and Claude loads `CLAUDE.md` in the directories it reads.
- Text listing the exclusions: `.agents/protocol.md:89`, `.agents/rules-index.md:41`, `internal/bootstrap/templates.go:765,767` (the rows `ateam init` writes), `docs/model-review.md:138`, `openspec/specs/model-review/spec.md:440`, `openspec/specs/harness/spec.md:503`.
- Tests that pin today's family: `internal/review/gate_test.go:621`, `:1319`; `internal/state/commitstatus_test.go:216`. No test calls `gateIsDoc` directly.
- `git ls-files '*.md'` at `17fb68e`: instruction files are root `AGENTS.md`, `CLAUDE.md`, `.agents/protocol.md`, `.agents/rules-index.md`, `.agents/README.md`, `.agents/contracts/*`, `.agents/skills/*/SKILL.md`, `.claude/skills/*/SKILL.md`; no nested `AGENTS.md` or `CLAUDE.md`.
- In flight: #626 (#604/#603), #627 (#605), #628 (#593) edit `internal/review/gate.go` and merge first; none edits `gateIsDoc` or the two Requirements this change modifies (they ADD Requirements).

## Goals / Non-Goals

Goals: every file an agent loads as its instructions is code to the merge gate and to the review-record status, so a change to it needs a review and invalidates an earlier one. Non-goals: the gate-file list (#607); the dormant `ateam review check`, which has no classifier (`docs/model-review.md:138`).

## Decisions

**D1. The family.**
- A (recommended): code when the base name is `AGENTS.md` or `CLAUDE.md` at any depth, the path is `.agents/protocol.md` or `.agents/rules-index.md`, or it is under `.claude/agents/`, `.agents/contracts/`, `.agents/skills/` or `.claude/skills/` (the last two subsume the `review-pr` entries). Cost: one function. Blast radius: every PR touching those files needs `implemented-by:`/`reviewed-by:`; a post-approval edit to them needs a new record. Forecloses: unreviewed edits to a nested instruction file.
- B: exactly the issue's list, root files only. Same cost; leaves a nested `AGENTS.md` (loaded by Codex and Gemini) or `CLAUDE.md` (loaded by Claude) as a document, a fourth instance of the invariant in an adopter that uses them.
- Checked and kept documents: `.agents/README.md` (adapter guide, loaded by no host), `docs/**`, `openspec/**` (including `openspec/config.yaml`, read by the design skill; proposal approval and spec-check guard it), `GEMINI.md` (Gemini is pinned to `AGENTS.md`, `internal/bootstrap/bootstrap.go:839`). Already code by suffix: `.gemini/commands/*.toml`, `.codex/*`, `.agents/hosts/*`.
- Adopter seam: the gate runs from the `ateam` binary, so upgrading applies D1; a PR editing only `AGENTS.md` or a skill then waits for a review. `ateam init` rewrites the rule row text; doing nothing leaves stale row text but the stricter gate.

**D2. One classifier.**
- A (recommended): export `review.IsDocument(name string) bool` from `gate.go`; `commitstatus.go` calls it and deletes `statusIsDoc`. Cost: a rename and a deletion. Forecloses: the two copies drifting, which here would leave `ateam/review-record` green after an instruction edit the merge check rejects.
- B: edit both copies and add a parity test over a shared table. Cost: two functions and a test that exists only to hold them equal.
- Adopter seam: none; `internal/` is not importable outside this module.

**D3. Spec wording.**
- A (recommended): MODIFY `model-review` *Review record run and the Claude review-pr adapter* to name the family, with a scenario per kind (root file, nested file, skill, protocol, and a non-member that stays a document); MODIFY `harness` *Merge gate and CI workflow enforcement* so its scenario points at that list instead of repeating it. Cost: the harness delta copies a long Requirement whole; its body (478 characters) stays under the 500-character limit. Forecloses: two lists going stale apart.
- B: MODIFY only `model-review`. Leaves `harness/spec.md:503` contradicting it.

## Risks / Trade-offs

- More PRs need a review: the cost the owner accepted on #606 (2026-12-03).
- The archive commit stays documents-only (only `openspec/`), so the Close rule is unchanged; a tidy-up of `AGENTS.md` after approval now needs a fresh record.
- Merge conflicts with #626-#628 in `gate.go`, resolved by merging `main` after they land.

## Migration Plan

None. Open PRs touching these files already carry code and review lines or will gain the requirement at their next `Merge check` run.

## Open Questions

None beyond D1-D3; each names its recommendation, which approval accepts.
