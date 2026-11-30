# Tasks: notify-host-env-516

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design.
      Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 `ateam_command` setting (D1). Premise: `internal/state/settings.go:31-39`, `:79-124`. Accept: absent key reads as `ateam`; `scripts/ateam` and `.tools/bin/ateam` parse; a value with a blank, a quote, `$` or a leading `-` fails `parseSettings` and `ateam doctor --check` naming the key; `task mutate:check` detection on the validation.
- [ ] 2.2 `{notify}` placeholder (D2). Premise: `cmd/ateam/reviewlaunch.go:110-121`, `:246-253`. Accept: with `ATEAM_HOST=herdr` and `ateam_command: scripts/ateam`, a manifest tool holding `{notify}` expands to `ATEAM_HOST=herdr scripts/ateam review notify`; with no settings file it expands to `ATEAM_HOST=<host> ateam review notify`; an invalid settings file exits 2 naming it; `task mutate:check` detection on the host and the command.
- [ ] 2.3 Re-review text (D4). Premise: `cmd/ateam/reviewlaunch.go:303`, `:436-443`. Accept: both notify commands in the sent text start with `ATEAM_HOST=<host> <ateam command> review notify`; `task mutate:check` detection.
- [ ] 2.4 Manifests (D2, D3). Premise: `.agents/hosts/enjoy.toml:12`, `herdr.toml:14`, `t3code.toml:19`. Accept: each launch tool names `{notify}` and no literal `ateam review notify`; herdr's finish line names `--from <new pane id>`; a test expands each shipped manifest and checks both.
- [ ] 2.5 Spec deltas, `docs/adoption.md` (team settings row; host manifest placeholder and notify paragraph), `.agents/skills/review-pr/SKILL.md:35` herdr sentence if D3 lands; `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit; on the coordinator's message merge `main`, then ask the owner for gate-change approval at the live head, last.
