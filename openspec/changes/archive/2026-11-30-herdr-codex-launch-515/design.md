# Design: herdr-codex-launch-515

Drafted by claude (claude-opus-5-5, high), following the read-only design skill, from #515. Line numbers are at `fffd201`.

## Context

- `.agents/hosts/herdr.toml:14`: the `[launch] tool` text gives codex only `-m M -c model_reasoning_effort=E`, so codex starts at its defaults (on-request approvals, `workspace-write`, no network). A gate file (`scripts/gate-files.sh`, protocol § 4).
- `.agents/hosts/herdr.toml:10-11`: the new pane opens in the requester's checkout; `--env ATEAM_ROLE=review` keeps the reviewer off its lease.
- C360Studio/semsource `.agents/hosts/herdr.toml` (merged with semsource#486) carries the live-run workaround: `-a never -s workspace-write -c sandbox_workspace_write.network_access=true --add-dir C --add-dir R/.worktrees --add-dir R/.ateam --add-dir <go env GOCACHE> --add-dir <go env GOMODCACHE>`, with `C` the absolute `git rev-parse --git-common-dir` and `R` its parent. The issue confirms notify reached the herdr socket from that sandbox on two rounds.
- `codex --help` (codex-cli 0.171.0 here): `-a never` returns failures to the model; `--add-dir` adds writable roots; `--dangerously-bypass-hook-trust` runs hooks with no persisted trust.
- `internal/bootstrap/codextrust.go:17-66` (`CodexHookTrust`, #311): `trusted`, `untrusted` with a warning naming the hooks path, or `not checked: …` (no codex hooks in the checkout, no config, invalid TOML). Its only caller is doctor (`cmd/ateam/main.go:702`), as a warning.
- `cmd/ateam/reviewlaunch.go:233-245`: with a manifest, `review request` picks the reviewer (`:234`), then refuses a launch naming `{return_to}` with none known (`:239-245`; `--dry-run` downgrades it to a warning). The trust check would sit beside it.
- herdr 0.9.5 reports `interactive_ready: true` and `agent_prompted` while codex shows its hooks-trust dialog; the prompt is lost (#515).
- PR #518 (#514) makes `{prompt}` `$review-pr <n>` for codex; PR #520 (#516) edits the finish line of `herdr.toml:14` (`{notify}`, `--from <new pane id>`). Both merge before this; this change does not touch either part.

## Goals / Non-Goals

- **Goals:** a codex reviewer launched by the herdr manifest runs without asking the owner per step, and never silently loses its prompt to the hooks-trust dialog.
- **Non-Goals:** the codex prompt prefix (#514); the notify command and `--from` (#516); Enjoy and T3 Code codex launches (no dialog or flag problem reported there); a per-repository extra-directories setting.

## Decisions

### D1. Where the codex sandbox flags come from

- **A (recommended): the herdr `[launch] tool` text**, as semsource runs it: `-a never -s workspace-write -c sandbox_workspace_write.network_access=true --add-dir C --add-dir R/.worktrees --add-dir R/.ateam`, plus `--add-dir <go env GOCACHE> --add-dir <go env GOMODCACHE>` when `go` is on `PATH`. The launching agent resolves `C`, `R` and the caches in its own shell, as it already resolves `<new pane id>`. Cost: one manifest line (gate file). Blast radius: codex under herdr. Forecloses nothing.
- **B: ateam computes the paths into a new `{codex_flags}` placeholder.** Deterministic paths, but new code and an exported placeholder; the launch already depends on the agent following text, so it removes no failure class.
- **C: A plus an `extra_dirs` key in `.agents/ateam.json`.** No caller needs it today: the Go caches are the only extra and `go` on `PATH` covers them. Skipped.
- **Adopter seam:** an adopter copying `herdr.toml` gets the flags. A non-Go repository whose tests write elsewhere sees those writes fail back to codex (`-a never`), never a prompt; the reviewer reports them as unavailable checks.

### D2. The prompt lost to the hooks-trust dialog

- **A (recommended): `ateam review request` refuses a codex reviewer under herdr while `CodexHookTrust` reads `untrusted` for the requester's checkout**, before any pane opens: exit 2 naming the checkout and both ways out (run `codex` there once and approve its hooks, or rerun with a non-codex `--reviewer`). `--dry-run` prints it as a warning and exits 0, as the `{return_to}` check does. Cost: about 15 lines and tests; reuses #311's detector. Blast radius: herdr with a codex reviewer only; `trusted` and every `not checked` status pass.
- **B: launch text reads the pane after `herdr agent prompt`** (`herdr agent read`) and resends once the dialog clears. No code, but it matches codex's screen wording, which changes between releases, and herdr's readiness already misreported the dialog once.
- **C: open the reviewer pane in the main checkout `R` (`herdr pane split --cwd R`).** Fewer dialogs (one trusted checkout instead of one per worktree), but it changes where every agent's reviewer starts and still needs A's check for an untrusted `R`. Could follow as its own issue.
- **Not offered: `--dangerously-bypass-hook-trust`.** The pane opens in the PR author's checkout, so it would run hooks the pull request under review may have edited, unvetted.
- **Adopter seam:** a herdr user with a codex reviewer is told, before any pane opens, which checkout to trust. Doing nothing in a trusted checkout changes nothing.

### D3. Live proof

- **A (recommended): one live codex review launch under herdr from this branch**, after #514 and #516 have merged into it, before ready-for-review. This run is in Enjoy, so the owner starts it from a herdr pane with `ateam review request --dry-run` then the printed tool text. Cost: one paid codex review run and owner time. It is the first run where all four milestone fixes meet.
- **B: unit tests only.** No owner time; the first live run becomes the next real codex review under herdr, which fails in front of a real PR if a flag is wrong.

## Risks / Trade-offs

- `-a never` with network on lets a reviewer reading untrusted PR text reach the network without asking; it already holds the forge token through `gh`, and `workspace-write` still confines writes to the named roots.
- The trust check reads key presence only (`codextrust.go:43-44` shortcut), so a hooks file edited after trust reads `trusted` and the dialog can still appear; a check that runs before Codex has any config (`not checked: no …config.toml`) also passes.
- `R` as the parent of the common dir is the main checkout for a normal clone; a bare-repository layout has no `R/.worktrees`, and codex then rejects or ignores that `--add-dir`.

## Migration Plan

None: an adopter's own herdr manifest keeps working; copying the new one adds the flags.

## Open Questions

- **Q1 (owner ruling): D1, where the flags come from.** Recommended: A, the manifest text.
- **Q2 (owner ruling): D2, how to handle the trust dialog.** Recommended: A, refuse before launch, naming the checkout.
- **Q3 (owner ruling): D3, live proof.** Recommended: A, one owner-started launch from this branch.
