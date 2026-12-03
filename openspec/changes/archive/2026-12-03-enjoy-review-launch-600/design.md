# Design: enjoy-review-launch-600

## Context

Read this session at `17fb68e`:

- `.agents/hosts/enjoy.toml:13` — `[launch] tool`: `start_conversation` with `'{prompt}'`, then a blank line and the launch-settings and finish sentences. No sentence says where the skill or contract lives. Header comment `:1-3` marks the file a gate file; `scripts/gate-files.sh:24` lists `.agents/hosts/`.
- `cmd/ateam/reviewlaunch.go:428-440` `reviewPrompt` — `$review-pr <n>` for codex, `/review-pr <n>` otherwise; `:254` passes it as `{prompt}`. Host-neutral; no host knows where its reviewer starts.
- `docs/adoption.md:306` — "Enjoy's `start_conversation` takes no environment or working directory", so the reviewer starts in the project's main folder; `:312` describes the shipped manifests.
- Other hosts start where the harness exists: `.agents/hosts/herdr.toml:31` `hc run --cwd <this checkout's root>` (the requester's worktree); `.agents/hosts/t3code.toml:19` creates `.worktrees/{agent}-review-pr-{pr}` at `{sha}` and starts there; herdr-cli splits the requester's pane.
- `.agents/skills/review-pr/SKILL.md:22` — the reviewer makes its own detached `.worktrees/<agent>-review-pr-<n>` checkout, but only once it has found the skill.
- `cmd/ateam/doctorhosts.go:21-41` `hostManifestRules` (#536): per-host warnings for adopter copies missing a release-required fix; `:47` `checkHostManifests`; test `cmd/ateam/doctorhosts_test.go:16` reads the shipped `enjoy.toml` (`:26`) and asserts no warning on it.
- `openspec/specs/model-review/spec.md:529` scenario *Shipped manifests* (Requirement *Reviewer notify commands name the host*, `:510`) lists per-host launch facts; none for Enjoy's starting folder.
- `git log -S start_conversation -- .agents/hosts/enjoy.toml`: `8079d6c` (#295) and `1113dc0` (#379); neither addressed the starting branch.

## Goals / Non-Goals

Goal: a reviewer Enjoy starts finds the review-pr skill and reviewer contract whatever branch the main project folder has checked out, with no hand-written note. Non-goals: other hosts; reading the base branch's skill when a PR edits it on hosts other than Enjoy.

## Decisions

**D1. Where the fix lives.**
- A (recommended; issue option 2): append one sentence to `enjoy.toml:13` after the launch-settings sentence: "If .agents/skills/review-pr/SKILL.md or .agents/contracts/reviewer.md is missing where you start, or PR {pr} edits it, read it from the default branch with git show origin/HEAD:<path>, and review in the detached .worktrees/{agent}-review-pr-{pr} checkout at {sha} as that skill says." Cost: one sentence, one assertion. Blast radius: every Enjoy reviewer launch; harmless when the files exist. Gate file: yes. Forecloses nothing.
- B (issue option 1): `ateam review request` locates the main checkout (`git rev-parse --git-common-dir`), stats the skill, and appends the line only when it is missing, for hosts flagged as starting there. Cost: a new manifest field or a host name in Go, a git call, two branches with tests. Blast radius: `reviewlaunch.go` (not a gate file). Misses the PR-edits-the-skill case the issue's *Related* note names.
- C (issue option 3): docs sentence only. Cost: one line. Leaves the failure for every adopter whose main folder is on an old branch.
- Adopter seam: `ateam init` never writes `.agents/hosts/` (`doctorhosts.go:11-12`); an adopter's copy keeps the old text until they recopy it. See D2.

**D2. Telling adopters.**
- A (recommended): one `hostManifestRule` for `enjoy`, stale when the launch lacks `origin/HEAD`. Cost: ~4 lines and one test case. Warning only (`doctorhosts.go:43-46`, #536 D3), so a team that deliberately differs is not failed.
- B: release notes only. Adopters who skip them keep the failure.

**D3. Spec and docs.**
- A (recommended): MODIFIED delta of the Requirement at `model-review/spec.md:510` adding an AND line to *Shipped manifests* ("Enjoy's launch names reading the skill and contract from `origin/HEAD`"), a test citing it, and one sentence at `docs/adoption.md:312`.
- B: docs sentence only; the shipped text would then have no spec scenario or test guarding it.

## Risks / Trade-offs

- Not verified on Enjoy live: whether a claude reviewer whose first token is an unknown `/review-pr` still reads the rest of the message. Codex's `$review-pr` is a mention, so the sentence is read. If claude drops it, D1 A still helps codex reviewers and the fix becomes: put the sentence before `{prompt}`. See Open Questions.
- `origin/HEAD` is unset in a clone made without it (`git remote set-head origin -a` repairs it); the sentence names the default branch in words too.
- PRs #626-#632 edit gate files and specs; this one merges after them and merges `main` before asking for the gate approval.

## Migration Plan

None beyond D2's warning.

## Open Questions

- **Q1 (owner ruling).** Sentence after `{prompt}` (recommended: keeps `/review-pr` first so the skill still triggers where it exists) or before it (survives a host that drops text after an unknown command). Recommended: after, and the developer tries one claude launch under Enjoy if one is available and reports the result on the PR.
