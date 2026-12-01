# Design: herdr-app-hc-537

## Context

Opened in this run at `000f3ff`, plus `hc` 0.1.23 and `herdr-app` on this machine:

- `cmd/ateam/reviewlaunch.go:59-79` `detectHost`: herdr only when `HERDR_ENV == "1"` (`:65`), `return_to` from `HERDR_PANE_ID` (`:76`). `:285-291` refuses an untrusted codex reviewer under host `herdr` (#515; PR #546 edits `codexHookTrust` itself, not this call).
- `.agents/hosts/herdr.toml:22` `[launch] tool`: `herdr pane split` → `herdr agent start` → `herdr agent prompt`; `:26` `[notify] command = ["herdr","agent","prompt","{return_to}"]`. Neither `herdr` command exists under the app: `which herdr` finds nothing.
- `internal/state/state.go:625-628` lease fields `herdr_pane_id`, `herdr_workspace_id`; `:742`, `:766` caller match on `HERDR_ENV`+`HERDR_PANE_ID`; `:1512-1515` written only under `HERDR_ENV=1`; `:3178-3179` pickup prints `(herdr pane <id>)`. `internal/state/writerstatus.go:104` same match.
- `cmd/ateam/herdr.go` (293 lines) + `herdr_test.go` (444) implement `ateam state herdr on-event|open-pane` (`cmd/ateam/main.go:169-170`, `:201`) for `.agents/herdr/herdr-plugin.toml` (`min_herdr_version = "0.9.5"`).
- Docs and templates naming the 0.9.5 surface: `.agents/protocol.md:32-33` (`herdr worktree create`), `.agents/skills/pickup/SKILL.md:27`, `.agents/skills/coordinate/SKILL.md:18` = `internal/bootstrap/templates.go:413` (`herdr agent start then agent prompt`), `docs/adoption.md:116,263-273,304,308,314`, `docs/hook-flow.md:51,68`, `README.md:159`.
- Specs: `harness` *Optional herdr pane identity in the writer lease* (`:394`), *Optional herdr caveat notifications* (`:405`), *herdr plugin panes* (`:422`), *Handoff releases only the caller's writer lease* (`:936`), *Host launch manifest* (`:1047`); `model-review` *Reviewer notify commands name the host* (`:498`), *Codex reviewer launch under herdr* (`:523`).
- `hc` facts: `env` here sets `HC_TERMINAL_ID=t1h`, `HC_TERMINAL_SOCKET`, `HC_SCOPE`, no `HERDR_*`. `hc run --help`: `--bg --json --name --cwd`, no env option; `hc --skill`: "The caller's identity is not forwarded", children "end when you end, unless started with `--outlive-parent`", `<t>` may be a name, "Codex must run with `--no-daemon`". `hc get t1h` labels are only `{"where": …}`: `herdr.space`/`herdr.tab` are set only on terminals shown in the app window (`herdr-app --skill`). `~/.config/herdr-app/AGENTS.md`: mods are trusted JS views, link handlers and palette actions; no worktree or agent-status event found.
- #537 comments: `env ATEAM_ROLE=review <cli>` works; hc reports `agent: "env"` only in the launch JSON (corrected comment). bbstack#126 ran a codex reviewer this way end to end.

## Goals / Non-Goals

**Goals:** inside the herdr app, `ateam review request` detects the host, launches a reviewer that can notify back, and the writer lease names the hc terminal. 0.9.5 support is removed, per the adopter decision on #537.

**Non-goals:** `agy` launch flags (#539); full coordinator developer/judge recipes (#541; only the stale `agent start` phrase changes here); an `hc` template; a `{nonce}` placeholder; `AGENTS.md` (its host list stays true); `resolveAgentFromEnv`/`ResolveEnvSessionID` (PR #550).

## Decisions

**D1. Host name and detection.** (a) *Recommended:* keep host `herdr` and `.agents/hosts/herdr.toml`; detect it by a non-empty `HC_TERMINAL_ID`, in the same slot after `T3CODE_THREAD_ID`; `return_to` is `HC_TERMINAL_ID`; `HERDR_ENV`/`HERDR_PANE_ID` are no longer read. Cost: ~4 lines + test rows. Forecloses nothing; bbstack's `ATEAM_HOST=herdr` keeps working. (b) New host `hc` with `hc.toml`: every doc, spec and adopter override renamed, and a second gate-file approval. (c) Support both: rejected by the adopter decision. *Adopter seam:* inside the app nothing needs setting; under herdr 0.9.5 the host now resolves to `cli` and the review prompt is printed for the person to pass on.

**D2. Launch manifest.** (a) *Recommended:* `[launch] tool` text the requesting agent follows: one `hc run --bg --json --name review-pr-{pr}-<unix seconds> --cwd <this checkout> env ATEAM_ROLE=review <{agent}'s flags> '<prompt>'`, the prompt naming that same terminal name as `--from`, then `hc read <name>` to confirm the task arrived (argv tasks get no `first_message` receipt). codex flags gain `--no-daemon`. `[notify] command = ["hc","send","{return_to}"]`. Cost: manifest text + its tests. The name is chosen before launch, so `--from` no longer depends on reading the new terminal's id (and a codex shell without `HC_*`, #516, still has it). The reviewer ends with the requester, hc's default; hc's own turn-end notes to the requester stay on as a backup signal. (b) `[launch] command` argv: impossible without per-agent flag placeholders (new code, new exported surface). (c) An hc template under `~/.config/herdr-core/templates/`: outside the repo and its gate, and a template fixes one model. *Adopter seam:* copy the new `herdr.toml`; a reviewer still running when the requester exits is ended (pass `--outlive-parent` locally to keep it).

**D3. Writer-lease identity.** (a) *Recommended:* record `HC_TERMINAL_ID` as a new `hc_terminal_id` field, match it in the three caller checks, print `(hc terminal <id>)`; drop `herdr_pane_id` and `herdr_workspace_id`. No workspace id: the `herdr.space` label is absent on unshown terminals (this one). Old leases with the dropped keys decode fine and expire by TTL. (b) Reuse the `herdr_pane_id` key for the terminal id: no rename for `ateam state writer --json` readers, but the name lies. (c) Also key on `HC_SCOPE`: no observed collision to justify it. *Adopter seam:* a script reading `herdr_pane_id` from `writer --json` must read `hc_terminal_id`. A stray `HC_TERMINAL_ID` outside the app (exported into another tool) is trusted, as `HERDR_ENV=1` guarded before; I found no such leak path.

**D4. The 0.9.5 plugin.** (a) *Recommended:* retire it: delete `ateam state herdr`, `cmd/ateam/herdr*.go`, `.agents/herdr/`, and the two plugin Requirements. (b) Port it as a herdr-app mod: a JS view polling `ateam state spec-queue`, since mods get no lifecycle events; new code nobody has asked for. *Adopter seam:* `herdr plugin link` users lose the toasts and popups; `ateam state pickup` and `spec-queue` are unchanged.

**D5. Claim step.** (a) *Recommended:* drop the `herdr worktree create` instruction; inside the app claim with `git worktree add` like any terminal. The app's own *New worktree* writes to `~/.herdr/worktrees/<repo>/<branch>`, outside `.worktrees/`. (b) Document `worktrees.directory` to point it at `.worktrees`: per-machine app setting, one path for every repo.

## Risks / Trade-offs

- Live behaviour is checked only by the #537 comments and bbstack#126 (codex); claude and gemini launches under hc are not run here.
- PR #550 edits `internal/state/state.go` in other functions; PR #546 edits `docs/adoption.md`. Textual conflicts only.

## Migration Plan

One PR. Adopters copy the new `herdr.toml`; nothing migrates state.

## Open Questions

None beyond D1–D5; each needs the owner's ruling through the proposal approval and carries a recommended option.
