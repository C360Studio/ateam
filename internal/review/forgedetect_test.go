package review

import "testing"

// Fake credentials only; no real token is read or printed.
const (
	fakeRead  = "fake-read"
	fakeWrite = "fake-write"
)

// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
func TestForgeTokenRoleResolution(t *testing.T) {
	for _, tc := range []struct {
		name, read, write   string
		wantRead, wantWrite string
	}{
		{name: "neither set leaves the forge fallback"},
		{name: "separate tokens", read: fakeRead, write: fakeWrite, wantRead: fakeRead, wantWrite: fakeWrite},
		{name: "read only serves writes", read: fakeRead, wantRead: fakeRead, wantWrite: fakeRead},
		{name: "write only serves reads", write: fakeWrite, wantRead: fakeWrite, wantWrite: fakeWrite},
		{name: "whitespace read is unset", read: " \t", write: fakeWrite, wantRead: fakeWrite, wantWrite: fakeWrite},
		{name: "values are trimmed", read: " " + fakeRead + "\n", write: "\t" + fakeWrite + " ", wantRead: fakeRead, wantWrite: fakeWrite},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ATEAM_TOKEN_READ", tc.read)
			t.Setenv("ATEAM_TOKEN_WRITE", tc.write)
			if got := ReadToken(); got != tc.wantRead {
				t.Errorf("ReadToken() = %q, want %q", got, tc.wantRead)
			}
			if got := WriteToken(); got != tc.wantWrite {
				t.Errorf("WriteToken() = %q, want %q", got, tc.wantWrite)
			}
		})
	}
}
