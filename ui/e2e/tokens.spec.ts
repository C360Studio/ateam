import { test, expect } from "./fixtures";

// spec: harness / Per-run token counts on the board
test("a worktree's session drawer shows per-run tokens from the real server: recorded counts, every host, unknown never 0", async ({
  page,
}) => {
  await page.goto("/");
  // Session context, tokens included, opens in the drawer from a Running now row (#767).
  await page
    .getByRole("region", { name: /^Running now/ })
    .getByRole("button", { name: /^Details for / })
    .first()
    .click();
  const tokens = page
    .getByRole("dialog", { name: /^Session context for / })
    .getByRole("region", { name: "Token counts for this worktree" });
  const host = (name: string) =>
    tokens.getByRole("listitem", { name, exact: true });

  // e2e/tokens/claude-session.jsonl, made in the test repository (one response split over three lines counted once,
  // one in its ui folder), by hand: input 2+2+2, cache write 22693+2763+6708, cache read 23467+63179+46160, output
  // 144+314+263.
  const claude = host("Claude Code");
  await expect(claude).toContainText("1 session");
  await expect(claude).toContainText("input6");
  await expect(claude).toContainText("cache write32,164");
  await expect(claude).toContainText("cache read132,806");
  await expect(claude).toContainText("output721");
  await expect(claude).toContainText("observed format");
  await expect(claude).toContainText("not lifetime spending");
  await expect(claude).toContainText(/read \d+[smhd] ago/);

  // The recorded Codex usage log has no session header, so its tokens cannot be placed: unknown on every worktree.
  await expect(host("Codex")).toContainText(
    "unknown: Codex log without a readable session header",
  );
  for (const name of ["Antigravity", "Gemini CLI"]) {
    await expect(host(name)).toContainText(
      "unknown: per-run token source not implemented",
    );
  }
  await expect(tokens.getByRole("listitem")).toHaveCount(4);
  // The drawer names its session already, so its one worktree carries no label of its own.
  await expect(tokens.getByRole("heading", { level: 4 })).toHaveCount(0);
  await expect(tokens).not.toContainText(/\b0\b/);
});

// spec: harness / Board status bar and tabs
test("Harness lists every worktree's tokens from one /api/tokens request, only once expanded", async ({
  page,
}) => {
  let requests = 0;
  page.on("request", (r) => {
    if (new URL(r.url()).pathname === "/api/tokens") requests++;
  });
  // A second worktree, so one panel per worktree would show as a second request.
  await page.route("**/api/state", async (route) => {
    const res = await route.fetch();
    const body = await res.json();
    body.sessions = [
      ...body.sessions,
      { ...body.sessions[0], path: "/e2e/elsewhere", branch: "claude/elsewhere", handoffs: [] },
    ];
    await route.fulfill({ response: res, json: body });
  });
  await page.goto("/");
  await page.getByRole("tab", { name: /^Harness/ }).click();
  const summary = page.getByText(/^Tokens by worktree \(\d+\)$/);
  await expect(summary).toBeVisible();
  expect(requests).toBe(0);
  await summary.click();
  const tokens = page.getByRole("region", { name: "Token counts by worktree" });
  await expect(tokens.getByRole("heading", { name: "main", exact: true })).toBeVisible();
  await expect(tokens.getByRole("heading", { name: "claude/elsewhere" })).toBeVisible();
  await expect(
    tokens.getByRole("list", { name: "Tokens for main" }).getByRole("listitem", { name: "Claude Code" }),
  ).toContainText("1 session");
  await expect(
    tokens.getByRole("list", { name: "Tokens for claude/elsewhere" }).getByRole("listitem", { name: "Claude Code" }),
  ).toContainText("no token report for this worktree");
  await page.waitForTimeout(500);
  expect(requests).toBe(1);
});

// spec: harness / Board status bar and tabs
test("Harness names a lone worktree in Tokens by worktree", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("tab", { name: /^Harness/ }).click();
  await page.getByText(/^Tokens by worktree \(1\)$/).click();
  const tokens = page.getByRole("region", { name: "Token counts by worktree" });
  await expect(tokens.getByRole("heading", { name: "main", exact: true })).toBeVisible();
  await expect(
    tokens.getByRole("list", { name: "Tokens for main" }).getByRole("listitem", { name: "Claude Code" }),
  ).toContainText("1 session");
});
