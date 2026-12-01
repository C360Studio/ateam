# Proposal: herdr-app-hc-537
Approved-by:

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- Draft in progress: retarget the herdr host at the herdr app (`hc`) and drop herdr 0.9.5 support. Decisions follow in this file and `design.md`.

## Why

#537: inside the herdr app (`hc` 0.1.23) there is no `herdr` binary and no `HERDR_*` variable, so host detection, `return_to`, the launch manifest, notify and the writer-lease pane identity all fail.
