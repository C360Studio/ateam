# Proposal: coordinator-resume-706
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:eb47aa33c7a8

## Track

`quick`: no design trigger applies. The change is text in one skill (`.agents/skills/coordinate/SKILL.md`, which `ateam init` ships from the same file), adds no Requirement and no exported surface, touches one capability's prose and no gate file, and is off every boot and durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A coordinator that starts in an existing coordinator worktree checks it owns it, then fast-forwards it to the latest `main`** (D1, recommended (a)). It runs pickup's handoff and ownership checks before changing anything there, then brings the worktree up to `main` and rereads the contracts and host files before routing. When the fast-forward is impossible, because the coordinator branch has commits of its own, the run stops and tells you, and nothing is deleted. Option (b): remove and recreate the worktree when the fast-forward fails; rejected because it is destructive and the worktree also holds the last coordinator handoff.
- **A coordinator tells a resume from a second coordinator by the terminal and process, not by a session id or lease** (D2, recommended (a)). After `/clear` the same agent process in the same terminal gets a new session id while the old session's lease and handoff stay behind; when that process is verified and the old conversation is no longer running, it is a resume: it reads its last handoff and takes over its runs. When a different coordinator is still running, or ownership cannot be established, it stops before changing the worktree or routing anything, names the terminal and what it found, and writes no handoff over the other one's. When a verified resume's handoff is refused because the old session's handoff is still fresh, it reports that refusal to you and never forces it. Option (b): stop on any live lease or older session id; rejected because it makes you kill and restart the same process after `/clear`.
- **A coordinator that takes over tells every run the last handoff names to send its wake-ups to it, and checks those runs for stalls as its own.** Today those runs keep waking the session that started them, and the stalled-run check skips them.

## Why

#706. The skill covers a coordinator that starts fresh. One that resumes or takes over never reads its own last handoff, though steps 3 and 4 rely on the merge order and gates "recorded in your handoff"; is not told to bring an existing worktree up to `main`; does not check that the previous coordinator stopped; and inherits no wake-ups.

**Did the gaps occur?** Read at 2026-12-07 19:18Z from the live coordinator's handoff (`.worktrees/claude-coordinator/.ateam/state.json`, session `f312cd83`), its branch reflog and `hc ls --label role=developer`:
1. Last handoff: not observable. The slot keeps only the newest handoff and the coordinator has no pull request, so whether earlier sessions read theirs is not recorded.
2. Stale worktree: **occurred**. The `claude/coordinator` reflog shows one worktree reused since 2026-12-02 and fast-forwarded to `main` at five session starts (latest 2026-12-07 07:12 and 12:05 local), so it was behind each time; each coordinator improvised the fast-forward, never a recreate.
3. Two coordinators: no evidence of two running at once. The coordinator reported a related case to the judge (PR #714 ruling): after `/clear` the same process continued under a new session id with the old session's lease and handoff slot left behind, and `--force` was used to write over it; D2 covers that case without forcing.
4. Inherited wake-ups: not in this session; all eight developer runs list `t6s` as parent. A takeover would hit it.

## What Changes

1. `.agents/skills/coordinate/SKILL.md`: the opening paragraph's worktree sentence gains the existing-worktree case (D1), and one new paragraph after it points to pickup steps 1 and 2 for the last handoff and the ownership check, separates a same-process resume from a second coordinator (D2), then re-points wake-ups; step 2's stalled-run check also covers runs named in the handoff you resumed from. Pickup's steps are referenced, not restated.
2. Adapters and the shipped template need no edit: `.claude/skills/coordinate/SKILL.md` and `.gemini/commands/coordinate.toml` only point to the canonical skill, and `ateam init` embeds the canonical file.

## Scope & Non-Goals

- **In-bounds:** the skill file above and this change.
- **Non-goals:** any new command, flag or state field, a coordinator lease included (feature freeze, #705); automatic process termination; forcing a handoff or clearing a lease (protocol § 4); the coordinator contract; a spec delta, since three open changes (#642, #656, #641) already rewrite the *Optional coordinator role* Requirement and a fourth copy would race them at archive.

## Definition of Done

- The skill carries D1, D2 and the wake-up paragraph without restating pickup's steps, and no `--force`.
- `ateam doctor --check` parity and `task verify` green; change archived per the Close rule.
