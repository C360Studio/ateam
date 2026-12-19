// Package mcpserver implements the low-tax (<300 token) stdio MCP server for ateam.
package mcpserver

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/c360studio/ateam/internal/hook"
	"github.com/c360studio/ateam/internal/state"
	"github.com/c360studio/ateam/internal/taskrunner"
)

// MaxSchemaTokens is the strict upper bound on total MCP tool schema tokens (~4 chars/token).
const MaxSchemaTokens = 300

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id,omitempty"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// ToolDef represents a compact MCP tool definition.
type ToolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

// Tools returns the 2 multiplexed tools kept strictly under 300 tokens total.
func Tools() []ToolDef {
	return []ToolDef{
		{
			Name:        "ateam_state",
			Description: "Reconcile pickup/handoff, OpenSpec queue, shortcut debt, board, or Ponytail mode.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"action": map[string]any{
						"type": "string",
						"enum": []string{"pickup", "handoff", "read_handoff", "debt", "mode", "spec_queue", "spec_check", "board", "sync", "next", "queue_check"},
					},
					"mode":          map[string]any{"type": "string"},
					"slot":          map[string]any{"type": "string"},
					"agent":         map[string]any{"type": "string"},
					"goal":          map[string]any{"type": "string", "description": "handoff: required"},
					"addresses":     map[string]any{"type": "string"},
					"constraints":   map[string]any{"type": "string"},
					"done_when":     map[string]any{"type": "string"},
					"checks_to_run": map[string]any{"type": "string"},
					"post":          map[string]any{"type": "boolean", "description": "handoff: omitted or true posts a PR comment; false saves locally only"},
					"force":         map[string]any{"type": "boolean"},
					"scope":         map[string]any{"type": "string", "enum": []string{"open", "done", "all"}},
					"limit":         map[string]any{"type": "integer"},
					"after":         map[string]any{"type": "string"},
					"dir":           map[string]any{"type": "string"},
					"milestone":     map[string]any{"type": "string"},
				},
				"required": []string{"action"},
			},
		},
		{
			Name:        "ateam_task",
			Description: "List or run a standardized Taskfile.yml target.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"target": map[string]any{"type": "string"},
					"args":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
					"dir":    map[string]any{"type": "string"},
				},
			},
		},
	}
}

// EstimateSchemaTokens estimates the token count of the serialized tools/list payload (~4 bytes/token).
func EstimateSchemaTokens() (int, int, error) {
	data, err := json.Marshal(Tools())
	if err != nil {
		return 0, 0, err
	}
	bytesLen := len(data)
	return (bytesLen + 3) / 4, bytesLen, nil
}

// Serve runs the JSON-RPC 2.0 MCP server over stdin and stdout.
func Serve(ctx context.Context, root string, in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	enc := json.NewEncoder(out)
	sessionID := resolveEnvSessionID()
	serverBuildLabel := state.BuildLabel()
	_, fullRev, _ := state.BuildRevision()
	unregister := state.RegisterMCPProcess(root, serverBuildLabel, fullRev)
	defer unregister()

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			_ = enc.Encode(rpcResponse{
				JSONRPC: "2.0",
				Error:   &rpcError{Code: -32700, Message: "parse error"},
			})
			continue
		}
		// A request without an id is a JSON-RPC notification, which gets no response (#621).
		if req.ID == nil {
			continue
		}
		resp := handleRPC(ctx, root, req, &sessionID, serverBuildLabel)
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func resolveEnvSessionID() string {
	return state.ResolveEnvSessionID()
}

func extractInitSessionID(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var p struct {
		SessionID      string `json:"sessionId"`
		SessionIDSnake string `json:"session_id"`
		ConversationID string `json:"conversationId"`
		Meta           struct {
			SessionID      string `json:"sessionId"`
			SessionIDSnake string `json:"session_id"`
			ConversationID string `json:"conversationId"`
		} `json:"_meta"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return ""
	}
	for _, candidate := range []string{p.SessionID, p.SessionIDSnake, p.ConversationID, p.Meta.SessionID, p.Meta.SessionIDSnake, p.Meta.ConversationID} {
		if s := strings.TrimSpace(candidate); s != "" {
			return s
		}
	}
	return ""
}

func resolveEffectiveSessionID(st *state.State, explicit ...string) string {
	for _, s := range explicit {
		if trimmed := strings.TrimSpace(s); trimmed != "" {
			return trimmed
		}
	}
	if envID := resolveEnvSessionID(); envID != "" {
		return envID
	}
	if st != nil && st.Writer != nil && st.Writer.PID > 0 && state.IsProcessAlive(st.Writer.PID) {
		if st.Writer.PID == state.ResolveClientPID() || st.Writer.PID == os.Getpid() {
			return strings.TrimSpace(st.Writer.SessionID)
		}
	}
	return ""
}

func handleRPC(ctx context.Context, root string, req rpcRequest, sessionID *string, serverBuildLabel string) rpcResponse {
	switch req.Method {
	case "initialize":
		if initSess := extractInitSessionID(req.Params); initSess != "" && sessionID != nil {
			*sessionID = initSess
		}
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": "2024-11-05",
				"serverInfo":      map[string]any{"name": "ateam", "version": state.ReleaseVersion() + " (" + serverBuildLabel + ")"},
				"capabilities": map[string]any{
					"tools":     map[string]any{},
					"prompts":   map[string]any{},
					"resources": map[string]any{},
				},
			},
		}
	case "ping":
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}
	case "tools/list":
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"tools": Tools()}}
	case "tools/call":
		curSess := ""
		if sessionID != nil {
			curSess = *sessionID
		}
		return handleToolCall(ctx, root, req, curSess, serverBuildLabel)
	case "prompts/list":
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"prompts": listPrompts()}}
	case "prompts/get":
		return handlePromptGet(root, req)
	case "resources/list":
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"resources": listResources()}}
	case "resources/read":
		curSess := ""
		if sessionID != nil {
			curSess = *sessionID
		}
		return handleResourceRead(ctx, root, req, curSess, serverBuildLabel)
	default:
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: "method not found: " + req.Method},
		}
	}
}

func handleToolCall(ctx context.Context, root string, req rpcRequest, sessionID, serverBuildLabel string) rpcResponse {
	var call struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(req.Params, &call); err != nil {
		return rpcErrorResp(req.ID, -32602, "invalid tool call params")
	}

	switch call.Name {
	case "ateam_state":
		text, isErr := execStateTool(ctx, root, call.Arguments, sessionID, serverBuildLabel)
		return toolTextResp(req.ID, text, isErr)
	case "ateam_task":
		text, isErr := execTaskTool(ctx, root, call.Arguments)
		return toolTextResp(req.ID, text, isErr)
	default:
		return rpcErrorResp(req.ID, -32602, "unknown tool: "+call.Name)
	}
}

type stateArgs struct {
	Action         string `json:"action"`
	Mode           string `json:"mode"`
	Agent          string `json:"agent"`
	Goal           string `json:"goal"`
	Addresses      string `json:"addresses"`
	Constraints    string `json:"constraints"`
	DoneWhen       string `json:"done_when"`
	ChecksToRun    string `json:"checks_to_run"`
	Post           *bool  `json:"post"`
	Force          bool   `json:"force"`
	SessionID      string `json:"session_id"`
	ConversationID string `json:"conversationId"`
	Slot           string `json:"slot"`
	Scope          string `json:"scope"`
	Limit          int    `json:"limit"`
	After          string `json:"after"`
	Dir            string `json:"dir"`
	Milestone      string `json:"milestone"`
}

// execStateTool runs an ateam_state call in the checkout its dir names, else in the server's root. The
// server keeps the directory its client launched it in, so a session that claimed a linked worktree would
// otherwise hand off into the main checkout's slot and skip the worktree PR's comment (#534).
func execStateTool(ctx context.Context, root string, rawArgs json.RawMessage, connSessionID, serverBuildLabel string) (string, bool) {
	var args stateArgs
	// Absent arguments stay valid for actions that need none; a wrong-type field fails the call (#266).
	if len(rawArgs) > 0 {
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return "invalid arguments: " + err.Error(), true
		}
	}
	// Refused before the refresh so a blank goal writes no cache, releases no lease, and posts nothing (#266).
	if args.Action == "handoff" && strings.TrimSpace(args.Goal) == "" {
		return "handoff: goal is required", true
	}
	callRoot, err := state.ResolveCheckout(root, args.Dir)
	if err != nil {
		return err.Error(), true
	}
	warning := ""
	if strings.TrimSpace(args.Dir) == "" {
		if other := leaseElsewhere(root, resolveEffectiveSessionID(nil, args.SessionID, args.ConversationID, connSessionID)); other != "" {
			if args.Action == "handoff" {
				return fmt.Sprintf("handoff: this session's writer lease is in %s, not %s; pass \"dir\": %q to hand off there, or \"dir\": %q to hand off here", other, root, other, root), true
			}
			warning = fmt.Sprintf("WARNING: this session's writer lease is in %s; pass \"dir\" to act there", other)
		}
	}
	text, isErr := runStateAction(ctx, callRoot, args, connSessionID, serverBuildLabel)
	if warning != "" {
		text = strings.TrimRight(text, "\n") + "\n" + warning + "\n"
	}
	return text, isErr
}

// runSync is the MCP sync action: the CLI's JSON, with a commit-status warning appended instead of on stderr.
func runSync(ctx context.Context, root string) (string, bool) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	res, err := state.Sync(ctx, root, "")
	if err != nil {
		return "sync: " + err.Error(), true
	}
	data, _ := json.MarshalIndent(res, "", "  ")
	text := string(data) + "\n"
	if res.StatusWarning != "" {
		text += res.StatusWarning + "\n"
	}
	return text, false
}

// syncWarning is the CLI's stderr line for a failed forge sync, appended to the MCP result instead.
func syncWarning(st *state.State) string {
	if msg := strings.TrimSpace(st.BoardSyncError); msg != "" {
		return "WARNING: forge sync failed, computed from the cache: " + state.Printable(msg) + "\n"
	}
	return ""
}

// leaseElsewhere returns the one other checkout holding the caller's live writer lease, or "" when the
// lease is in root, in no checkout, or in more than one, since then there is no single place to name (#534).
func leaseElsewhere(root, callerSessionID string) string {
	held := state.CallerLeaseCheckouts(root, callerSessionID)
	if len(held) != 1 {
		return ""
	}
	if a, err := filepath.EvalSymlinks(held[0]); err == nil {
		if b, err := filepath.EvalSymlinks(root); err == nil && a == b {
			return ""
		}
	}
	return held[0]
}

func runStateAction(ctx context.Context, root string, args stateArgs, connSessionID, serverBuildLabel string) (string, bool) {
	// read_handoff returns before the refresh and identity resolution below: reading
	// another slot must not write the cache or change who this session is (#196).
	if args.Action == "read_handoff" {
		text, err := state.ReadHandoff(root, args.Slot)
		if err != nil {
			return err.Error(), true
		}
		return text, false
	}

	// sync refreshes and saves the cache itself, exactly as `ateam state sync` does (#642 D2).
	if args.Action == "sync" {
		return runSync(ctx, root)
	}

	var (
		st  *state.State
		err error
	)
	if args.Action == "pickup" || args.Action == "board" || args.Action == "next" || args.Action == "queue_check" {
		st, err = state.RefreshWithBestEffortSync(ctx, root, 30*time.Second)
	} else {
		st, err = state.Refresh(ctx, root, false)
	}
	if err != nil {
		return err.Error(), true
	}
	st.CurrentSessionID = resolveEffectiveSessionID(st, args.SessionID, args.ConversationID, connSessionID)
	st.CurrentAgent = state.ResolveActiveAgentForSession(root, args.Agent, st.CurrentSessionID, st.Git.Branch, st.Writer)

	switch args.Action {
	case "pickup":
		state.ReconcilePickup(root, st, args.Agent, st.CurrentSessionID)
		st.PopulateMCPProvenance(ctx, root, serverBuildLabel)
		return state.BuildPickupSummary(st), false
	case "handoff":
		h := state.Handoff{
			Goal:          args.Goal,
			Addresses:     args.Addresses,
			Constraints:   args.Constraints,
			DoneWhen:      args.DoneWhen,
			ChecksToRun:   args.ChecksToRun,
			Agent:         st.EffectiveAgent(),
			SessionID:     st.CurrentSessionID,
			Branch:        st.Git.Branch,
			CheckpointSHA: st.Git.HeadSHA,
			Dirty:         st.Git.Dirty,
			UpdatedAt:     time.Now().UTC(),
		}
		if h.Addresses == "" {
			h.Addresses = fmt.Sprintf("branch %s, SHA %s", st.Git.Branch, st.Git.HeadSHA)
		}
		kept, err := state.SaveHandoffReleasingLease(root, h, args.Force, st.CurrentSessionID, func(cur *state.State) {
			cur.CurrentAgent = st.CurrentAgent
		})
		if err != nil {
			// A *state.LeaseReleaseError names the saved handoff; the forge post is skipped either way (#265).
			return err.Error(), true
		}
		prompt := state.FormatFiveFieldPrompt(h)
		shouldPost := args.Post == nil || *args.Post
		statusLine := "PR comment: skipped (post=false)"
		if shouldPost {
			if st.Forge.Provider == state.ForgeLocal {
				statusLine = "PR comment: skipped (local forge)"
			} else {
				post, postErr := state.PostPRHandoffComment(ctx, root, st.Forge, h.Branch, prompt)
				if errors.Is(postErr, state.ErrPostUncertain) {
					statusLine = fmt.Sprintf("PR comment: uncertain (%v)", postErr)
				} else if postErr != nil {
					statusLine = fmt.Sprintf("PR comment: skipped (%v)", postErr)
				} else if !post.Posted {
					statusLine = "PR comment: skipped (no open PR for branch)"
				} else {
					statusLine = "PR comment: posted"
					if post.Existing {
						statusLine += " (already on PR)"
					}
					if state.CommitStatusesEnabled(root) && post.HeadSHA != "" {
						// A status error is reported here and never fails the handoff (#302).
						res, statusErr := state.HandoffCommitStatuses(ctx, root, st, post, h)
						if statusErr != nil {
							statusLine += fmt.Sprintf("\ncommit statuses: error (%v; %s)", statusErr, res)
						} else {
							statusLine += "\ncommit statuses: " + res.String()
						}
					}
				}
			}
		}
		if kept != nil {
			statusLine += fmt.Sprintf("\nwriter lease: kept (held by %s session %s)", kept.Agent, kept.SessionID)
		}
		if strings.TrimSpace(h.SessionID) == "" {
			statusLine += "\nwarning: " + state.HandoffNoSessionWarning(h)
		}
		return prompt + statusLine + "\n", false
	case "debt":
		data, _ := json.MarshalIndent(st.Shortcuts, "", "  ")
		return string(data), false
	case "mode":
		if args.Mode != "" {
			m, ok := state.NormalizeMode(args.Mode)
			if !ok {
				return "invalid mode: " + args.Mode, true
			}
			updated, err := state.Update(root, func(cur *state.State) error {
				cur.Mode = m
				return nil
			})
			if err != nil {
				return err.Error(), true
			}
			st = updated
		}
		return fmt.Sprintf("active mode: %s\n%s", st.Mode, hook.LadderPrompt(st.Mode)), false
	case "spec_queue":
		out, _ := state.FormatOpenSpecQueue(st.OpenSpecQueue)
		return out, false
	case "spec_check":
		out, code, err := state.RunSpecCheck(ctx, root, "")
		if err != nil || code != 0 {
			return fmt.Sprintf("%s\n%v", out, err), true
		}
		return out, false
	case "board":
		// Agents get open work by default; counts and the notice keep the omitted done total visible (#199 OQ1).
		q := state.BoardQuery{Scope: args.Scope, Limit: args.Limit, After: args.After}
		if q.Scope == "" {
			q.Scope = state.BoardScopeOpen
		}
		snap, err := st.BoardView(q)
		if err != nil {
			return "board: " + err.Error(), true
		}
		if args.Scope == "" && snap.Counts["done"] > 0 {
			omitted := fmt.Sprintf("%d done cards omitted; pass scope \"done\" or \"all\" to read them", snap.Counts["done"])
			if snap.Notice != "" {
				omitted = snap.Notice + "; " + omitted
			}
			snap.Notice = omitted
		}
		data, _ := json.MarshalIndent(snap, "", "  ")
		return string(data), false
	case "next":
		res := st.ComputeNextIn(args.Milestone)
		return res.Format() + st.FormatMilestones() + syncWarning(st), res.Failed()
	case "queue_check":
		res := st.ComputeQueue()
		return res.Format() + syncWarning(st), res.Unavailable == state.NextNotSynced
	default:
		return "unsupported action: " + args.Action, true
	}
}

func execTaskTool(ctx context.Context, root string, rawArgs json.RawMessage) (string, bool) {
	var args struct {
		Target string   `json:"target"`
		Args   []string `json:"args"`
		Dir    string   `json:"dir"`
	}
	if len(rawArgs) > 0 {
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return "invalid arguments: " + err.Error(), true
		}
	}
	root, err := state.ResolveCheckout(root, args.Dir)
	if err != nil {
		return err.Error(), true
	}
	if strings.TrimSpace(args.Target) == "" || args.Target == "list" {
		targets, err := taskrunner.ListTargets(ctx, root)
		if err != nil {
			return err.Error(), true
		}
		data, _ := json.MarshalIndent(targets, "", "  ")
		return string(data), false
	}
	out, err := taskrunner.Run(ctx, root, args.Target, args.Args)
	if err != nil {
		// Run returns the task's output beside its error; keep it so the caller sees why the task stopped.
		if out != "" && !strings.HasSuffix(out, "\n") {
			out += "\n"
		}
		return out + err.Error(), true
	}
	return out, false
}

func listPrompts() []map[string]any {
	return []map[string]any{
		{"name": "pickup", "description": "Reconcile live git/worktree, GitHub/Gitea, OpenSpec, and handoff state"},
		{"name": "handoff", "description": "Checkpoint current work and emit the 5-field pickup prompt"},
		{"name": "preflight", "description": "Select and run Taskfile verification gates for the current diff"},
		{"name": "ponytail", "description": "Apply the Ponytail 6-step decision ladder (on, off)"},
	}
}

func handlePromptGet(root string, req rpcRequest) rpcResponse {
	var p struct {
		Name string `json:"name"`
	}
	_ = json.Unmarshal(req.Params, &p)
	// The name becomes a path, so only a listed prompt is served (#474).
	listed := false
	for _, prompt := range listPrompts() {
		if prompt["name"] == p.Name {
			listed = true
			break
		}
	}
	if !listed {
		return rpcErrorResp(req.ID, -32602, "unknown prompt: "+p.Name)
	}
	skillPath := filepath.Join(root, ".agents", "skills", p.Name, "SKILL.md")
	data, err := os.ReadFile(skillPath)
	if err != nil {
		return rpcErrorResp(req.ID, -32602, "unknown prompt: "+p.Name)
	}
	return rpcResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]any{
			"description": "Canonical skill " + p.Name,
			"messages": []map[string]any{
				{
					"role":    "user",
					"content": map[string]any{"type": "text", "text": string(data)},
				},
			},
		},
	}
}

func listResources() []map[string]any {
	return []map[string]any{
		{"uri": "ateam://state/pickup", "name": "Pickup Summary", "mimeType": "text/plain"},
		{"uri": "ateam://state/board", "name": "PM Board Cards (GitHub/Gitea/Local)", "mimeType": "application/json"},
		{"uri": "ateam://state/shortcuts", "name": "Ponytail Shortcut Debt", "mimeType": "application/json"},
		{"uri": "ateam://state/openspec", "name": "OpenSpec In-Flight Queue", "mimeType": "text/plain"},
	}
}

func handleResourceRead(ctx context.Context, root string, req rpcRequest, connSessionID, serverBuildLabel string) rpcResponse {
	var r struct {
		URI string `json:"uri"`
	}
	_ = json.Unmarshal(req.Params, &r)
	var (
		st  *state.State
		err error
	)
	if r.URI == "ateam://state/pickup" || r.URI == "ateam://state/board" {
		st, err = state.RefreshWithBestEffortSync(ctx, root, 30*time.Second)
	} else {
		st, err = state.Refresh(ctx, root, false)
	}
	if err != nil {
		return rpcErrorResp(req.ID, -32603, err.Error())
	}
	st.CurrentSessionID = resolveEffectiveSessionID(st, connSessionID)
	st.CurrentAgent = state.ResolveActiveAgentForSession(root, "", st.CurrentSessionID, st.Git.Branch, st.Writer)
	var text string
	switch r.URI {
	case "ateam://state/pickup":
		state.ReconcilePickup(root, st, "", st.CurrentSessionID)
		st.PopulateMCPProvenance(ctx, root, serverBuildLabel)
		text = state.BuildPickupSummary(st)
	case "ateam://state/board":
		snap, _ := st.BoardView(state.BoardQuery{}) // an empty query cannot fail
		b, _ := json.MarshalIndent(snap, "", "  ")
		text = string(b)
	case "ateam://state/shortcuts":
		b, _ := json.MarshalIndent(st.Shortcuts, "", "  ")
		text = string(b)
	case "ateam://state/openspec":
		text, _ = state.FormatOpenSpecQueue(st.OpenSpecQueue)
	default:
		return rpcErrorResp(req.ID, -32602, "unknown resource URI: "+r.URI)
	}
	return rpcResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]any{
			"contents": []map[string]any{
				{"uri": r.URI, "text": text},
			},
		},
	}
}

func toolTextResp(id any, text string, isError bool) rpcResponse {
	return rpcResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result: map[string]any{
			"content": []map[string]any{{"type": "text", "text": text}},
			"isError": isError,
		},
	}
}

func rpcErrorResp(id any, code int, msg string) rpcResponse {
	return rpcResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &rpcError{Code: code, Message: msg},
	}
}
