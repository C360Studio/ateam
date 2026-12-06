## MODIFIED Requirements

### Requirement: Constant-time forge webhook verification and rate limiting

`ateam serve` SHALL default to loopback, enforce same-origin and JSON content type on browser mutations, and authenticate GitHub/Gitea webhook requests with constant-time HMAC-SHA256 verification and per-IP fixed-window rate limiting. Authentication SHALL fail closed unless unsigned webhooks are explicitly enabled, and then SHALL accept only loopback, non-cross-site requests. Only known issue and pull request events SHALL change the board, and only in the fields they carry.

#### Scenario: Webhook defaults and explicit override

- **WHEN** the server starts with default configuration
- **THEN** it binds to `127.0.0.1:8420`, requires `Content-Type: application/json` and same-origin for browser POST mutations, and limits webhook requests to 60 per minute per IP
- **AND** `/api/webhooks/gitea` verifies `X-Gitea-Signature` and `/api/webhooks/github` verifies `X-Hub-Signature-256` using `hmac.Equal` with `ATEAM_WEBHOOK_SECRET`
- **AND** unsigned requests are refused unless `ATEAM_ALLOW_UNSIGNED_WEBHOOKS=1`

#### Scenario: Valid signed Gitea webhook payload

- **WHEN** `POST /api/webhooks/gitea` receives a payload signed with `ATEAM_WEBHOOK_SECRET` for a supported event and action (an `issues` or `pull_request` event whose action has a board meaning)
- **THEN** the matching `BoardCard` column and labels update atomically in `.ateam/state.json` under `.ateam/state.lock` and the response reports `merge_allowed` based on fail-closed OpenSpec `Hold:` scanning: `false` while any hold is active or the Hold scan has failed, when the response also carries the scan error in `hold_scan_error`

#### Scenario: A webhook keeps the queue fields a sync wrote

- **WHEN** a webhook arrives for a card the last sync wrote with a milestone, its description, depends-on issues, claimed issues and review records
- **THEN** the card takes the payload's title, column, labels, branch, head commit, merged flag and link, and keeps each of those synced fields unchanged

#### Scenario: Only issue and pull request events change the board

- **WHEN** a webhook's `X-GitHub-Event` or `X-Gitea-Event` is not `issues` or `pull_request`, its action has no board meaning (such as `deleted`), or its `issue` object carries `pull_request`
- **THEN** the server answers 200 with no card and changes no card

#### Scenario: Unsigned webhooks only from this machine

- **WHEN** `ATEAM_ALLOW_UNSIGNED_WEBHOOKS=1`, no secret is set, and a webhook request comes from a non-loopback peer, names a non-loopback `Host` or `Origin`, or carries `Sec-Fetch-Site: cross-site`
- **THEN** the server answers 403 and changes no card

#### Scenario: Board reads refuse cross-site requests

- **WHEN** a board read carries `Sec-Fetch-Site: cross-site`
- **THEN** the server answers 403
