package bootstrap

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/pelletier/go-toml/v2"
)

// CodexHookTrust reports whether Codex has trusted this checkout's project hooks (#311). Codex runs
// .codex/hooks.json only after the user approves it once, and records each approval in its config.toml as a
// [hooks.state."<absolute hooks.json path>:<event>:<i>:<j>"] table; a linked worktree shares its main checkout's.
// An untrusted checkout yields a warning, never a violation: CI and Claude-only machines have no Codex config.
func CodexHookTrust(root string) (status string, warnings []string) {
	if HookSources(root)["codex"] != ".codex/hooks.json" {
		return "not checked: .codex/hooks.json does not carry the ateam hooks", nil
	}
	config, err := codexConfigPath()
	if err != nil {
		return "not checked: cannot resolve the home directory", nil
	}
	data, err := os.ReadFile(config)
	if err != nil {
		return "not checked: no " + config, nil
	}
	var parsed struct {
		Hooks struct {
			State map[string]any `toml:"state"`
		} `toml:"hooks"`
	}
	if err := toml.Unmarshal(data, &parsed); err != nil {
		return "not checked: " + config + ": invalid TOML", nil
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return "not checked: " + err.Error(), nil
	}
	// Matched as written, without EvalSymlinks: a checkout reached through a symlink reads untrusted (#311 OQ2).
	hooksPath := filepath.Join(abs, ".codex", "hooks.json")
	trustedPaths := []string{hooksPath}
	// Codex keys a linked worktree's hooks to its main checkout's .codex/hooks.json (#529), so either path counts.
	if main := mainCheckout(abs); main != "" && main != abs {
		trustedPaths = append(trustedPaths, filepath.Join(main, ".codex", "hooks.json"))
	}
	// shortcut: trust is the key's presence only; trusted_hash is not recomputed, so an edit that revoked trust
	// still reads trusted. Doctor keeps this read so task verify and CI never start codex (#552 D2); switch doctor
	// to CodexHookTrustLive if a doctor run may start codex and write its state.
	var missing []string
	for _, e := range claudeHookEvents {
		event := snakeCase(e.native)
		found := false
		for key := range parsed.Hooks.State {
			for _, path := range trustedPaths {
				if strings.HasPrefix(key, path+":"+event+":") {
					found = true
				}
			}
		}
		if !found {
			missing = append(missing, event)
		}
	}
	if len(missing) == 0 {
		return "trusted", nil
	}
	return "untrusted", []string{fmt.Sprintf(
		".codex/hooks.json: Codex has not trusted %s for %s; run codex in this checkout and approve the project hooks",
		strings.Join(missing, ", "), hooksPath)}
}

// codexConfigPath is Codex's config.toml: under $CODEX_HOME when set, else ~/.codex.
func codexConfigPath() (string, error) {
	if dir := os.Getenv("CODEX_HOME"); dir != "" {
		return filepath.Join(dir, "config.toml"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".codex", "config.toml"), nil
}

// snakeCase maps a native hook event (UserPromptSubmit) to the form Codex keys trust by (user_prompt_submit).
func snakeCase(s string) string {
	var b strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 {
				b.WriteByte('_')
			}
			r = unicode.ToLower(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}

// codexAppServerTimeout bounds the whole codex app-server exchange (#552 D4); tests shorten it.
var codexAppServerTimeout = 5 * time.Second

// codexHook is one hook codex app-server's hooks/list reports (codex-cli 0.172.0). Enabled and TrustStatus are
// pointers so a reply without them reads as a changed protocol, not as a disabled or untrusted hook.
type codexHook struct {
	Key         string  `json:"key"`
	EventName   string  `json:"eventName"`
	Command     string  `json:"command"`
	Enabled     *bool   `json:"enabled"`
	TrustStatus *string `json:"trustStatus"`
}

// CodexHookTrustLive asks codex itself which hooks it would run in root, and whether it trusts them (#552), for
// a launch about to start codex there. It is trusted only when every hook codex lists, from any source, is enabled
// and trusted, and each ateam event has such an ateam hook. It does not first require doctor's hook-file check to
// pass, so a .codex/hooks.json that lost one ateam hook reads untrusted, not "not checked". When codex cannot
// answer (not installed, timeout, an error, or a reply in another shape) it falls back to CodexHookTrust.
func CodexHookTrustLive(ctx context.Context, root string) (status string, warnings []string) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return CodexHookTrust(root)
	}
	hooks, err := codexListHooks(ctx, abs)
	if err != nil {
		return CodexHookTrust(root)
	}
	covered := map[string]bool{}
	for _, h := range hooks {
		if !*h.Enabled || *h.TrustStatus != "trusted" {
			state := *h.TrustStatus
			if !*h.Enabled {
				state = "disabled and " + state
			}
			warnings = append(warnings, fmt.Sprintf("codex reports hook %s as %s", h.Key, state))
			continue
		}
		tokens := hookWords(h.Command, "")
		if !isAteamHook(tokens) {
			continue
		}
		for _, e := range claudeHookEvents {
			if strings.EqualFold(h.EventName, e.native) && hasFlag(tokens, "--event", e.event) {
				covered[e.event] = true
			}
		}
	}
	for _, e := range claudeHookEvents {
		if !covered[e.event] {
			warnings = append(warnings, "codex lists no enabled, trusted ateam hook for "+e.event)
		}
	}
	if len(warnings) > 0 {
		return "untrusted", warnings
	}
	return "trusted", nil
}

// codexListHooks runs codex app-server over stdio (initialize, initialized, hooks/list for cwd) and returns the
// hooks it lists for cwd. Any failure, including a reply missing a hook's enabled or trustStatus, is an error.
func codexListHooks(ctx context.Context, cwd string) ([]codexHook, error) {
	ctx, cancel := context.WithTimeout(ctx, codexAppServerTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "codex", "app-server")
	// A killed codex can leave a child holding stdout open; WaitDelay bounds Wait so the read below ends.
	cmd.WaitDelay = time.Second
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	type result struct {
		hooks []codexHook
		err   error
	}
	done := make(chan result, 1)
	go func() {
		hooks, err := codexExchange(stdin, bufio.NewScanner(stdout), cwd)
		done <- result{hooks, err}
	}()
	var r result
	select {
	case r = <-done:
	case <-ctx.Done():
		r.err = ctx.Err()
	}
	// Closing stdin ends codex app-server (exit 0 in 0.172.0); the context kills it if it does not. A reply followed
	// by a nonzero exit, or by a hang the deadline kills, is still a failed exchange (#552 D1, D4), so it falls back;
	// Wait reports both, since it errors whenever the context cancelled the command.
	_ = stdin.Close()
	if err := cmd.Wait(); r.err == nil && err != nil {
		r.err = err
	}
	if r.err != nil {
		return nil, r.err
	}
	return r.hooks, nil
}

// codexExchange writes the three JSON-RPC messages and reads replies, skipping notifications, until hooks/list's.
func codexExchange(w io.Writer, lines *bufio.Scanner, cwd string) ([]codexHook, error) {
	lines.Buffer(make([]byte, 0, 64*1024), 16<<20)
	type reply struct {
		ID     *int            `json:"id"`
		Method string          `json:"method"`
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	await := func(id int) (json.RawMessage, error) {
		for lines.Scan() {
			var m reply
			if err := json.Unmarshal(lines.Bytes(), &m); err != nil {
				return nil, err
			}
			if m.ID == nil || *m.ID != id || m.Method != "" {
				continue
			}
			if m.Error != nil {
				return nil, errors.New(m.Error.Message)
			}
			return m.Result, nil
		}
		if err := lines.Err(); err != nil {
			return nil, err
		}
		return nil, io.ErrUnexpectedEOF
	}
	send := func(msg map[string]any) error {
		msg["jsonrpc"] = "2.0"
		data, err := json.Marshal(msg)
		if err != nil {
			return err
		}
		_, err = w.Write(append(data, '\n'))
		return err
	}
	if err := send(map[string]any{"id": 1, "method": "initialize", "params": map[string]any{
		"clientInfo": map[string]string{"name": "ateam", "version": "0"}}}); err != nil {
		return nil, err
	}
	if _, err := await(1); err != nil {
		return nil, err
	}
	if err := send(map[string]any{"method": "initialized"}); err != nil {
		return nil, err
	}
	if err := send(map[string]any{"id": 2, "method": "hooks/list", "params": map[string]any{"cwds": []string{cwd}}}); err != nil {
		return nil, err
	}
	raw, err := await(2)
	if err != nil {
		return nil, err
	}
	// Hooks is a pointer so an absent or null list reads as a changed protocol; only an explicit [] means codex
	// lists no hooks (D3).
	var listed struct {
		Data []struct {
			Hooks  *[]codexHook     `json:"hooks"`
			Errors []map[string]any `json:"errors"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &listed); err != nil {
		return nil, err
	}
	if len(listed.Data) != 1 {
		return nil, fmt.Errorf("hooks/list answered for %d directories, want 1", len(listed.Data))
	}
	if len(listed.Data[0].Errors) > 0 {
		return nil, fmt.Errorf("hooks/list reported %d errors", len(listed.Data[0].Errors))
	}
	if listed.Data[0].Hooks == nil {
		return nil, errors.New("hooks/list reply has no hooks list")
	}
	hooks := *listed.Data[0].Hooks
	for _, h := range hooks {
		if h.Enabled == nil || h.TrustStatus == nil {
			return nil, fmt.Errorf("hooks/list hook %q lacks enabled or trustStatus", h.Key)
		}
	}
	return hooks, nil
}
