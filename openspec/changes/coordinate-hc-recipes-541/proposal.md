# Proposal: coordinate-hc-recipes-541
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:47dbaeaca5a7

## Track

`design`: it changes acknowledgement behavior (how a wake-up's result is read, when it is retried, and how a missed one is recovered) and the lifetime of coordinator-started runs (judge ruling on PR #562). It touches one capability (`harness`), adds no Requirement, command, flag or gate file, and one documented per-machine environment variable (D10). See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Developers and judges a coordinator starts in the herdr app keep running after the coordinator ends, carry a name and labels saying which issue and role they are, and run unattended with the same model and effort settings reviewers already use** (D1). Today a coordinator that stops takes its developers down mid-edit. Finished terminals stay open until you close them.
- **A Claude developer or judge runs under your own permission settings, with no bypass** (D2). When those settings refuse an action, the run stops and hands off instead of retrying.
- **A developer's wake-up to the coordinator counts as accepted, not as read, and is never retried** (D3). When the coordinator is busy asking you something, the wake-up is refused and the run does not force its way in; waiting and retrying was tried and is refused again. Nothing is lost when a wake-up fails, because the handoff itself is the record.
- **The coordinator rereads every handoff after each answer you give it, and whenever the herdr app reports that one of its runs stopped or failed** (D4), so a wake-up refused while it was asking you is picked up then. There is still no timed polling.
- **Messages to you name each run's terminal, so you can open it in the herdr app** (D5), where they used to give a conversation link.
- **A gate-file approval, or arming auto-merge after your assistant refuses it, happens in the developer's own terminal** (D6). When its host refuses the arm, the developer stops and says so, and you confirm there or arm it yourself.
- **The coordinator passes your proposal approval on only when your own words name that proposal's digest** (D7). Without that, it asks again or points you to the developer's terminal. This matters only while the judge mode is off.
- **Reviewers post their record with the forge's command-line tool, not a connector** (D8), since an unattended run cannot approve a connector call.
- **You ruled: a coordinator may start an Antigravity developer or judge unattended, with your full user rights and no sandbox, only on a machine where you opted in** (D9). Without the opt-in, the coordinator gives you the prompt to start it yourself, as today. Either way, Antigravity asks once per folder it starts in whether you trust it, and only you answer.
- **The opt-in is a setting on your own machine, not one committed to the repository** (D10), so no merged change can turn it on for anyone, and the adoption guide says plainly what it grants.

## Why

#541: the coordinate skill was written for Enjoy. Under the herdr app (`hc`), coordinator-started runs lack unattended flags, unique names and `--outlive-parent`; the `[notify]` line is left for each run to expand; the owner message points to conversation links hc does not have. Dogfood comments on #541 from the v0.4.12 run add: refused wake-ups (exit 9 while the coordinator had a dialog open), relayed approvals that the developer's host refused, gate approvals the owner could not route, refused auto-merge arms, and a reviewer posting through a connector.

## What Changes

1. `.agents/skills/coordinate/SKILL.md` steps 1, 2 and 4 and the judge launch, and its template in `internal/bootstrap/templates.go`: D1, D3, D4, D5, D6, D7.
2. `.agents/contracts/developer.md` and `developerContract` (`internal/bootstrap/review.go`): D2, D3's send rule, D6's refused arm.
3. `.agents/skills/review-pr/SKILL.md` and its template: D8.
4. `docs/adoption.md`: a section on the D10 opt-in (D9).
5. Harness spec: scenarios under *Optional coordinator role*, asserted by shipped-text tests in `internal/bootstrap/coordinator_test.go`.

## Scope & Non-Goals

- **In-bounds:** the files above and this change's spec delta.
- **Non-goals:** any `.agents/hosts/` manifest (#539, #558); `ateam review notify` and the reviewer launch prompt; Enjoy and T3 Code launch recipes beyond the generic `[notify]` rule; whether `ateam review notify` set `ateam/review-record` before it failed under the old herdr manifest (#541 comment, not checked).

## Definition of Done

- Shipped-text tests assert each new sentence; a non-destructive mutation of a template string shows `detection`; parity keeps repo files equal to templates.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
