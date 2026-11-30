# Tasks: notify-host-env-516

## 1. Approval

- [x] 1.1 Owner approves the proposal and design.

## 2. Implementation

- [x] 2.1 `ateam_command` setting (D1). Premise: `internal/state/settings.go:31-39`, `:79-124`. Accept: absent key reads as `ateam`; `scripts/ateam` and `.tools/bin/ateam` parse; a value with a blank, a quote, `$` or a leading `-` fails `parseSettings` and `ateam doctor --check` naming the key; `task mutate:check` detection on the validation. Done: `Settings.AteamCommand`, `Settings.Command()`, `ateamCommandRe` in `internal/state/settings.go`; `TestLoadSettings` cases and `TestLoadSettingsMissingFile`; mutate detection on dropping the check, widening the length bound, and dropping the default.
- [x] 2.2 `{notify}` placeholder (D2). Premise: `cmd/ateam/reviewlaunch.go:110-121`, `:246-253`. Accept: with `ATEAM_HOST=herdr` and `ateam_command: scripts/ateam`, a manifest tool holding `{notify}` expands to `ATEAM_HOST=herdr scripts/ateam review notify`; with no settings file it expands to `ATEAM_HOST=<host> ateam review notify`; an invalid settings file exits 2 naming it; `task mutate:check` detection on the host and the command. Done: `notifyCommand` and the `{notify}` entry in `cmd/ateam/reviewlaunch.go`; `TestReviewerNotifyCommand`; mutate detection on dropping the host, ignoring the setting, dropping the placeholder, and ignoring a settings error.
- [x] 2.3 Re-review text (D4). Premise: `cmd/ateam/reviewlaunch.go:303`, `:436-443`. Accept: both notify commands in the sent text start with `ATEAM_HOST=<host> <ateam command> review notify`; `task mutate:check` detection. Done: `rereviewText` takes the prefix; `TestReviewerNotifyCommand/re-review_text`, `TestReviewRequestRereview`; mutate detection on a bare decline command.
- [x] 2.4 Manifests (D2, D3). Premise: `.agents/hosts/enjoy.toml:12`, `herdr.toml:14`, `t3code.toml:19`. Accept: each launch tool names `{notify}` and no literal `ateam review notify`; herdr's finish line names `--from <new pane id>`; a test expands each shipped manifest and checks both. Done: three manifests; `TestReviewerNotifyCommand/shipped-*`.
- [x] 2.5 Spec deltas, `docs/adoption.md` (team settings row; host manifest placeholder and notify paragraph), `.agents/skills/review-pr/SKILL.md:35` herdr sentence if D3 lands; `task verify`, `ateam doctor --check`, `ateam bench --selftest`. Done: see the PR for evidence.

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit; on the coordinator's message merge `main`, then ask the owner for gate-change approval at the live head, last. Done: approving record at e81ab18 (codex gpt-6-astra high); main 0115e95 merged first (428b2a1, none of the PR's files); archived here; gate-change approval owed by the owner at the live head.
