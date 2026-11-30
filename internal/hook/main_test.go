package hook

import (
	"os"
	"testing"
)

// TestMain clears ATEAM_ROLE so a reviewer launch's ATEAM_ROLE=review (#315) does not turn the lease tests
// here into read-only sessions and fail task verify in a reviewer pane (#527); the tests of the role set it
// themselves with t.Setenv.
func TestMain(m *testing.M) {
	if err := os.Unsetenv("ATEAM_ROLE"); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}
