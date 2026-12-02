# Design: codex-trust-hooks-list-552

Drafted by claude (opus, high), following the read-only design skill, from #552. Line numbers are at `eed3077`. Probes ran codex-cli 0.172.0 on this machine, on 2026-12-02.

## Context

- `internal/bootstrap/codextrust.go:17-71` `CodexHookTrust(root)`: `not checked` when `.codex/hooks.json` lacks the ateam hooks (`:19`), the home dir is unknown (`:23`), the config is missing (`:27`) or invalid TOML (`:35`); otherwise one `hooks.state` key prefix per event under this checkout's or, via `mainCheckout` (`internal/bootstrap/bootstrap.go:1076`), the main checkout's `.codex/hooks.json` (`:45-47`). `:48-49` the `// shortcut:` this issue retires: key presence only, so a revoked approval reads `trusted`.
- Callers: `cmd/ateam/main.go:713` (doctor, warnings only); `cmd/ateam/reviewlaunch.go:158` `var codexHookTrust` (tests swap it), read at `:296` by `launchBlockers` (`:286`), which refuses only on `status == "untrusted"` and drops the warnings (`status, _ :=`). `:251` the one call, after a reviewer is chosen.
- Tests: `internal/bootstrap/codextrust_test.go:14` (table on config text), `:93` (real `git worktree add`); `cmd/ateam/codextrust_test.go:15` (doctor JSON, `PATH` emptied); `cmd/ateam/reviewlaunch_test.go:1081` (stubs `codexHookTrust`).
- Specs: `openspec/specs/model-review/spec.md:526` *Codex reviewer launch under herdr* (scenarios *Untrusted checkout* `:537`, *Trusted checkout or another reviewer* `:543`); `openspec/specs/harness/spec.md:1227` *Doctor reports Codex project hook trust*.
- Docs: `docs/adoption.md:97` (doctor checks presence, "not its hash"), `:312` (the refusal fires "while `ateam doctor` would report … untrusted").
- Probe, `codex app-server` over stdio, `initialize` → `initialized` → `hooks/list {"cwds":[<dir>]}`:
  - Round trip 0.10-0.16 s warm and with an empty `CODEX_HOME`; exit on stdin close in 0.01 s.
  - Each project hook: `key`, `eventName`, `sourcePath`, `source: "project"`, `enabled`, `trustStatus`. Seen values: `trusted`, `untrusted` (no state entry), `modified` (wrong `trusted_hash`). `enabled = false` in the state entry lists `enabled: false, trustStatus: trusted`.
  - In this linked worktree codex lists the main checkout's `.codex/hooks.json` as `sourcePath` and key, so codex already does the #529 mapping itself.
  - A directory with no `[projects."<dir>"] trust_level = "trusted"` lists **no** project hooks, so an empty list means codex would ask about the folder first.
  - Invalid `config.toml` returns `errors: [{path, message}]` and no hooks. An unknown method returns JSON-RPC error `-32600`.
  - Every start writes `installation_id`, `logs_2.sqlite`, `state_5.sqlite` and lock files into `CODEX_HOME`, and emits `account/updated` (it reads the login).

## Goals / Non-Goals

**Goals:** `ateam review request` under herdr refuses a codex reviewer whenever codex would show a trust dialog, including an approval a hooks edit revoked (`modified`) and a folder codex has not trusted.

**Non-goals:** computing codex's hash ourselves; symlinked checkouts (#311 OQ2, still matched as written in the fallback); changing `.agents/hosts/` (gate files); a long-lived app-server.

## Decisions

**D1. Where the trust answer comes from at launch.**
- **(a) Recommended:** ask codex (`hooks/list` for the checkout), and fall back to today's `config.toml` read when codex cannot answer: not on `PATH`, start or exit failure, timeout (D4), a JSON-RPC error (method gone), `errors` non-empty, or a project hook missing `trustStatus` or `enabled` (shape changed). Cost: ~80 lines (exec, three newline-delimited JSON messages, decode) in `codextrust.go`; no new dependency. Blast radius: the launch only (D2). Forecloses nothing: today's read stays the floor, so a codex protocol change makes the check no worse than today.
- **(b)** Ask codex only; report `not checked: <why>` when it cannot answer, which never refuses. Same cost minus nothing; a protocol change silently drops the refusal.
- **(c)** Keep the config read and recompute `trusted_hash`. Codex does not document which bytes it hashes; reverse-engineering it breaks on any codex change, unseen.
- *Adopter seam:* none to configure. A launching repository needs `codex` on `PATH` for the stronger check, which a codex launch needs anyway. Doing nothing keeps today's presence check.

**D2. Which commands ask codex.**
- **(a) Recommended:** `ateam review request` only. `ateam doctor` keeps the config read and its shortcut, reworded to point here. Doctor runs in `task verify` on every commit and in CI; starting codex there would write codex's sqlite state into `~/.codex` each run and read the login, to sharpen a warning that never fails `--check`. Cost: doctor and launch can disagree (doctor `trusted`, launch refuses on `modified`); the refusal text then quotes codex's own status, so the disagreement explains itself. One capability (`model-review`) changes.
- **(b)** Doctor too, when `codex` is on `PATH`. One answer everywhere and the shortcut is gone. Cost: ~0.15 s and codex state writes per doctor run on any machine with codex, including agy's sandbox, where `~/.codex` is denied and the call fails into the fallback; touches `harness` as well (`TestDoctorReportsCodexHookTrust` already empties `PATH`, so CI behaviour is unchanged).
- *Adopter seam:* under (a), an adopter who sees doctor say `trusted` and the launch refuse reads codex's status in the refusal and approves the hooks in `codex`.

**D3. What counts as trusted.**
- **(a) Recommended:** every project hook codex lists for the checkout is `enabled` and `trusted`, and each of `session_start`, `user_prompt_submit`, `pre_compact`, `stop` appears among them; an empty list is `untrusted` (codex has not trusted the folder). The issue's rule plus the event check, which catches a folder trusted while `.codex/hooks.json` lost an ateam hook. Any other `trustStatus` value refuses, named as codex printed it.
- **(b)** Only the four ateam events must be enabled and trusted; other project hooks are ignored. Misses a team's own untrusted project hook, which raises the same dialog.
- *Adopter seam:* a team that disables an ateam hook in codex's `/hooks` gets the refusal, naming the event as disabled.

**D4. How long to wait for codex.**
- **(a) Recommended:** 5 s for the whole exchange, then kill codex and fall back (D1). Measured round trip is under 0.2 s; 5 s leaves room for a cold start on a slow disk at the cost of at most 5 s on one launch.
- **(b)** 2 s, doctor's budget for `git`/`ps` (`internal/bootstrap/bootstrap.go:1248`). A slow start then silently takes the weaker fallback.

## Risks / Trade-offs

- The app-server protocol is not documented as stable. D1's fallback bounds the damage to "as good as today"; the refusal and test fixtures quote 0.172.0's shape, so a change shows up as a fallback, not a wrong refusal, except an unknown new `trustStatus` value, which refuses (D3) until ateam learns it.
- Each launch writes codex's own state files once; the launch then starts codex anyway.

## Migration Plan

None: the next binary asks codex at launch. No config, no file format change.

## Open Questions

None beyond D1-D4, each with a recommended option above (owner rulings).
