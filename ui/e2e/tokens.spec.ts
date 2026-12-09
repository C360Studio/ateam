import { test, expect } from "./fixtures";

// spec: harness / Per-run token counts on the board
test("selected worktree shows per-run tokens from the real server: recorded counts, every host, unknown never 0", async ({
  page,
}) => {
  await page.goto("/");
  const tokens = page.getByRole("region", {
    name: "Token counts for this worktree",
  });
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
  await expect(tokens).not.toContainText(/\b0\b/);
});
