# Tasks: codex-trust-linked-worktrees-529

## 1. Approval

- [x] 1.1 Owner approves the proposal (`Approved-by: Coby Leuschke (2026-12-01) sha256:19009bcf1e3b`, recommended options).

## 2. Implementation

- [x] 2.1 Main-checkout lookup. Premise: `internal/bootstrap/codextrust.go:42-58` builds one prefix from `filepath.Abs(root)`; `mainCheckout` at `internal/bootstrap/bootstrap.go:1077` returns root for a main checkout or non-git dir, the main checkout for a linked worktree, "" when unreadable. Accept: a real `git worktree add` worktree whose main checkout's keys cover all four events → `trusted`, no warning; neither path → `untrusted`, warning names the worktree's path; keys under the worktree's own path → `trusted`; `task mutate:check` detection with the main-checkout prefix dropped. Done at dc5cf0c: `TestCodexHookTrustLinkedWorktree` (real `git worktree add`; main keys, own keys, events split across both, main partly trusted, neither, main checkout itself, unreadable `commondir`); `task mutate:check` detection for the lookup disabled (`false &&`) and for the event dropped from the prefix.
- [x] 2.2 Spec delta (this change's `specs/harness/spec.md`), `docs/adoption.md:97` and `:288`.
- [x] 2.3 Live `ateam doctor` from this branch in this worktree recorded on the PR, or named skipped with the reason (decision 4). Skipped: at dc5cf0c `~/.codex/config.toml` still trusts no ateam path, so `ateam doctor` here reads `untrusted` correctly and proves nothing about the fix.
- [x] 2.4 `task verify`, `ateam doctor --check`, `ateam bench --selftest`. Done at dc5cf0c: `task verify` exit 0 (incl. `bench --selftest`), `ateam doctor --check` exit 0.

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so. Done: codex (gpt-6-astra, high) APPROVE at 9ea7848; branch already contained main; archived on the coordinator's release.
