package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// corruptRawSHA12 is the first 12 hex of the SHA-256 of state_test.go's corruptRaw and of corruptBytes below,
// computed outside the code under test with `printf '%s' '<bytes>' | shasum -a 256`.
const corruptRawSHA12 = "b962d034ade1"

var corruptBytes = []byte(`{"mode":"ultra","last_handoff":{"goal":"partialcorrupt`)

func corruptCopies(t *testing.T, root string) []string {
	t.Helper()
	matches, err := filepath.Glob(CacheFilePath(root) + ".corrupt-*")
	if err != nil {
		t.Fatal(err)
	}
	return matches
}

func writeCorrupt(t *testing.T, root string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, ".ateam"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(CacheFilePath(root), corruptBytes, 0o644); err != nil {
		t.Fatal(err)
	}
}

// spec: harness / Durable shared state and five-field handoff
func TestCorruptCachePreservedThenRecovered(t *testing.T) {
	root := t.TempDir()
	writeCorrupt(t, root)
	if _, err := WriteWriterLease(root, "claude", "sess-keep"); err != nil {
		t.Fatal(err)
	}
	st, err := Update(root, func(st *State) error {
		if st.Mode != ModeOn || st.LastHandoff != nil {
			t.Errorf("recovered state mode %q handoff %+v; want mode on and no handoff", st.Mode, st.LastHandoff)
		}
		if st.Writer == nil || st.Writer.SessionID != "sess-keep" {
			t.Errorf("recovered writer = %+v, want the lease file's sess-keep", st.Writer)
		}
		st.Mode = ModeOff
		return nil
	})
	if err != nil || st.Mode != ModeOff {
		t.Fatalf("Update over a corrupt cache = %+v, %v", st, err)
	}
	dest := CacheFilePath(root) + ".corrupt-" + corruptRawSHA12
	if got, err := os.ReadFile(dest); err != nil || string(got) != string(corruptBytes) {
		t.Fatalf("side copy = %q, %v; want the exact corrupt bytes", got, err)
	}
	var parsed map[string]any
	if data, err := os.ReadFile(CacheFilePath(root)); err != nil || json.Unmarshal(data, &parsed) != nil {
		t.Fatalf("state.json after recovery does not parse: %q, %v", data, err)
	}
	if wl, err := ReadWriterLease(root); err != nil || wl == nil || wl.SessionID != "sess-keep" {
		t.Fatalf("writer lease after recovery = %+v, %v; want kept", wl, err)
	}

	// The same bytes again reuse the verified copy: still one copy.
	writeCorrupt(t, root)
	if _, err := Load(root); err != nil {
		t.Fatal(err)
	}
	if copies := corruptCopies(t, root); len(copies) != 1 {
		t.Fatalf("copies after a repeat load = %q, want 1", copies)
	}
}

// spec: harness / Durable shared state and five-field handoff
func TestCorruptCacheReplacesIncompleteCopy(t *testing.T) {
	root := t.TempDir()
	writeCorrupt(t, root)
	dest := CacheFilePath(root) + ".corrupt-" + corruptRawSHA12
	partial := corruptBytes[:10]
	if err := os.WriteFile(dest, partial, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(root); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, _ := os.ReadFile(dest); string(got) != string(corruptBytes) {
		t.Fatalf("side copy = %q after an incomplete one; want the full corrupt bytes", got)
	}
}

// spec: harness / Durable shared state and five-field handoff
func TestCorruptCachePreservationFailureLeavesFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	root := t.TempDir()
	writeCorrupt(t, root)
	dir := filepath.Join(root, ".ateam")
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	_, err := Load(root)
	if err == nil || !strings.Contains(err.Error(), "preserving it failed") {
		t.Fatalf("Load with an unwritable .ateam = %v; want the preservation error", err)
	}
	if got, _ := os.ReadFile(CacheFilePath(root)); string(got) != string(corruptBytes) {
		t.Fatalf("state.json = %q, want the corrupt bytes unchanged", got)
	}
}

// spec: harness / Durable shared state and five-field handoff
func TestCorruptCacheConcurrentRecovery(t *testing.T) {
	root := t.TempDir()
	writeCorrupt(t, root)
	var wg sync.WaitGroup
	errs := make([]error, 4)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = Update(root, func(*State) error { return nil })
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("Update %d: %v", i, err)
		}
	}
	copies := corruptCopies(t, root)
	if len(copies) != 1 {
		t.Fatalf("copies = %q, want 1", copies)
	}
	if got, _ := os.ReadFile(copies[0]); string(got) != string(corruptBytes) {
		t.Fatalf("copy = %q, want the corrupt bytes", got)
	}
}

// spec: harness / Durable shared state and five-field handoff
func TestUnreadableCacheStaysAnError(t *testing.T) {
	root := t.TempDir()
	// A directory where the file should be: a read error, not a parse failure.
	if err := os.MkdirAll(CacheFilePath(root), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(root); err == nil || !strings.Contains(err.Error(), "read state cache") {
		t.Fatalf("Load = %v, want a read state cache error", err)
	}
	if copies := corruptCopies(t, root); len(copies) != 0 {
		t.Fatalf("copies = %q, want none for a read error", copies)
	}
}
