package usage

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// The Claude Code status line wrapper (#743, design D1–D3). Install swaps only the statusLine command string for a
// wrapper command carrying one embedded state; run executes the user's command from that state and uninstall restores
// from it, so there is a single copy of the user's command.

const (
	statePresent = "present"
	stateAbsent  = "absent"
	runMarker    = " statusline run --state "
)

// wrapState is the embedded state (design D2). Raw is the original command's JSON string literal exactly as the
// settings file spelled it, so "echo \u0061" and "echo a" stay distinct; SHA is the SHA-256 of the original
// statusLine object's bytes, so uninstall can refuse any change to that object.
type wrapState struct {
	V          int    `json:"v"`
	Raw        string `json:"raw,omitempty"`
	File       string `json:"file"`
	StatusLine string `json:"statusline"`
	SHA        string `json:"sha,omitempty"`
}

func (s wrapState) encode() string {
	b, _ := json.Marshal(s) // a struct of strings and an int always marshals
	return base64.RawURLEncoding.EncodeToString(b)
}

func decodeState(enc string) (wrapState, error) {
	var s wrapState
	b, err := base64.RawURLEncoding.DecodeString(enc)
	if err != nil {
		return s, fmt.Errorf("wrapper state is not base64url: %w", err)
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return s, fmt.Errorf("wrapper state is not JSON: %w", err)
	}
	okFlag := func(v string) bool { return v == statePresent || v == stateAbsent }
	switch {
	case s.V != 1:
		return s, fmt.Errorf("wrapper state version %d is not 1", s.V)
	case !okFlag(s.File) || !okFlag(s.StatusLine):
		return s, errors.New("wrapper state has an unknown file or statusline flag")
	case s.StatusLine == statePresent && (s.Raw == "" || s.SHA == ""):
		return s, errors.New("wrapper state lacks the original command or its hash")
	case s.StatusLine == stateAbsent && (s.Raw != "" || s.SHA != ""):
		return s, errors.New("wrapper state carries a command for an absent status line")
	case s.File == stateAbsent && s.StatusLine == statePresent:
		return s, errors.New("wrapper state has a status line in an absent file")
	}
	return s, nil
}

// Command returns the user's original command, or "" when there was none.
func (s wrapState) command() (string, error) {
	if s.Raw == "" {
		return "", nil
	}
	var c string
	if err := json.Unmarshal([]byte(s.Raw), &c); err != nil {
		return "", fmt.Errorf("original command literal: %w", err)
	}
	return c, nil
}

// shellQuote quotes s for a POSIX shell completely: single quotes, each ' written '\”.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// shellUnquote reverses shellQuote. It accepts more than shellQuote writes; parseWrapper re-renders the whole command
// and compares, which refuses anything ateam did not write.
func shellUnquote(q string) (string, bool) {
	if len(q) < 2 || q[0] != '\'' || q[len(q)-1] != '\'' {
		return "", false
	}
	return strings.ReplaceAll(q[1:len(q)-1], `'\''`, "'"), true
}

func wrapperCommand(exe string, s wrapState) string {
	return shellQuote(exe) + runMarker + s.encode()
}

// parseWrapper returns the executable and state of a command ateam wrote, or false for any other command.
func parseWrapper(cmd string) (exe string, s wrapState, ok bool) {
	i := strings.LastIndex(cmd, runMarker)
	if i < 0 {
		return "", wrapState{}, false
	}
	exe, ok = shellUnquote(cmd[:i])
	if !ok {
		return "", wrapState{}, false
	}
	s, err := decodeState(cmd[i+len(runMarker):])
	if err != nil || wrapperCommand(exe, s) != cmd {
		return "", wrapState{}, false
	}
	return exe, s, true
}

// jsonString encodes s as a JSON string literal the way Claude Code's JSON.stringify would for the characters ateam
// writes (no HTML escaping), so a rewrite of the file by Claude Code keeps the wrapper's bytes.
func jsonString(s string) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s) // a string always encodes
	return bytes.TrimSuffix(b.Bytes(), []byte("\n"))
}

// insertedObject is the statusLine value install writes when there was none, in JSON.stringify(_, null, 2) form.
func insertedObject(cmdLiteral []byte) []byte {
	return []byte("{\n    \"type\": \"command\",\n    \"command\": " + string(cmdLiteral) + "\n  }")
}

// member is one top-level member of a JSON object, as byte offsets into the document.
type member struct {
	key                        string
	keyStart, valStart, valEnd int
}

// objectMembers lists the members of the JSON object in data with their offsets. data must be valid JSON whose
// top-level value is an object; open and closing are the offsets of its braces.
func objectMembers(data []byte) (open, closing int, ms []member, err error) {
	if !json.Valid(data) {
		return 0, 0, nil, errors.New("not valid JSON")
	}
	i := skipSpace(data, 0)
	if i >= len(data) || data[i] != '{' {
		return 0, 0, nil, errors.New("not a JSON object")
	}
	open = i
	i = skipSpace(data, i+1)
	if data[i] == '}' {
		return open, i, nil, nil
	}
	for {
		// json.Valid passed, so a key string ends at the first unescaped quote.
		keyStart := i
		j := i + 1
		for data[j] != '"' {
			if data[j] == '\\' {
				j++
			}
			j++
		}
		var key string
		if err := json.Unmarshal(data[keyStart:j+1], &key); err != nil {
			return 0, 0, nil, err
		}
		i = skipSpace(data, j+1) + 1 // past ':'
		i = skipSpace(data, i)
		dec := json.NewDecoder(bytes.NewReader(data[i:]))
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return 0, 0, nil, err
		}
		valEnd := i + int(dec.InputOffset())
		ms = append(ms, member{key: key, keyStart: keyStart, valStart: valEnd - len(raw), valEnd: valEnd})
		i = skipSpace(data, valEnd)
		if data[i] == '}' {
			return open, i, ms, nil
		}
		i = skipSpace(data, i+1) // past ','
	}
}

func skipSpace(data []byte, i int) int {
	for i < len(data) && (data[i] == ' ' || data[i] == '\t' || data[i] == '\n' || data[i] == '\r') {
		i++
	}
	return i
}

// findMember returns the index of the only member named key, -1 when absent, or an error when it appears twice
// (Claude Code would read one of them, and ateam cannot tell which).
func findMember(ms []member, key string) (int, error) {
	found := -1
	for i, m := range ms {
		if m.key == key {
			if found >= 0 {
				return -1, fmt.Errorf("%q appears more than once", key)
			}
			found = i
		}
	}
	return found, nil
}

func splice(data []byte, start, end int, with []byte) []byte {
	out := make([]byte, 0, len(data)-(end-start)+len(with))
	out = append(out, data[:start]...)
	out = append(out, with...)
	return append(out, data[end:]...)
}

// commandSpan locates the "command" member inside the statusLine object value (offsets into the object bytes).
func commandSpan(obj []byte) (start, end int, cmd string, err error) {
	_, _, ms, err := objectMembers(obj)
	if err != nil {
		return 0, 0, "", fmt.Errorf("statusLine: %w", err)
	}
	i, err := findMember(ms, "command")
	if err != nil {
		return 0, 0, "", fmt.Errorf("statusLine: %w", err)
	}
	if i < 0 {
		return 0, 0, "", errors.New("statusLine has no command")
	}
	m := ms[i]
	if err := json.Unmarshal(obj[m.valStart:m.valEnd], &cmd); err != nil {
		return 0, 0, "", errors.New("statusLine command is not a string")
	}
	return m.valStart, m.valEnd, cmd, nil
}

// createdFile is the whole settings file install writes when there was none.
func createdFile(obj []byte) []byte {
	return []byte("{\n  \"statusLine\": " + string(obj) + "\n}\n")
}

// installEdit returns the settings bytes with the wrapper installed. data is nil when the file does not exist.
// already reports a valid wrapper already in place, in which case out is data unchanged.
func installEdit(data []byte, exists bool, exe string) (out []byte, already bool, err error) {
	if !exists {
		s := wrapState{V: 1, File: stateAbsent, StatusLine: stateAbsent}
		return createdFile(insertedObject(jsonString(wrapperCommand(exe, s)))), false, nil
	}
	open, _, ms, err := objectMembers(data)
	if err != nil {
		return nil, false, err
	}
	i, err := findMember(ms, "statusLine")
	if err != nil {
		return nil, false, err
	}
	if i < 0 {
		s := wrapState{V: 1, File: statePresent, StatusLine: stateAbsent}
		obj := insertedObject(jsonString(wrapperCommand(exe, s)))
		if len(ms) == 0 {
			return splice(data, open+1, open+1, append([]byte("\n  \"statusLine\": "), obj...)), false, nil
		}
		last := ms[len(ms)-1].valEnd
		return splice(data, last, last, append([]byte(",\n  \"statusLine\": "), obj...)), false, nil
	}
	m := ms[i]
	obj := data[m.valStart:m.valEnd]
	cs, ce, cmd, err := commandSpan(obj)
	if err != nil {
		return nil, false, err
	}
	if oldExe, s, ok := parseWrapper(cmd); ok {
		if oldExe == exe {
			return data, true, nil
		}
		// The binary moved: point the wrapper at the new one, keeping its state, so uninstall still restores.
		return splice(data, m.valStart+cs, m.valStart+ce, jsonString(wrapperCommand(exe, s))), false, nil
	}
	sum := sha256.Sum256(obj)
	s := wrapState{V: 1, Raw: string(obj[cs:ce]), File: statePresent, StatusLine: statePresent, SHA: hex.EncodeToString(sum[:])}
	return splice(data, m.valStart+cs, m.valStart+ce, jsonString(wrapperCommand(exe, s))), false, nil
}

// uninstallEdit returns the settings bytes with ateam's edit reversed, or remove when the file should be deleted
// because install created it and nothing else was added. It refuses, with the reason, anything that is not exactly
// the wrapper install wrote (design D3).
func uninstallEdit(data []byte) (out []byte, remove bool, err error) {
	open, _, ms, err := objectMembers(data)
	if err != nil {
		return nil, false, err
	}
	i, err := findMember(ms, "statusLine")
	if err != nil {
		return nil, false, err
	}
	if i < 0 {
		return nil, false, errors.New("no statusLine setting; nothing to uninstall")
	}
	m := ms[i]
	obj := data[m.valStart:m.valEnd]
	cs, ce, cmd, err := commandSpan(obj)
	if err != nil {
		return nil, false, err
	}
	_, s, ok := parseWrapper(cmd)
	if !ok {
		return nil, false, fmt.Errorf("the status line command is not ateam's wrapper: %q", cmd)
	}
	if !bytes.Equal(obj[cs:ce], jsonString(cmd)) {
		return nil, false, errors.New("the status line command was rewritten since install")
	}
	if s.StatusLine == statePresent {
		orig := splice(obj, cs, ce, []byte(s.Raw))
		sum := sha256.Sum256(orig)
		if hex.EncodeToString(sum[:]) != s.SHA {
			return nil, false, errors.New("the status line was changed since install (a member other than its command differs)")
		}
		return splice(data, m.valStart+cs, m.valStart+ce, []byte(s.Raw)), false, nil
	}
	if !bytes.Equal(obj, insertedObject(jsonString(cmd))) {
		return nil, false, errors.New("the status line was changed since install")
	}
	if s.File == stateAbsent && bytes.Equal(data, createdFile(obj)) {
		return nil, true, nil
	}
	switch {
	case i > 0: // ateam appended after the previous member: drop the comma, the member and its leading space
		out = splice(data, ms[i-1].valEnd, m.valEnd, nil)
	case len(ms) > 1: // members were added after it: drop it with its comma up to the next key
		out = splice(data, m.keyStart, ms[i+1].keyStart, nil)
	default: // the only member: ateam inserted it straight after the opening brace
		out = splice(data, open+1, m.valEnd, nil)
	}
	if !json.Valid(out) {
		return nil, false, errors.New("the settings around the status line changed so that removing it would break the file")
	}
	return out, false, nil
}

// settingsLockWait bounds how long install or uninstall waits for another ateam install or uninstall.
const settingsLockWait = 10 * time.Second

// beforeSettingsReplace is a test seam, nil in production: called after the final re-read check is prepared and
// before it runs, so a test can change the file in between.
var beforeSettingsReplace func()

// InstallStatusLine installs the wrapper in the settings file at path, running exe. It reports whether it changed
// anything.
func InstallStatusLine(path, exe string) (changed bool, err error) {
	return editSettings(path, func(data []byte, exists bool) ([]byte, bool, error) {
		out, already, err := installEdit(data, exists, exe)
		return out, !already, err
	})
}

// UninstallStatusLine reverses InstallStatusLine on the settings file at path.
func UninstallStatusLine(path string) error {
	_, err := editSettings(path, func(data []byte, exists bool) ([]byte, bool, error) {
		if !exists {
			return nil, false, fmt.Errorf("%s does not exist; nothing to uninstall", path)
		}
		out, remove, err := uninstallEdit(data)
		if remove {
			return nil, true, err
		}
		return out, true, err
	})
	return err
}

// editSettings applies edit to the settings file under ateam's settings lock, writing through a symlink to its
// target with a temporary file and rename. Just before replacing, it re-reads the target and writes nothing if it
// changed. That check is the whole guarantee (owner ruling Q1, design D3): a write by Claude Code after it and before
// the rename is overwritten. edit returns nil bytes with write true to delete the file.
func editSettings(path string, edit func(data []byte, exists bool) (out []byte, write bool, err error)) (bool, error) {
	unlock, err := lockFile(filepath.Join(cacheDir(), "statusline-settings.lock"), settingsLockWait)
	if err != nil {
		return false, err
	}
	defer unlock()

	target, err := settingsTarget(path)
	if err != nil {
		return false, err
	}
	data, err := os.ReadFile(target)
	exists := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	mode := fs.FileMode(0o600)
	if exists {
		info, err := os.Stat(target)
		if err != nil {
			return false, err
		}
		mode = info.Mode().Perm()
	}
	out, write, err := edit(data, exists)
	if err != nil || !write {
		return false, err
	}

	dir := filepath.Dir(target)
	var tmp string
	if out != nil {
		// Only the settings path itself gets its directory created (~/.claude on a fresh machine); a link's target
		// directory is the user's to make, so writing through a link into a missing directory fails below.
		if target == path {
			if err := os.MkdirAll(dir, 0o700); err != nil {
				return false, err
			}
		}
		f, err := os.CreateTemp(dir, ".settings-*.json")
		if err != nil {
			return false, err
		}
		tmp = f.Name()
		_, werr := f.Write(out)
		cerr := f.Close()
		if werr == nil {
			werr = cerr
		}
		if werr == nil {
			werr = os.Chmod(tmp, mode)
		}
		if werr != nil {
			_ = os.Remove(tmp)
			return false, werr
		}
	}
	if beforeSettingsReplace != nil {
		beforeSettingsReplace()
	}
	now, err := os.ReadFile(target)
	nowExists := err == nil
	if nowExists != exists || !bytes.Equal(now, data) {
		if tmp != "" {
			_ = os.Remove(tmp)
		}
		return false, fmt.Errorf("%s changed while ateam was editing it; nothing was written, run the command again", path)
	}
	if out == nil {
		return true, os.Remove(target)
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return false, err
	}
	return true, nil
}

// settingsTarget follows path's symlink chain to the file edits write through, so a symlinked settings file stays a
// link (review R1 on PR #753). Each link's text is taken relative to the link's directory without lexical cleaning,
// and its directory part is resolved by the filesystem, so a symlinked directory followed by '..' (round 2) lands
// where the operating system lands; only the final name may be missing. A missing directory or a chain over 40 links
// (a loop) is refused; a link naming a directory is refused when the edit reads it.
func settingsTarget(path string) (string, error) {
	target := path
	for hops := 0; ; hops++ {
		info, err := os.Lstat(target)
		if errors.Is(err, fs.ErrNotExist) || err == nil && info.Mode()&fs.ModeSymlink == 0 {
			return target, nil
		}
		if err != nil {
			return "", err
		}
		if hops == 40 {
			return "", fmt.Errorf("%s: too many levels of symbolic links", path)
		}
		dest, err := os.Readlink(target)
		if err != nil {
			return "", err
		}
		if !filepath.IsAbs(dest) {
			dest = filepath.Dir(target) + string(filepath.Separator) + dest // not Join: Join would clean '..' lexically
		}
		cut := strings.LastIndexByte(dest, filepath.Separator)
		dir := dest[:cut]
		if dir == "" {
			dir = string(filepath.Separator)
		}
		if dir, err = filepath.EvalSymlinks(dir); err != nil {
			return "", err
		}
		target = filepath.Join(dir, dest[cut+1:])
	}
}

// cacheDir is ateam's per-user cache directory, holding the status line log and the settings lock.
func cacheDir() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "ateam")
}

// lockFile takes an exclusive flock on path, retrying a non-blocking attempt until wait has passed. The kernel
// releases it when the process exits, so a killed holder leaves no stale lock.
func lockFile(path string, wait time.Duration) (unlock func(), err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(wait)
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return func() {
				_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
				_ = f.Close()
			}, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) || !time.Now().Before(deadline) {
			_ = f.Close()
			return nil, fmt.Errorf("lock %s: %w", path, err)
		}
		time.Sleep(2 * time.Millisecond)
	}
}
