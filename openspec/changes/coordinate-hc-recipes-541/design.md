# Design: coordinate-hc-recipes-541

## Context

Opened in this run at `24ea536`, with `hc` 0.1.23 on this machine:

- `.agents/skills/coordinate/SKILL.md:18` (step 2): "start a developer run with your host's own launch tool … herdr `hc run --bg` carrying the first task"; the prompt says "send '…' to <your id> with the [notify] in .agents/hosts/<host>.toml"; "Do not queue fallback wake-ups: the developer's message and the reviewer's notify are the signals you wait on." `:34` (judge launch) repeats the `[notify]` wording. `:28` (step 4): "the developer run's conversation link when it has one", three approval routes, and for a gate file "a link to the developer run that claimed it". Template copy: `internal/bootstrap/templates.go:396`.
- `.agents/contracts/developer.md:9`: `Approved-by:` only on the owner's own words; a host-refused edit is handed off `blocked`. `:15`: arm auto-merge only on the coordinator's message; no rule for a host-refused arm. Template: `internal/bootstrap/review.go:17`.
- `.agents/skills/review-pr/SKILL.md:26`: "Post one PR comment … (`gh pr comment <n> --body-file <file>`)"; template `templates.go:597`.
- `.agents/hosts/herdr.toml:14-15`: "An argv task gets no first_message receipt, so hc read confirms delivery. The reviewer ends with the requesting terminal, hc's default." `:26` `[launch]` carries the per-agent model/effort and codex unattended flags; `:30` `[notify]` is `["hc", "send", "{return_to}"]`.
- `.agents/protocol.md:102`: the handoff is keyed `agent@branch` and "also posts it as a comment on the branch's open PR"; it is written to `.ateam/state.json` (§ 1). The handoff, not the wake-up, is the record.
- `hc --skill` (0.1.23): ":11 They end when you end, unless started with `--outlive-parent`"; ":52-56 Check `first_message.sent` … Do not blindly resend after a failed send: it may still have arrived; read first"; ":76 while its status is working, blocked or error, history reads return only the screen"; ":139 hc itself notifies you when a child cannot report (blocked, error, exited)"; ":377 Exit codes include 3 not_found, 7 needs_target, 9 blocked, 10 status_mismatch, 11 finished".
- This run's terminal (`hc get --json t1z`): `die_with_parent: false`, `parent: t17`, `notify: true`, `name: dev-541-recipes`, labels `role=developer`, `issue=541`: the coordinator already launched it this way. Its two wake-ups to t17 printed `{"started":true,"status":"done","turn":64}` and `…"turn":65}`, exit 0.
- #541 comments: `hc send` exit 0 "without confirming the message was delivered"; `hc send t17` refused "blocked" (exit 9) while t17 had an owner dialog open; children die with the parent without `--outlive-parent`; the owner could not find which terminal to approve in; auto mode refused a relayed `Approved-by:` and a relayed auto-merge arm.
- PR #559 comment 7347803562 (#539 spike, agy 1.5.21 under hc): `agy --sandbox`, with or without `--dangerously-skip-permissions`, fails `gh` (`open ~/.config/gh/config.yml: operation not permitted`) and `hc send` (exit 5, socket unreachable); `--sandbox` alone denies writes outside added dirs, adding skip-permissions lets one succeed; agy's `Do you trust the contents of this project?` dialog holds the first task for an untrusted `--cwd` even with skip-permissions (hc `blocked, turn 0`); a sandboxed form through `--settings` keys (`allow_dirs`, `allow_full_network`) is undocumented and untried. #539 (issue body): without skip-permissions agy stops for approval at `gh pr comment` and `hc send`.
- Coordinator (t17), 2026-12-02: the owner needs agy for developer and coordinator work (boxbotix); the agy developer/judge recipe is an owner ruling, not a default.
- Judge ruling on PR #562 (codex, gpt-6-astra, high): D3 changes acknowledgement behavior, so design track; qualify the exit-0 delivery claim.
- This run, handing off at `b08d9ee`: `hc send t17` exited 9 (`"kind":"blocked","message":"t17 is blocked (question)"`); `hc wait t17 --timeout 300` returned at once (`"reason":"status","status":"blocked"`); the retry exited 9 again. `hc wait` ends on blocked, so it does not wait out a dialog.

## Goals / Non-Goals

**Goals:** a coordinator under the herdr app starts developers and judges that survive it, can be found by the owner, and run unattended; a lost wake-up never loses a handoff; owner gates reach the run that must act.

**Non-goals:** any `.agents/hosts/` manifest (#539 PR #559, #558 PR #561); an `ateam notify` command; reviewer launches, which keep hc's default lifetime (`herdr.toml:15`); Enjoy and T3 Code recipes beyond the generic `[notify]` rule.

## Decisions

**D1. Launch recipe and lifecycle.** (a) *Recommended:* the skill's step 2 and judge launch say, under herdr: `hc run --bg --json --outlive-parent --name dev-<n>-<S>` (judge: `judge-<n>-<S>`; `<S>` from `date +%s`, as `[launch]` does) `--label role=developer|judge --label issue=<n> --cwd <repo root>`, then the agent CLI with the flags `herdr.toml` `[launch]` gives that agent's reviewer (claude and codex; agy is D9), without `env ATEAM_ROLE=review`, prompt last; then `hc read <name>` to confirm the task arrived, since an argv task has no receipt (`herdr.toml:14`). *Lifecycle:* the run stays `parent: <coordinator>` (so hc still notes its blocks and exits to the coordinator) but outlives it; when the coordinator ends, developers keep working to their next handoff, their wake-up then fails (D3) and the handoff waits for the next coordinator's step 1 sync; the owner closes finished terminals (`hc kill <name>`). Cost: skill text; finished terminals linger until closed. (b) Default lifetime: a coordinator that stops (red `main`, "cannot decide") kills developers mid-edit, losing uncommitted work. (c) `--no-parent`: survives, but the coordinator gets no hc note when a run blocks. (d) A new `herdr.toml` key: gate file, collides with #559/#561. *Adopter seam:* adopters on herdr get long-lived terminals named by issue; on other hosts nothing changes.

**D2. Claude permissions.** (a) *Recommended:* no permission flag; `claude --model M --effort E` runs under the owner's configured mode (this run did). The developer contract hands off `blocked` naming any action its host refuses, never retrying it. (b) `--dangerously-skip-permissions`: an unattended run with the owner's full rights on untrusted PR content. *Adopter seam:* owners who run claude in default (ask) mode see developers stop at prompts, visible by terminal name (D5).

**D3. Wake-up send: accepted, not delivered, never resent.** The coordinator writes the wake-up into the launch prompt as a literal command: `[notify]` `command` with its own id for `{return_to}` and the message appended (under hc `hc send <id> '<message>'`), or the `tool` text. The sender reads the result as:
- exit 0: *accepted*: hc pasted and submitted it (`started: true`). It is not proof the coordinator read it, and the sender needs none, because the handoff is the record (D4).
- exit 9 (`blocked`, the coordinator has a dialog open): not typed; no retry and never `--force`, which can answer the coordinator's dialog. A retry after `hc wait <id>` is refused again, since `hc wait` returns at once on a blocked terminal (Context); D4 recovers it.
- exit 3 or 11 (coordinator gone): no retry.
- any other failure: no resend, per hc's "it may still have arrived".
Options: (a) *Recommended* as above. (b) Prove delivery with `hc read <coordinator>` and look for the line: another agent's screen, incomplete while it works (hc `:76`), so unreliable. (c) `hc send --wait`: blocks the developer for the coordinator's whole turn, including an owner dialog. (d) Retry after `hc wait`, or in a loop: the first is refused again (Context); a loop spins while a dialog lasts hours. *Adopter seam:* a lost wake-up delays the coordinator, never loses work.

**D4. Coordinator reconciliation.** (a) *Recommended:* the coordinator treats wake-ups as hints and the handoffs as truth: it runs `ateam state sync` and reads every in-flight handoff newer than its last read at step 1, on every wake-up (already), after each owner answer (new: covers exit-9 refusals), and on an hc note that a child blocked, errored or exited (new: covers auto-mode refusals and crashes), reading that terminal with `hc read`. Still no timed fallback wake-ups (`SKILL.md:18`). (b) Periodic polling: the skill forbids queued fallbacks and it costs tokens while idle. (c) No reconciliation: an exit-9 handoff stays unseen until an unrelated wake-up. *Adopter seam:* on hosts without child notes, the owner-answer and wake-up syncs still apply.

**D5. Terminal identity in owner messages.** (a) *Recommended:* where step 4 gives a conversation link, under herdr it gives the terminal name as `hc attach <name>` and "select terminal `<name>` in the herdr app". (b) The `hc` address (`t1z`): unstable across restarts and unreadable.

**D6. Gate-file approvals and refused arms.** (a) *Recommended:* step 4 names the developer terminal as the only place for a gate-file yes (protocol § 4 already refuses a relayed one). The developer contract hands off `blocked` naming a host-refused auto-merge arm, as for `Approved-by:`; step 4 then offers the owner: confirm in that terminal, or arm it themselves. (b) Keep relaying the release and retrying: refused again by the same classifier (#548).

**D7. Relayed proposal approvals.** (a) *Recommended:* the coordinator passes an approval on only when the owner's own words name that proposal's digest, one per proposal; it never adds a digest; otherwise it asks again or points to the developer terminal. Matters only with `hold_my_beer` off. (b) Keep "approve all with the recommended options": refused by auto mode (#534, #535).

**D8. Review record posting.** (a) *Recommended:* review-pr step says post with `gh` (Gitea: `tea` or the API), not a connector tool, which an unattended run cannot approve. (b) Leave it: the #545 reviewer stalled on a connector call.

**D9. agy developer and judge under hc. Owner ruling (security trade-off); not carried by approval.** No sandboxed agy form reaches both `gh` and the hc socket (Context, #539 spike), so each option trades containment for autonomy. All start from D1's `hc run` line with `agy --model M --effort E -i '<prompt>'` (a trailing positional prompt exits 2, #539) and `--cwd <repo root>`, and need that root trusted once by the owner at agy's folder-trust dialog, which no flag skips; the coordinator never answers that dialog (it is a trust grant), and reports it as blocked through D4.
- (a) *Unattended:* add `--dangerously-skip-permissions`, no `--sandbox`. Runs end to end like a claude or codex developer. Containment is only instruction: the run has the owner's full user rights (`gh` token, keychain, any path; the spike's outside write), while it reads issue text, comments and code that anyone who can comment may have written. "Its own branch" limits what it is told to push, not what it can reach. Forecloses nothing; agy's undocumented sandbox keys stay a follow-up.
- (b) *Attended:* no bypass flag. agy asks before `gh`, `git push` and `hc send`; the owner approves each in its terminal (named per D5; D4 reports the block). Contained by a person; a run stalls whenever the owner is away, and `hc send` approvals also gate its wake-ups.
- (c) *Not launched by the coordinator:* step 2 puts an agy developer's or judge's prompt in the owner message (the skill's existing no-launch-tool path, `SKILL.md:18`), and the owner starts agy with flags of their choosing. No new risk; the coordinator cannot route agy work without the owner.
*Adopter seam:* applies only when a coordinator's developer or judge is agy under herdr; claude and codex follow D1–D2. A coordinator itself run in agy is started by the owner, so this change sets no flags for it; under (a)'s reasoning it needs the same choice. *If the owner rules nothing:* this change ships (c) for agy, the status quo, which takes no new risk.

## Risks / Trade-offs

- `started: true` is read from hc's output, not hc documentation; if hc changes it, exit 0 still means accepted.
- Whether hc's child note reaches a coordinator that is itself blocked on a dialog is not verified; D4's owner-answer sync covers that window.
- Lingering `--outlive-parent` terminals use memory until the owner closes them; whether an idle one keeps its writer lease fresh is not checked.
- #560 modifies the same Requirement and `developer.md`; whichever merges second rebases its delta.

## Migration Plan

One PR. Adopters re-run `ateam init` or copy the skill, contract and review-pr text; no state migrates.

## Open Questions

- **D9 needs the owner's ruling** (a, b or c above): a security trade-off the owner decides, so the coordinator routes it to the owner rather than a judge. Absent a ruling, (c). The ruling goes into this section and the spec delta before approval, which then carries D1–D9.
- Everything else: none; the approval carries D1–D8's recommended options.
