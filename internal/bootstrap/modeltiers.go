package bootstrap

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/c360studio/ateam/internal/review"
	toml "github.com/pelletier/go-toml/v2"
)

// referenceTiers is a copy of ateam's own model_tiers; TestReferenceTiersMatchPolicy fails when the two drift.
//
//go:embed reference-tiers.json
var referenceTiers []byte

var tierOrder = []string{"frontier", "workhorse", "light"}

// tierIndex maps each loose provider:model entry to its tier name.
func tierIndex(t review.ModelTiers) map[string]string {
	idx := map[string]string{}
	for name, entries := range map[string][]string{"frontier": t.Frontier, "workhorse": t.Workhorse, "light": t.Light} {
		for _, e := range entries {
			idx[looseEntry(e)] = name
		}
	}
	return idx
}

// looseEntry repeats the merge gate's matching (internal/review/compare.go loose): case and runs of spaces are
// ignored. It is copied rather than exported because internal/review is a gate directory.
func looseEntry(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), "-") }

// readPolicyTiers returns the repository's tiers, or false when there is no parsable policy (other checks report that).
func readPolicyTiers(root string) (review.ModelTiers, bool) {
	data, err := os.ReadFile(filepath.Join(root, reviewPolicyPath))
	if err != nil {
		return review.ModelTiers{}, false
	}
	p, err := review.ParsePolicy(data)
	if err != nil {
		return review.ModelTiers{}, false
	}
	return p.ModelTiers, true
}

// CheckReferenceTiers warns when the repository's model_tiers rank a model differently from ateam's reference
// table, or lack a reference entry (#505 D1). It never fails --check: a re-tiering upstream must not turn every
// adopter's verify red (D2).
func CheckReferenceTiers(root string) []string {
	tiers, ok := readPolicyTiers(root)
	if !ok {
		return nil
	}
	var ref struct {
		ModelTiers review.ModelTiers `json:"model_tiers"`
	}
	if err := json.Unmarshal(referenceTiers, &ref); err != nil {
		return []string{"model_tiers: reference table unreadable: " + err.Error()}
	}
	return compareTiers(tierIndex(tiers), ref.ModelTiers)
}

func compareTiers(have map[string]string, ref review.ModelTiers) []string {
	var warnings, missing []string
	for _, tier := range tierOrder {
		for _, e := range refEntries(ref, tier) {
			got, ok := have[looseEntry(e)]
			switch {
			case !ok:
				missing = append(missing, e)
			case got != tier:
				warnings = append(warnings, fmt.Sprintf("%s: model_tiers ranks %s %s, ateam's reference table ranks it %s", reviewPolicyPath, e, got, tier))
			}
		}
	}
	if len(missing) > 0 {
		warnings = append(warnings, fmt.Sprintf("%s: model_tiers lacks %d entries of ateam's reference table: %s", reviewPolicyPath, len(missing), strings.Join(missing, ", ")))
	}
	return warnings
}

func refEntries(t review.ModelTiers, tier string) []string {
	switch tier {
	case "frontier":
		return t.Frontier
	case "workhorse":
		return t.Workhorse
	}
	return t.Light
}

// hostModel is one model a host configuration file names.
type hostModel struct {
	provider, model, source string
}

// CheckHostConfigModels warns on each model a Claude, Codex or Gemini configuration names that model_tiers cannot
// rank (#505 D3). Missing or unreadable files are skipped: CI and single-host machines have none of them.
func CheckHostConfigModels(root string) []string {
	tiers, ok := readPolicyTiers(root)
	if !ok {
		return nil
	}
	idx := tierIndex(tiers)
	var warnings []string
	for _, m := range discoverHostModels(root) {
		if _, ok := idx[m.provider+":"+looseEntry(m.model)]; !ok {
			warnings = append(warnings, fmt.Sprintf("%s names %s:%s, which %s model_tiers does not rank; the merge gate treats it as unranked", m.source, m.provider, m.model, reviewPolicyPath))
		}
	}
	return warnings
}

func discoverHostModels(root string) []hostModel {
	home, _ := os.UserHomeDir()
	var out []hostModel
	claudeFiles := []string{filepath.Join(root, ".claude", "settings.json"), filepath.Join(root, ".claude", "settings.local.json")}
	agentDirs := []string{filepath.Join(root, ".claude", "agents")}
	geminiFiles := []string{filepath.Join(root, ".gemini", "settings.json")}
	codexFiles := []string{filepath.Join(root, ".codex", "config.toml")}
	if home != "" {
		claudeFiles = append(claudeFiles, filepath.Join(home, ".claude", "settings.json"))
		agentDirs = append(agentDirs, filepath.Join(home, ".claude", "agents"))
		geminiFiles = append(geminiFiles, filepath.Join(home, ".gemini", "settings.json"))
	}
	if p, err := codexConfigPath(); err == nil {
		codexFiles = append(codexFiles, p)
	}
	for _, f := range claudeFiles {
		var s struct {
			Model string `json:"model"`
		}
		if readJSON(f, &s) {
			out = appendModel(out, "claude", s.Model, f)
		}
	}
	for _, dir := range agentDirs {
		files, _ := filepath.Glob(filepath.Join(dir, "*.md"))
		for _, f := range files {
			out = appendModel(out, "claude", frontmatterModel(f), f)
		}
	}
	for _, f := range codexFiles {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var c struct {
			Model    string `toml:"model"`
			Profiles map[string]struct {
				Model string `toml:"model"`
			} `toml:"profiles"`
		}
		if toml.Unmarshal(data, &c) != nil {
			continue
		}
		out = appendModel(out, "codex", c.Model, f)
		names := make([]string, 0, len(c.Profiles))
		for n := range c.Profiles {
			names = append(names, n)
		}
		slices.Sort(names)
		for _, n := range names {
			out = appendModel(out, "codex", c.Profiles[n].Model, f+" [profiles."+n+"]")
		}
	}
	for _, f := range geminiFiles {
		// Gemini settings carry the model as "model": {"name": ...}; older files use a bare string.
		var s struct {
			Model json.RawMessage `json:"model"`
		}
		if !readJSON(f, &s) || len(s.Model) == 0 {
			continue
		}
		var name string
		if json.Unmarshal(s.Model, &name) != nil {
			var obj struct {
				Name string `json:"name"`
			}
			_ = json.Unmarshal(s.Model, &obj)
			name = obj.Name
		}
		out = appendModel(out, "gemini", name, f)
	}
	return out
}

func readJSON(path string, v any) bool {
	data, err := os.ReadFile(path)
	return err == nil && json.Unmarshal(data, v) == nil
}

// appendModel skips empty and inherit values and drops a Claude context suffix such as opus[1m].
func appendModel(out []hostModel, provider, model, source string) []hostModel {
	model = strings.TrimSpace(model)
	if i := strings.Index(model, "["); i > 0 {
		model = model[:i]
	}
	if model == "" || strings.EqualFold(model, "inherit") {
		return out
	}
	return append(out, hostModel{provider, model, source})
}

// frontmatterModel reads a model: line from a Markdown file's leading --- block.
func frontmatterModel(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return ""
	}
	for _, l := range lines[1:] {
		if strings.TrimSpace(l) == "---" {
			return ""
		}
		if v, ok := strings.CutPrefix(l, "model:"); ok {
			return strings.Trim(strings.TrimSpace(v), `"'`)
		}
	}
	return ""
}
