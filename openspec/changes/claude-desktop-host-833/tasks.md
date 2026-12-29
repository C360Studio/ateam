# Tasks: claude-desktop-host-833

## 1. Approval

- [x] 1.1 Owner approves `proposal.md`, `design.md` and the spec delta (D1–D5). This change adds a gate file (`.agents/hosts/claude-desktop.toml`), so the owner approves it, not a judge.

## 2. Implementation

- [x] 2.1 D1 `detectHost` and its comment. Accept: `TestDetectHost` rows for both variables set, each one missing or another entrypoint (`cli`), with `ENJOY_MCP_ENDPOINT`, `HC_TERMINAL_ID` or a herdr pane also set (the existing host wins), and `ATEAM_HOST`; `task mutate:check` `detection` on the guard.
- [x] 2.2 D2 `.agents/hosts/claude-desktop.toml` (gate file). Accept: the shipped-manifest test covers it: codex command with model, effort, sandbox, network and writable roots; no `{return_to}` in the launch; notify names both session kinds; `ateam doctor` prints no host warning.
- [x] 2.3 D3 `.agents/skills/coordinate/SKILL.md` and its template in `internal/bootstrap`. Accept: `ateam doctor --check` parity and the coordinator template tests pass, with a test holding the new host wording.
- [x] 2.4 D4 `docs/hosts.md`: support table, detection table, a short desktop section with the limits.
- [x] 2.5 `task verify` and `ateam doctor --check`; quote `scripts/gate-files.sh <pr> <sha>` in the handoff.
- [ ] 2.6 D5 live check on the owner's yes; record what ran and what did not on the pull request.
- [x] 2.7 Review round 1 (`6b04b8c`): the re-review text names `--from <reviewer session>` on the decline command too, since a resumed codex reviewer inherits the requester's session id. Accept: `TestRereviewCommandsRunWithInheritedSession` runs both printed commands after each verdict; the self-send refusal stays.
- [x] 2.8 Review round 2 (`570f3c1`): the round 1 test keeps the record path as one argument. Accept: `go test ./cmd/ateam` passes with a `TMPDIR` holding a space.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then ask for the owner's `gate-change-approved` at the live head.
