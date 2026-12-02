# Tasks: claude-launch-dialog-568

## 1. Approval

- [ ] 1.1 Proposal and design approved.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1 `.agents/hosts/herdr-cli.toml:27` (gate file): for claude, the task text goes as claude's last argument after `--model M --effort E` on `herdr agent start`, and `herdr agent prompt <new pane id>` applies only to codex and gemini. Update the comment at `:9-13`. Accept: `shipped-herdr-cli` (`cmd/ateam/reviewlaunch_test.go:806`) requires the claude-argument wording and still requires `herdr agent prompt <new pane id>` for the other agents; `task mutate:check` reports `detection` with the old line restored (cp + SHA-256, non-Go file).
- [ ] 2.2 D2 `.agents/skills/coordinate/SKILL.md:18` and `internal/bootstrap/templates.go:413`: replace "`agent start`, then `agent prompt`" and "three calls" with wording that defers to the manifest's calls. Accept: `ateam doctor --check` parity passes, and the bootstrap template test matches the skill.
- [ ] 2.3 Spec delta `specs/model-review/spec.md`: MODIFIED *Reviewer notify commands name the host*, scenario *Shipped manifests* names the claude form. Accept: `task spec:check`, `task test:spec`.
- [ ] 2.4 D3 live check: ask the owner in this developer session (`dev-568-claudedlg`) and download nothing before their yes there. On it, download the herdr v0.9.5 asset into the session scratch directory only and verify its sha256 against `gh release view v0.9.5 -R herdrdev/herdr --json assets` before running it. Run it in a scratch hc terminal, start claude `--model haiku --effort low` with a one-line task containing a single quote through `herdr agent start`, and confirm with `herdr agent read` that it was answered. Quote the pane lines in the PR. Accept: only that herdr `agent start` + `agent read` path counts; an hc or direct-`claude` run is not a pass. On a no, a sha256 mismatch, or a herdr that cannot be driven here, hand off `question`.
- [ ] 2.5 Run `task verify`, `ateam doctor --check` and `ateam bench --selftest`; quote the `scripts/gate-files.sh <pr>` output in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit and hand off `holding`. On the coordinator's message, merge `main`, ask for the owner's `gate-change-approved` at the live head, and arm auto-merge when the coordinator says so.
