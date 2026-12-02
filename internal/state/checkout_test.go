package state

import (
	"os"
	"path/filepath"
	"testing"
)

// reusedWorktreePath builds repository A with a linked worktree registered at <A>/.worktrees/b, moves
// that worktree away with a plain rename, and initializes an unrelated repository at the old path, so
// A's <commondir>/worktrees entry still names it (#534 R1). It returns A and the reused path.
func reusedWorktreePath(t *testing.T) (repoA, reused string) {
	t.Helper()
	repoA = t.TempDir()
	reused = filepath.Join(repoA, ".worktrees", "b")
	gitIn(t, repoA, "init", "-q", "-b", "main")
	gitIn(t, repoA, "commit", "-q", "--allow-empty", "-m", "seed")
	gitIn(t, repoA, "worktree", "add", "-q", "-b", "topic", reused)
	if err := os.Rename(reused, filepath.Join(repoA, ".worktrees", "moved")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(reused, 0o755); err != nil {
		t.Fatal(err)
	}
	gitIn(t, reused, "init", "-q", "-b", "main")
	return repoA, reused
}

// spec: harness / MCP state acts on the caller's checkout
func TestCheckoutRootsExcludeReusedWorktreePath(t *testing.T) {
	// Right: the reused path is not a checkout of A, so dir naming it is refused and the server's exit
	// cleanup leaves its registry alone. Wrong (R1): the stale registration plus any .git admits it.
	repoA, reused := reusedWorktreePath(t)
	resolvedReused, err := filepath.EvalSymlinks(reused)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range CheckoutRoots(repoA) {
		if got, _ := filepath.EvalSymlinks(r); got == resolvedReused {
			t.Fatalf("CheckoutRoots(%s) lists the reused path %s", repoA, r)
		}
	}
	if _, err := ResolveCheckout(repoA, reused); err == nil {
		t.Fatalf("ResolveCheckout accepted the unrelated repository at %s", reused)
	}
	if got, err := ResolveCheckout(repoA, repoA); err != nil || got == "" {
		t.Fatalf("ResolveCheckout(main) = %q, %v; want the main checkout", got, err)
	}

	foreignRegistry := mcpProcessesPath(reused)
	if err := os.MkdirAll(filepath.Dir(foreignRegistry), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(foreignRegistry, []byte("[]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	unregister := RegisterMCPProcess(repoA, "test", "")
	unregister()
	if _, err := os.Stat(foreignRegistry); err != nil {
		t.Fatalf("the MCP exit cleanup deleted the unrelated repository's registry: %v", err)
	}
}
