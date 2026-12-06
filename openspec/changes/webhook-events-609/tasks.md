# Tasks: webhook-events-609

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1 (`design.md` D1 (a)): on an existing card the webhook patches only its own fields (premise: `internal/web/webhook.go:153` calls `UpsertCard`, which assigns `st.Cards[i] = card` at `internal/state/state.go:1836-1841`). Accept: a cached PR card with `Milestone`, `MilestoneDescription`, `Claims`, `Review` and `Rejections`, and an issue card with `DependsOn`, keep each literal value after a webhook while column, title and labels take the payload's; mutation calling `UpsertCard` with the bare webhook card gives `detection`.
- [ ] 2.2 D2 (`design.md` D2 (a); confirm each forge's action spellings from its webhook documentation before fixing the list): handle only `issues` and `pull_request` events with an allow-listed action, and skip an `issues` payload whose issue has `pull_request` (premise: `webhook.go:178-240` reads no event header and `webhookEventPayload` has no `issue.pull_request`). Accept: an `issue_comment` event on PR #77, an `issues` `deleted` event and a `ping` each answer 200 with `card: null` and leave the cards unchanged, while the same deliveries unsigned-without-switch still get 401; an `issues` `labeled` and a `pull_request` `synchronize` (GitHub) and `synchronized` (Gitea) event each update their card; mutations dropping the event check and the `issue.pull_request` check give `detection`.
- [ ] 2.3 D3 (`design.md` D3 (a)): unsigned mode requires a loopback peer, `loopbackAddressed`, and no `Sec-Fetch-Site: cross-site` (premise: `webhook.go:117-121` checks only the switch). Accept: unsigned requests with `Sec-Fetch-Site: cross-site`, a non-loopback peer, and a foreign `Origin` each get 403 and store nothing; a loopback request without those headers gets 200; mutation dropping each check gives `detection`.
- [ ] 2.4 D4 (`design.md` D4 (a)): `validateReadRequest` refuses `Sec-Fetch-Site: cross-site` (premise: `internal/web/server.go:183-189`). Accept: a GET with it gets 403, one with `same-origin` gets 200; mutation dropping the check gives `detection`.
- [ ] 2.5 README webhook line; spec delta; `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; evidence recorded here, including the generated-check decision for the action allow-list.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
