# Tasks: archive-open-tasks-570

## 1. Approval

- [x] 1.1 Owner approves the proposal.

## 2. Implementation

- [x] 2.1 `internal/state/designpaths.go:119` `changedPaths` reports whether each path was added (status `A` or untracked), not only deleted; `CheckDesignPaths` (`:27`) keeps its behaviour. Accept: `TestCheckDesignPaths` and `TestCheckDesignPathsBase` (`internal/state/designpaths_test.go:66`, `:135`) pass unchanged.
- [x] 2.2 A new `CheckArchivedTasks` beside `CheckDesignPaths`, called from `RunSpecCheck` (`:174`) with or without `design_paths`: for each added `openspec/changes/archive/*/tasks.md`, match `taskLineRe` (`internal/state/openspec.go:218`; `ParseTasksMarkdown` keeps no line per open task) and fail on each open task except a skipped `[~]` one, as `<path>:<line>: open task in a change archived since <base>`; with no base, print `archived tasks: not checked`. Accept: a git-fixture test covering open, ticked, skipped, archived-at-base and no-base cases; `task mutate:check` reports `detection` with the failure removed.
- [x] 2.3 `cmd/ateam/main.go:214` `--base` help names both checks; `docs/daily-use.md:40` and `.agents/protocol.md` § 2 step 5 say the archive commit ticks the change's tasks and spec-check fails one left open; the protocol sentence is mirrored in the shipped template (`internal/bootstrap/templates.go`) and pinned by `internal/bootstrap/wording_test.go`. Accept: `grep -n 'archived since' docs/daily-use.md` matches and `TestAdopterWordingInGeneratedAndRepoFiles` passes.
- [x] 2.4 Run `task verify`, `ateam doctor --check` and `ateam bench --selftest`; quote `scripts/gate-files.sh <pr>` in the handoff. Ran at `3a2ccd7`: `task verify`, `ateam doctor --check` and `ateam bench --selftest` each exit 0 on a clean tree.

## 3. Review round 1 (REQUEST CHANGES at `de901b7`)

- [x] 3.1 P2: `CheckArchivedTasks` (`internal/state/designpaths.go`) read archive bytes without the UTF-8 check `ParseTasksMarkdown` (`internal/state/openspec.go:262`) applies, so a UTF-16 archive with an open task exited 0. It now rejects invalid UTF-8 and read errors as `errArchivedTasksUnreadable`, which `RunSpecCheck` maps to exit 2; the added-only filter is unchanged. Accept: `TestRunSpecCheckUnreadableArchivedTasks` (UTF-16 and trailing-invalid-byte archives exit 2 naming the path, an unreadable file exits 2, the valid UTF-8 control exits 1 at line 3); `task mutate:check` reports `detection` with the UTF-8 check removed and with the exit-2 mapping removed.

## 4. Close

- [x] 4.1 After the approving review record: archive this change in a document-only commit, ticking every task, hand off `holding`, and arm auto-merge on the coordinator's message.
