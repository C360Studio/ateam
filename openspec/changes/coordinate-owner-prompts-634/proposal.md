# Proposal: coordinate-owner-prompts-634
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:084a935905d5

## Track

`quick`: instruction text and its shipped template only. It adds no Requirement and touches no capability under `openspec/specs/`, adds no command, flag, file or setting (the template text changes, its surface does not), and touches no gate file, boot path or durability path. Files: `.agents/skills/coordinate/SKILL.md`, `.agents/contracts/coordinator.md`, `internal/bootstrap/templates.go`, `internal/bootstrap/coordinator_test.go`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. Each question the coordinator asks you opens with what you need to do** (recommended). Every waiting gate in its message reads, in this order: one sentence on what moved; the decision in plain words, saying what each answer does; one line you can copy to answer; then, on one short line, the other ways to answer. Links, terminal names, digests, the track and the queue-order comparison move to a short reference block under each gate, and the skipped/risk footer stays last. Nothing you need to act is dropped, only moved. The other option keeps today's order and only trims words.
- **D2. Unchanged queue warnings are shown once per run** (recommended). The coordinator shows the full queue-check list in its first message to you and again whenever it changes; otherwise warnings about other milestones become one line, such as "8 unchanged queue warnings outside v0.4.16". Warnings about the milestone being coordinated are always shown in full, since they can stop it. The other option collapses every unchanged warning, this milestone's included.
- **D3. Work is named by issue and its terminal, not by pull request** (recommended). Every line you read names a unit as the issue number with its session name, for example "#634 (dev-634-…, its terminal)", with the pull request number only in the reference block; the coordinator's handoff writes its merge order as issues too, each with its pull request in brackets. This is the request you added to #634 on 2026-12-03. The other option names both everywhere, keeping the pull request first.

## Why

#634: the owner-gate prompt the skill prescribes (`SKILL.md` § 1 last sentence, § 4) leads with terminal ids, digests, track mechanics and three approval routes, repeats the whole queue-check output unchanged on every prompt, and keys units by pull request, while herdr sessions are named by issue (`dev-<issue>-<S>`). `proposal.md` already has a plain-words decisions section; owner prompts have no equivalent.

## What Changes

1. Skill § 4: the per-gate layout of D1 and the issue-and-terminal naming of D3; § 1's "unchanged" sentence and the coordinator contract's queue-check sentence per D2.
2. Skill § 5: the `Merge order:` form of D3.
3. The matching template strings and the coordinator template test's phrase list.

## Scope & Non-Goals

- **In-bounds:** the files named under Track.
- **Non-goals:** what the coordinator must pass on (digests, live head sha, the owner's own words, `owner-prompts:` counting) — unchanged, only where it appears; the developer and judge contracts; `ateam state queue-check` output itself (no code change); the coordinate skill sections that #613 and #625 edit, beyond rebasing onto them.

## Definition of Done

- Skill, contract and template copies agree; `ateam doctor --check` parity green; the coordinator template test covers the new phrases.
- `task verify`, `ateam bench --selftest` green; change archived per the Close rule.
