package state

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// BranchPolicy is .agents/review-policy.json as committed on a default-branch ref (#509).
type BranchPolicy struct {
	// Ref is the ref read, such as refs/remotes/origin/main.
	Ref string
	// Commit is the full commit Ref resolved to.
	Commit string
	// Data is nil when Commit has no policy file.
	Data []byte
}

// branchPolicyLimit matches the 1 MiB cap the CLI applies to the checkout's policy file.
const branchPolicyLimit = 1 << 20

// DefaultBranchPolicy reads the review policy from the first of defaultBranchRefs that resolves to a commit: the
// copy the merge check judges by once a branch merges, not the one a stale claim branch carries. It never fetches,
// so it is as fresh as the last fetch. It returns nil, nil when no ref resolves (no git checkout, or no default
// branch yet), and the caller then reads the checkout's file.
func DefaultBranchPolicy(ctx context.Context, root string) (*BranchPolicy, error) {
	for _, ref := range defaultBranchRefs(root) {
		commit, ok := gitOutput(ctx, root, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
		if !ok {
			continue
		}
		bp := &BranchPolicy{Ref: ref, Commit: strings.TrimSpace(string(commit))}
		blob, ok := gitOutput(ctx, root, "rev-parse", "--verify", "--quiet", bp.Commit+":"+reviewPolicyFile)
		if !ok {
			return bp, nil
		}
		oid := strings.TrimSpace(string(blob))
		size, ok := gitOutput(ctx, root, "cat-file", "-s", oid)
		n, err := strconv.Atoi(strings.TrimSpace(string(size)))
		if !ok || err != nil {
			return nil, fmt.Errorf("%s:%s: git cat-file -s failed", ref, reviewPolicyFile)
		}
		if n > branchPolicyLimit {
			return nil, fmt.Errorf("%s:%s exceeds 1 MiB", ref, reviewPolicyFile)
		}
		data, ok := gitOutput(ctx, root, "cat-file", "blob", oid)
		if !ok {
			return nil, fmt.Errorf("%s:%s is not a readable file", ref, reviewPolicyFile)
		}
		bp.Data = data
		return bp, nil
	}
	return nil, nil
}
