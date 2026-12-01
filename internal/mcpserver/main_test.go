package mcpserver

import (
	"os"
	"testing"
)

// TestMain clears an agy shell's ANTIGRAVITY_* variables, which resolve the caller and session (#540), so task
// verify run inside agy does not turn these tests' callers into agy; the tests that need them set them.
func TestMain(m *testing.M) {
	for _, k := range []string{"ANTIGRAVITY_AGENT", "ANTIGRAVITY_CONVERSATION_ID"} {
		if err := os.Unsetenv(k); err != nil {
			panic(err)
		}
	}
	os.Exit(m.Run())
}
