# Proposal: coordinate-idle-developer-638
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:3a5b1f8cc068

## Track

`quick`: instruction text and its shipped template only. It adds no Requirement and touches no capability under `openspec/specs/`, adds no command, flag, file or setting, and touches no gate file, boot path or durability path. Files: `.agents/contracts/developer.md`, `.agents/skills/coordinate/SKILL.md`, `internal/bootstrap/templates.go`, `internal/bootstrap/coordinator_test.go`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. A developer never ends its turn while it waits on CI** (recommended). It waits in the foreground with `gh pr checks <n> --watch --required` and runs it again when a tool timeout cuts it off; it never ends its turn on a background watcher, because nothing wakes it when that watcher finishes. This is what stalled #605 for 2.5 hours. The other option lets it hand off `holding` naming the check, so the coordinator has to tell it to resume once CI is done.
- **D2. Before telling you nothing is waiting, the coordinator checks its developer runs** (recommended). Under herdr it lists them (`hc ls --label role=developer`); a run whose `status` is `done` with no handoff newer than the coordinator's last message to it gets its terminal read (`hc read <name>`) and one message to finish what it was doing and hand off. Only if that run still hands off nothing on its next check does the coordinator tell you, naming the terminal. The other option tells you at once, without the nudge.
- **D3. No timer** (recommended). The coordinator still queues no fallback wake-up; D2 runs whenever it would otherwise report "nothing waiting". The other option adds one long fallback check (for example every 30 minutes) while units are in flight, which needs a host timer the coordinator does not have on every host.

## Why

#638: #605's developer started a background `until gh pr checks …` loop and ended its turn; CI went green, nothing woke it, and it never handed off `ready`. The coordinate skill (§ 2, "Do not queue fallback wake-ups") waits only on wake-ups, and hc tells the parent when a child blocks or exits, not when it sits idle at its prompt, so the coordinator reported "nothing waiting on you" until the owner noticed.

## What Changes

1. Developer contract, ready-for-review paragraph: D1's foreground-wait sentence, and its template copy.
2. Coordinate skill § 2, after the fallback-wake-up sentence: D2's check (D3 keeps that sentence), and its template copy; the coordinator template test's phrase list gains D2's phrase.

## Scope & Non-Goals

- **In-bounds:** the files named under Track.
- **Non-goals:** a check on hosts other than herdr (they name no status list; the skill says to use the host's session list where it has one); `ateam` code; the reviewer and judge contracts; coordinate skill sentences that #613, #625 and #634 edit, beyond merging onto them.

## Definition of Done

- Contract, skill and template copies agree; `ateam doctor --check` parity green; the template test covers the new phrases.
- `task verify`, `ateam bench --selftest` green; change archived per the Close rule.
