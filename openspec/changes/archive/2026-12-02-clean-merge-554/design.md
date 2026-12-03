# Design: clean-merge-554

Drafted by claude (opus, medium), following the read-only design skill, from #554. Line numbers are at `9a9d871`.

## Context

- `internal/review/gate.go:875-899` `gateCommitAllowed`: a commit after the record passes when it is a merge whose subject matches `gateMergeMain` (`:873`) and none of its files (`c.Files`, the diff against its first parent) is in `prFiles`, or a non-merge commit whose files are all documents (`gateIsDoc`, `:836`). It is a gate file (protocol § 4).
- `internal/review/gate.go:751-765`: `record` calls it for every commit after the record, with `files`, the PR's file list at the head (`pulls/<n>/files`).
- `internal/state/commitstatus.go:572-626` `recordStillCurrent`: the copy that decides whether `ateam/review-record` says "current at head". It compares the merge's first-parent diff with `git diff <merge-base main head> head`, so it has the same flaw. Its comment says drift only mislabels an informational status.
- PR #550, read with `gh api` in this session: merge `cbdaf62` (parents `90ebfce`, `d0425e5`) changes 8 files against its first parent, among them `openspec/specs/harness/spec.md`. `compare/d0425e5...cbdaf62` lists 16 files, none of them in those 8. So the merge took main's version of every file it touched, and the only shared file was a spec file the later archive commit `3281041` made a PR file.
- `internal/review/gate_test.go:599` (`mergeMain`) and `:630-636`: the cases "record then merge of main" and "merge of main touching a changed file" (`scripts/x.sh`).
- `internal/state/commitstatus_test.go:170-260` `TestRecordStillCurrent`: "clean merge of main", "merge of main touching a PR file" (`lib.go`).
- `docs/adoption.md:197` and `docs/daily-use.md:85` describe the rule as "touching none of the PR's files". `.agents/contracts/reviewer.md:28` and `.agents/protocol.md:43,88` say "clean merge of `main`", which stays true.

## Goals / Non-Goals

**Goals:** a merge of `main` whose only overlap with the PR is documents keeps the record, so archiving after a catch-up merge needs no new review.

**Non-goals:** Gitea; a merge that shares a code file with the PR, even if git merged it without conflict; the Close order.

## Decisions

**D1. Which shared files make a merge of `main` a content commit.**
- **(a) Recommended:** only code files. In both copies, the overlap loop skips a name that `gateIsDoc` / `statusIsDoc` calls a document. Cost: one condition in each of two functions, and test rows. Blast radius: GitHub records after a merge. It gives a doc file in a merge the same trust a documents-only commit already gets after the record, so it opens nothing new: a doc conflict resolved in the merge is unreviewed, exactly as a doc commit is. Reviewer instructions (`.agents/contracts/`, the review-pr skill, `.claude/agents/`) stay code. Forecloses nothing: (b) can still be added for code files. Every archive commit touches only documents, so #554's case is fully covered.
- **(b)** Judge overlap with the PR's files as they stood at the merge: the files where the merge differs from its `main` parent (`compare/<parent 2>...<merge>`), not the head's list. This is exact for any file type and also catches an evil merge directly. Cost: a new `gateSource` method and a GitHub compare call per merge after the record, with a 300-file response cap to fail closed on, a Gitea stub, and `git diff <sha>^2 <sha>` in the status copy. It solves no case (a) leaves open, since only documents can become PR files after the record without already failing the gate.
- **(c)** The issue's example: the merge's tree equals `git merge-tree --write-tree` of its parents. The `Merge check` job checks out only the base, so it would have to fetch the PR's commits and run git (2.38 or later). That adds a local git dependency to an API-only gate. It is also looser for code: a code file both sides changed and git merged without conflict would keep the record, and a semantic conflict there goes unreviewed.
- *Adopter seam:* nothing to configure. An adopter on an older `ateam` binary keeps paying the extra review round. `Merge check` builds from the base, so the new rule applies to the PRs opened after this merges.

## Risks / Trade-offs

- A merge that resolves a conflict in a documentation file, such as `AGENTS.md`, keeps the record. This is the trust a documents-only commit already has.
- The two copies can still drift. Both change in this PR and both test tables gain the #554 case. A drift only mislabels the informational status (`commitstatus.go:575`).

## Migration Plan

One PR. No state migrates. Records already invalidated by a merge stay invalidated until a new review.

## Open Questions

- **Q1 (owner ruling): D1.** Recommended: (a), only shared code files count.
