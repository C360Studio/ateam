# Tasks: agy-session-identity-540

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 `resolveAgentFromEnv` (`internal/state/state.go:686`): a non-empty `ANTIGRAVITY_AGENT` returns `agy`, after the Gemini check. Accept: with the other host variables cleared, `ANTIGRAVITY_AGENT=1` → `agy`; with `ATEAM_AGENT=codex` too → `codex`; unset → unchanged; `task mutate:check` `detection` with the lookup removed.
- [ ] 2.2 `ResolveEnvSessionID` (`internal/state/state.go:1374`): append `ANTIGRAVITY_CONVERSATION_ID`. Accept: alone → its value; with `ATEAM_SESSION_ID` → that one; a CLI `ateam state handoff` under both Antigravity variables writes `agy@<branch>` with that session id and prints no `without a session id` warning; `task mutate:check` `detection`.
- [ ] 2.3 Prune test: under `ANTIGRAVITY_AGENT=1` and no `--agent`, a finished clean `agy/<topic>` worktree is `would remove` and a finished clean `gemini/<topic>` is `kept gemini/<topic>: owned by gemini`.
- [ ] 2.4 Docs and templates: add `agy/<topic>` (`agy/…`, `agy/*`, `agy/`) to the lists in `AGENTS.md:100`, `.agents/protocol.md:16,32`, `.agents/skills/pickup/SKILL.md:17,25`, `docs/daily-use.md:44`, `internal/bootstrap/templates.go:722,724`, `internal/bootstrap/reviewrecord.go:25,27`; one line in `docs/model-review.md` beside line 56. Check `AGENTS.md` stays under 24,000 bytes and doctor parity holds.
- [ ] 2.5 Spec delta (this change's `specs/harness/spec.md`).
- [ ] 2.6 `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
