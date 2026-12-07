package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// NestedStateNotice names each .ateam/state.json in cwd or an ancestor of it below root, root excluded, that an
// earlier ateam made when a nested AGENTS.md was taken for the root (#621). It lists every handoff slot read-only,
// or the path alone when the file is unreadable or malformed, and writes nothing. cwd at or outside root yields "".
func NestedStateNotice(cwd, root string) string {
	rel, err := filepath.Rel(root, cwd)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return ""
	}
	var b strings.Builder
	for dir := cwd; dir != root; dir = filepath.Dir(dir) {
		path := CacheFilePath(dir)
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		fmt.Fprintf(&b, "Nested state (no longer read since #621): %s\n", filepath.Dir(path))
		var nested struct {
			Handoffs    map[string]*Handoff `json:"handoffs"`
			LastHandoff *Handoff            `json:"last_handoff"`
		}
		if err != nil || json.Unmarshal(data, &nested) != nil {
			continue
		}
		slots := nested.Handoffs
		if len(slots) == 0 && nested.LastHandoff != nil {
			slots = map[string]*Handoff{HandoffSlotKey(nested.LastHandoff.Agent, nested.LastHandoff.Branch): nested.LastHandoff}
		}
		keys := make([]string, 0, len(slots))
		for key, h := range slots {
			if h != nil {
				keys = append(keys, key)
			}
		}
		sort.Strings(keys)
		for _, key := range keys {
			h := slots[key]
			fmt.Fprintf(&b, "    handoff: %s (%s, %s)\n", cleanTaskText(h.Goal), key, formatHandoffRelativeAge(h.UpdatedAt))
		}
	}
	return b.String()
}
