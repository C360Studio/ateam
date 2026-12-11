# Proposal: cross-repo-blocker-784
Approved-by: cglusky (2026-12-11) sha256:e9fc8f6ad2ed

## Track

`design`: after a fourth `Verdict: REQUEST CHANGES` on PR #790, an outside round-limit read (architect claude-fable-5-2, high) wrote `design.md` (`## Round-limit read`, commit 39dcd39) and moved the change to this track; after a fifth, a second read (`## Round-limit read 2`, 95adf11) added D2. No gate file is touched.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. A blocker in another repository is written `<owner>/<repo>#n`; a pasted link is not read** (recommended (a); this cuts the "or the full issue URL" form approved at sha256:8bd010681d1f and named in the owner's 2026-12-11 narrowing on #784). `Depends on: C360Studio/semengine#956` clears "names no readable blocker" as approved. A line holding an issue link instead keeps that finding, exactly as before this change, and the finding's message already names the form to use. Four review rounds showed that ateam cannot tell an issue link from a file or other link by its text alone without either hiding the finding for some non-issue links or reporting it for some real issues; reading the link is #785's work. (b) Accept links only on github.com and on this repository's own forge at its own address, matched exactly; any other host keeps the finding as today; still needs host and port matching work and its tests. (c) Any link counts as a blocker, so a file link also clears the finding; overrules the judge's round-3 criterion. (d) Keep the current classifier, fix round 4, and rule which reading wins when a link reads as both an issue and a file; open-ended.
- **D2. A blocker in another repository is read up to the end of its number, as a local one is** (recommended (a), second round-limit read). `Depends on: o/r#9x, #5` and `Depends on: #4, o/r#9.txt, #5` both count `o/r#9` as named, as `#5x` already counts as #5; a bracket, emphasis mark or stray letter right after the number does not stop it counting, and numbers written after such text are not read, as today, so `#5` in both is not scheduled. (b) Only a space, comma or end of text, after optional `.;:!?)]`, may follow the number; any other text is no entry and ends the list, so `o/r#9x` and `o/r#9_` (emphasis) keep the finding, and each new punctuation case needs its own rule. (c) Today's head: skip the token and read on, so `#5` after `o/r#9x` is scheduled where it was not before #784.

## Why

#784 (v0.6.3 State and queue correctness): SemMachina's five issues blocked on SemEngine fixes (#52–#56 on C360Studio/semengine #956–#960) each carry a standing Q2 finding, so their milestone can never check clean under `prepare`. All five use the `<owner>/<repo>#n` form; no reported issue uses a link (`design.md` § Context). Every finding of rounds 1–4 was in the link classifier; none in the shorthand, the cached flag, the Q1 skip, the Q2 condition or `next` (`design.md` § Round-limit read).

## What Changes

1. `internal/state/next.go`: the `Depends on:` list takes `#n` and `<owner>/<repo>#n`, each ending at its digits (D2), read by one pattern; the link alternative, the link classifier and its own-URL parameter go. Bare `#n` are returned as before; a qualified entry adds no number and sets the flag.
2. `internal/state/forge.go`, `internal/state/state.go`: the card caches one boolean, `depends_on_elsewhere` (unchanged since approval).
3. `internal/state/queuecheck.go`: Q2 passes with the boolean; Q1 is skipped while it is set; the unread-comments finding is unchanged (unchanged since approval).
4. `openspec/specs/harness/spec.md` *Queue health checks*: the shorthand clears Q2; a link line is reported as before. `docs/daily-use.md` and `.agents/skills/prepare/SKILL.md` name the shorthand only.
5. Tests in `internal/state`: literal cases, and a generated check holding the parser to base's pattern (`design.md` D1 (a)).

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** reading another repository's issue, or accepting links by reading them (#785); flagging a stale label (#785); scheduling on a qualified name; reading a list past an entry that is not `#n` or `<owner>/<repo>#n` (as on base); the board UI.

## Definition of Done

- The #784 reproduction (`status:blocked`, `Depends on: C360Studio/semengine#956`) gives no Q2; `#5, other/repo#9` and `other/repo#9, #5` with #5 closed give no Q1; `Depends on: #5` alone with #5 closed still gives Q1; `Depends on: C360Studio/ateam#5` on an unlabelled issue with #5 open is still named by `next`; a blocked issue whose only line is an issue link gives Q2, as on base.
- `Depends on: o/r#9x, #5` and `Depends on: #4, o/r#9.txt, #5` flag a blocker elsewhere and read no `#5` (D2).
- Generated check: when no line is flagged as naming a blocker elsewhere, the parsed numbers equal base's; for any text every number base returns is returned.
- Mutation checks: restoring the link alternative, and dropping the qualified alternative, are each a `detection`.
- `task verify` and `ateam doctor --check` green.
