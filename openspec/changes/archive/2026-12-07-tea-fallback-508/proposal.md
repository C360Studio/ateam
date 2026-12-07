# Proposal: tea-fallback-508
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:bef342e767a8

## Track

`quick`: it adds no Requirement (it edits the existing `harness` Requirement *Dual-forge GitHub and Gitea state sync*), touches one capability, adds no exported surface, and touches no gate file, boot path or durability path (`internal/state/` code and tests, plus the instruction and doc lines naming the `tea` sync path).

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. ateam stops calling the `tea` CLI to sync a Gitea board** (recommended (a)). Today, when `ATEAM_FORGE=gitea` is set and neither the git remote nor saved settings name a Gitea URL, owner and repository, `ateam state sync` and pickup run `tea issues list --output json` and decode it as API JSON. tea 0.15.1 prints its table fields as strings (`index`, `labels`, `milestone`), so the decode fails and the sync falls back to the cache, as if offline. After (a), that case says the sync needs a Gitea remote, `GITEA_URL`, or saved forge settings, and the REST path everyone else uses is unchanged. Who it affects: only a Gitea user with no parseable remote, for whom it does not work today. Option (b): keep the fallback and decode tea's shape with explicit `--fields` and a fixture test, about 60 lines of code plus a recorded tea fixture; it still lists only tea's first 30 items and no comments, so dependencies, review records and milestones stay unavailable on that path.
- **D2. Agents still post Gitea comments with `tea`** (recommended, no change). The review-pr skill and the judge contract tell agents to post with `tea` or the API on Gitea; that is the agent's tool, not ateam's sync, and stays.

## Why

#508 (split from #472 item 2). `fetchTeaCLICards` (`internal/state/forge.go:593`) unmarshals tea's output into `forgeIssuePayload`, whose `number` is an int and `labels` and `milestone` are objects; no test runs it against tea's real output. Ponytail step 1: the path has no working user and its only fix keeps a capped, comment-less board.

## What Changes

1. `internal/state/forge.go`: delete `fetchTeaCLICards`, the fallback in `syncGiteaBoard` and its `// shortcut:`; the error names what to configure.
2. Tests that install a fake `tea` (`forge_settings_test.go`, `reviewrounds_test.go`) and the comment in `queuecheck.go`/`queuecheck_test.go`: drop or reword the tea case.
3. Lines that say ateam syncs Gitea through `tea`: `AGENTS.md`, `.agents/rules-index.md`, `.agents/protocol.md` § 1, `internal/bootstrap/templates.go` (both rows), `README.md`, `docs/adoption.md`, `openspec/config.yaml`.
4. Spec delta: the *Dual-forge* Requirement names the REST API only for Gitea sync.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** agent-side `tea` use (D2); `review.DetectForge` and remote parsing (`internal/review/`, a gate path); new Gitea configuration.

## Definition of Done

- A test with `ATEAM_FORGE=gitea`, no target and a fake `tea` on `PATH` asserts the sync errors naming the configuration and never runs `tea`; mutation restoring the fallback gives `detection`.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
