package main

import (
	"reflect"
	"testing"
)

// spec: openspec/specs/harness/spec.md#Requirement: Prune finished worktrees the caller owns
func TestAddPruneOnly(t *testing.T) {
	const sha1 = "0123456789abcdef0123456789abcdef01234567"
	const sha256 = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	only, err := addPruneOnly(nil, "claude/topic@"+sha1)
	if err != nil {
		t.Fatal(err)
	}
	if only, err = addPruneOnly(only, "claude/a@b@"+"0123456789ABCDEF0123456789ABCDEF01234567"); err != nil {
		t.Fatal(err)
	}
	if only, err = addPruneOnly(only, "claude-review-pr-6@"+sha256); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"claude/topic": sha1, "claude/a@b": sha1, "claude-review-pr-6": sha256}
	if !reflect.DeepEqual(only, want) {
		t.Fatalf("only = %v, want %v", only, want)
	}
	for _, bad := range []string{
		"claude/topic",                    // no head
		"@" + sha1,                        // no name
		"claude/topic@0123456",            // abbreviated
		"claude/topic@" + sha1 + "0",      // 41 hex
		"claude/topic@" + sha1[:39] + "g", // not hex
		"claude/topic@",
	} {
		if _, err := addPruneOnly(nil, bad); err == nil {
			t.Errorf("addPruneOnly(%q) accepted", bad)
		}
	}
	if code := runStatePrune(t.TempDir(), []string{"--only", "claude/topic@0123456"}); code != 2 {
		t.Fatalf("runStatePrune with an abbreviated --only = %d, want 2", code)
	}
}
