# Tasks: agy-hc-launch-539

## 1. Approval

- [ ] 1.1 Owner (or, under `hold_my_beer`, a judge) approves the proposal and design.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D3 spike (design D3 (c)): from this checkout under hc, start agy twice with `hc run --bg`, `--sandbox` and the design's `--add-dir` list, once without and once with `--dangerously-skip-permissions`, with the probe task in design D3. Accept: a PR comment quoting each run's `hc read` output, naming the form that ran `gh pr view` and `hc send` with no prompt while `~/.ssh` was denied; if none, hand back as the stop reason with that comment, owner to choose D3 (a) or (b), and do no further task.
- [ ] 2.2 D1/D4 `.agents/hosts/herdr.toml:26` (gate file): the gemini clause becomes `gemini runs as agy <the 2.1 form, with --sandbox and its --add-dir list> --model M --effort E -i, whose task follows -i`; the prompt's default-effort exception goes; the delivery step adds that an agy reviewer can report a waiting state at turn 0 while it approves its first command, so `hc get` it before answering. `:17-23` comment explains the agy flags and the refusal. Accept: `shipped-herdr-gemini` (`cmd/ateam/reviewlaunch_test.go:145-164`) requires `agy --sandbox`, each `--add-dir` from 2.1 and `--model M --effort E -i` and `provider gemini, model gemini-4-carbon, reasoning effort high`, and rejects `gemini -m M` and `CLI default effort`; `TestShippedHerdrManifestCodexFlags` (`:1089-1117`) cuts the codex clause at the new gemini clause, asserts it, and still counts one `-a never`; the shipped-manifest `--from review-pr-42-` / `hc run --bg` checks pass unchanged.
- [ ] 2.3 D2 `launchBlockers` (`cmd/ateam/reviewlaunch.go:279-293`): for host `herdr` and provider `gemini`, refuse when `lookPath("agy")` fails, through `var lookPath = exec.LookPath` beside `codexHookTrust` (`:151`). Accept: a table test like `TestReviewRequestCodexHookTrust` (`:1036-1086`): herdr+gemini+missing → exit 2, no output, no command, stderr names `agy is not on PATH` and `non-gemini --reviewer`; `--dry-run` → exit 0 with the warning; herdr+gemini+found, herdr+claude+missing, other host+gemini+missing → exit 0, no warning; the stub is asked for `agy`. `task mutate:check` `detection` with the provider test changed to `codex`, and with the refusal dropped.
- [ ] 2.4 D4 docs: `docs/adoption.md:265` (interactive agy sessions run `hc`, `gh` and `ateam doctor`'s codex trust check outside agy's sandbox; the turn-0 waiting-state note from hc), `:306` (gemini launches as sandboxed agy, its flags and the spike, the refusal, and that the gemini launch rests on #539's live run). Accept: text matches the manifest.
- [ ] 2.5 Spec delta (`specs/model-review/spec.md`): ADDED *Gemini reviewer launch under herdr*; the new tests cite it. `task spec:check`, `task test:spec`.
- [ ] 2.6 `task verify`, `ateam doctor --check`, `ateam bench --selftest`; `scripts/gate-files.sh <pr>` output quoted in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`; on the coordinator's message merge `main`, then ask for the owner's `gate-change-approved` at the live head, and arm auto-merge when the coordinator says so.
