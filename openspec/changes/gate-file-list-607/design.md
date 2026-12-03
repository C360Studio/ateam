# Design: gate-file-list-607

## Context

Read this session at `17fb68e`:

- `scripts/gate-files.sh:24` — the one machine-read list: `.agents/review-policy.json`, `scripts/merge-check.sh`, `scripts/gate-files.sh`, `.github/workflows/`, `.gitea/workflows/`, `internal/review/`, `.agents/hosts/`. Both `gate-files.yml` workflows only run the script (`.github/workflows/gate-files.yml:45`); neither holds a copy.
- Prose copies: `AGENTS.md:91` and `.agents/rules-index.md:42` (backticked paths), `.agents/protocol.md:95` (§ 4 *Gate files*, in words), `openspec/specs/harness/spec.md:517` and `:525` (scenario *Gate-file changes wait for the owner*, under the Requirement at `:496`). `internal/bootstrap/templates.go:335` defers to "a path the repository's scripts/gate-files.sh matches", so adopters carry no copy. No test compares any copy with the script today.
- `Taskfile.yml:139-151` — `verify` lists the gates; `.github/workflows/ci.yml:69` (`Required`) runs `task verify` from the pull request's checkout, as do `:58` `task build` and `:60` the PR-built `ateam doctor --check`. `spec:check`, `test:spec` and `bench:selftest` (`Taskfile.yml:47`, `:77`, `:88`) run `go run ./cmd/ateam` from the same tree; `ui:check` runs `ui/package.json:10`.
- `cmd/ateam/review.go:31-32` — `case "gate": return gatecmd.Run(...)`; the file (429 lines) also holds `review compare`, `setup`, `route`, `check`, `whole`. `cmd/ateam/main.go:47` routes `review` to it. `git log -S gatecmd` shows #466 (`39a5302`) moved the gate entry under `internal/review/` and left this dispatch outside.
- `internal/review/gatecmd/gatecmd.go:5-6` — a subpackage because `internal/state` imports `internal/review`. It calls `state.DetectForge` (`:106`, only off Actions: under Actions `:84-97` reads `GITHUB_SERVER_URL`) and `state.ReadToken` (`:117`), plus `state.ForgeConfig`/`ForgeGitea` (`:39-40`, `:115`).
- `internal/state/forge.go:65-104` `DetectForge`, `:107-130` `ParseGitRemote`, `:62` `sshRemoteRe`; the rest of the file (to `:1234`) is board sync. `internal/state/token.go:13-33` `ReadToken`, `WriteToken`, `firstEnv`; `ReadToken` has 15 call sites in `internal/state` and `cmd/ateam/review.go:388`. Tests: `internal/state/token_test.go`.
- `.github/workflows/merge-check.yml` builds `ateam` from the base commit, so none of these files can weaken a pull request's own `Merge check`; they change what judges every later one, which is why `internal/review/` is gated at all.
- `internal/bootstrap/gatefiles_test.go:105` `TestGateFilesCheck`, cases at `:130-131` for `internal/review/` paths.

## Goals / Non-Goals

Goal: every file that decides which gates `Required` runs, or what the merge check reads, waits for the owner; the list lives in one script and every copy is tested against it. Non-goal: gating the code each gate runs (that is ordinary code under review).

## Decisions

**D1. What of `Required` is gated.**
- A (recommended; the issue's fix): add `Taskfile.yml`. Closes dropping a gate wholesale. Cost: one regex name, fixtures. Blast radius: every Taskfile edit (rare: 12 commits in its history touched it, `git log --oneline -- Taskfile.yml`) waits for the owner.
- B: do nothing; review stays the control. Leaves the hole the issue names.
- C: A plus `revive.toml`, `ui/package.json`, `go.mod`. Each can neuter one step (`"check": "true"`), but so can editing any test; gating them blocks routine dependency bumps on the owner. Forecloses nothing; can be added later.
- Adopter seam: none; `ateam init` installs no script (`templates.go:335`).

**D2. The `review gate` dispatch.**
- A (recommended): add `cmd/ateam/review.go` whole. Cost: one name; `review compare/setup/route/check/whole` edits also wait (they are review-gate tools). `main.go:47` stays outside with review as its control: gating it would gate every new command.
- B: split `case "gate"` into its own file and list that. The switch still lives in `runReview`, so a later edit can reroute `gate` without touching the listed file; B buys nothing over A.

**D3. `internal/state` code the gate calls.**
- A (recommended): move `DetectForge`, `ParseGitRemote`, `sshRemoteRe`, `ReadToken`, `WriteToken`, `firstEnv` and the token env names to `internal/review/` (covered by the existing prefix); `internal/state` keeps one-line wrappers so its callers and `ForgeConfig` are unchanged; `gatecmd` calls `internal/review/` directly. Cost: ~70 moved lines, wrappers, moved tests. Blast radius: none at runtime.
- B: list `internal/state/forge.go` and `internal/state/token.go`. One regex edit, but every board-sync change (most of a 1,234-line file) then waits for the owner.
- C: `gatecmd` stops calling `state` and reads the env itself. Duplicates the #160 token names in two places, which can drift.

**D4. Keeping copies in step.**
- A (recommended): a Go test in `internal/bootstrap/gatefiles_test.go` extracts the alternatives from the `gate=` regex and requires the same set, backticked, in `AGENTS.md`'s and `rules-index.md`'s gate-files rows, in protocol § 4 *Gate files* (reworded to name the paths), and in one ADDED `harness` Requirement *One gate-file list*; after PR #626 merges, the old scenario at `spec.md:517` is MODIFIED to cite it instead of listing paths. Cost: one test, a prose rewrite.
- B: test only `AGENTS.md`/`rules-index.md`; the protocol and spec stay prose. Leaves two copies to drift.
- The ADDED Requirement avoids PR #626's edit of the Requirement at `:496`.

## Risks / Trade-offs

- Residual (D1 A): a pull request can still weaken one gate's own code or config (a test, `revive.toml`) in its own `Required`; code review is the control, as today.
- Residual (D2 A): `cmd/ateam/main.go:47` can reroute `review`.
- Under PRs #626-#629, several gate PRs edit `gate-files.sh`, `AGENTS.md` and the harness spec; this one merges after them and merges `main` before asking for the gate approval.

## Migration Plan

None. Implement after #626-#629 merge, so the spec MODIFIED lands on their text.

## Open Questions

None beyond D1-D4, each with its recommendation above.
