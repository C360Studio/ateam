# Proposal: usage-hold-808
Approved-by:
Judged-by: codex (gpt-6.3-astra, medium) sha256:a29b275ed3d6

## Track

`quick`: no design trigger applies. It changes two existing Requirements of one capability (harness) and adds no Requirement, setting, flag or command. It touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The coordinator holds a new run while a limit that run would use is fully spent** (recommended). It names the run, the limit and its reset time to you, and retries at its next wake-up. A limit at 99% holds nothing, and neither does one that is unknown, disabled, past its reset or without a reset time. Only that run is held, and the hold does not count as asking you something. Alternative: hold from 90%, which avoids runs that stop halfway but leaves paid capacity unused.
- **Which limits count depends on the run** (recommended). For Claude Code and Codex, any spent limit of that service counts, weekly or five-hour. Antigravity reports Gemini separately from Claude and GPT, so a Gemini run is held only by a Gemini limit, and a Claude or GPT run only by the Claude and GPT one. When the limits cannot be matched to the run's model, nothing is held. Alternative: let any spent Antigravity limit hold every Antigravity run; today that would stop Gemini runs that have room.
- **A reading counts for 24 hours** (recommended). Use only rises until a limit resets, so an older "spent" figure is normally still true. It is wrong only if the limit was lifted early (a bigger plan, a manual reset), and Claude Code and Codex readings refresh only when the service is used, so a hold could otherwise keep itself alive for days. The cost is about one failed run a day during a long weekly hold. Alternative: one hour; an early lift is noticed sooner, but a spent week means a failed run about every hour.
- **Your word to start a held run anyway wins** (recommended). The readings do not show whether paid extra use would carry a run past a spent limit, so the coordinator holds rather than spend it unasked. Alternative: ignore limits on services that sell extra use; the hold would then rarely apply.
- **When a hold leaves nothing running, the coordinator asks you to message it after the reset** (recommended), because no run is left to wake it. Alternative: a timer; the coordinator has none today.
- **The check also covers the next review round sent to a reviewer that was kept open** (recommended), since that spends the same limit. Alternative: new runs only; that round could then stall without a named reason.
- **Every message the coordinator sends you ends with the usage lines and the open milestones' progress, pasted exactly as the commands print them** (recommended). Alternative: only when they changed; shorter, but you would have to scroll back.
- **Services you do not have installed no longer appear in the usage text** (your decision of 2026-12-19). One counts as not installed only when its command cannot be found, its own folder in your home folder does not exist, and ateam has no reading for it. The commands are `claude`, `codex` and `agy`; the folders are `.claude`, `.codex` (or the places you moved those two to) and `.gemini/antigravity-cli`. An installed service that cannot be read still says "unknown" with its reason; so does one you removed but whose folder is left. Alternative: go by the command alone; simpler, but it hides a service used only through a desktop app or an editor.
- **With none installed, the usage text is one line saying that none of the three was found** (recommended), and the command still succeeds. The JSON output always lists all three, exactly as today. Alternative: print nothing, which looks like a fault.

## Why

#808: on 2026-12-19 Antigravity's Claude and GPT weekly limit was spent while the queue was ready to launch. The coordinator checks sessions, reviewers and disk only, so such a run would start and stall. Leaving out services that are not installed is the owner's addition (issue comment 7871879512).

## What Changes

1. The `coordinate` skill: a usage check in Host Capacity, and the usage and milestone lines in the owner message. For a review: Preview the same review request with `--dry-run`. For `same-session`, use the provider and model from the retained reviewer's latest review record. For a fresh launch, check the selected fresh route. Check again before a separate `--fresh` fallback. If the service or applicable model group cannot be identified, do not hold for usage. The preview comes first because the real request records or starts the review.
2. `ateam usage` text leaves out services that are not installed; `internal/usage` decides that.
3. `docs/daily-use.md`, `docs/hosts.md`, README and `ateam usage --help`.

## Scope & Non-Goals

- **Non-goals:** moving a held run to another service (the issue excludes it), a setting for the 24 hours, a reading age in the usage text, any change to the JSON, the board (#807) or the limits already checked, and reading how much paid extra use is left.
- A run on the Gemini CLI is never held: ateam has no reading for it.

## Definition of Done

- `ateam init` ships the skill with the check, and a test holds its wording.
- Text output is tested for each service installed by command, by folder and by reading, for one not installed, and for none installed; the JSON is unchanged.
- Mutants that drop any one of the three signs fail a test; `task verify` and `ateam doctor --check` green; change archived per the Close rule.
