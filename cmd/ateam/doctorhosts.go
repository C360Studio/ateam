package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// hostManifestRule is one fix a release made to the shipped host manifests
// that a copy kept from an older release lacks (#536): ateam init never writes
// .agents/hosts/, so an adopter's copy keeps the old launch across upgrades.
type hostManifestRule struct {
	hosts   []string // manifest names the rule applies to; nil is every host
	finding string
	since   string // release and issue that required the fix
	stale   func(launch, notify string, m *hostManifest) bool
}

var hostManifestRules = []hostManifestRule{
	{nil, "spells out ateam review notify; write {notify}", "v0.4.11, #516",
		func(launch, notify string, _ *hostManifest) bool {
			return strings.Contains(launch+"\n"+notify, "ateam review notify")
		}},
	{[]string{"herdr", "herdr-cli"}, "launch lacks --from naming the reviewer", "v0.4.11, #516",
		func(launch, _ string, _ *hostManifest) bool { return !strings.Contains(launch, "--from") }},
	{[]string{"herdr", "herdr-cli"}, "codex launch lacks -a never -s workspace-write", "v0.4.11, #515",
		func(launch, _ string, _ *hostManifest) bool {
			return strings.Contains(launch, "codex") &&
				(!strings.Contains(launch, "-a never") || !strings.Contains(launch, "-s workspace-write"))
		}},
	{[]string{"herdr"}, "is a herdr CLI manifest; herdr.toml now means the herdr app (hc), so move it to herdr-cli.toml", "v0.4.12, #537 #558",
		func(_, _ string, m *hostManifest) bool {
			return len(m.Notify.Command) > 0 && m.Notify.Command[0] == "herdr"
		}},
	{[]string{"herdr-cli"}, "codex launch lacks -c check_for_update_on_startup=false", "v0.4.12, #567",
		func(launch, _ string, _ *hostManifest) bool {
			return strings.Contains(launch, "codex") && !strings.Contains(launch, "check_for_update_on_startup=false")
		}},
	{[]string{"enjoy"}, "launch does not say to read the review-pr skill from origin/HEAD", "v0.4.14, #600",
		func(launch, _ string, _ *hostManifest) bool { return !strings.Contains(launch, "origin/HEAD") }},
}

// checkHostManifests warns once per release-required fix each
// .agents/hosts/*.toml lacks, and once for a manifest that does not parse,
// in loadHostManifest's fixed text. Warnings only: a team that deliberately
// differs is never failed by doctor --check (#536 design D3).
func checkHostManifests(root string) []string {
	entries, _ := os.ReadDir(filepath.Join(root, ".agents", "hosts"))
	var warnings []string
	for _, e := range entries {
		host, ok := strings.CutSuffix(e.Name(), ".toml")
		if !ok || e.IsDir() {
			continue
		}
		m, err := loadHostManifest(root, host)
		if err != nil {
			warnings = append(warnings, err.Error())
			continue
		}
		if m == nil {
			continue
		}
		launch := m.Launch.Tool + "\n" + strings.Join(m.Launch.Command, " ")
		notify := m.Notify.Tool + "\n" + strings.Join(m.Notify.Command, " ")
		for _, r := range hostManifestRules {
			if (r.hosts == nil || slices.Contains(r.hosts, host)) && r.stale(launch, notify, m) {
				warnings = append(warnings, fmt.Sprintf(".agents/hosts/%s.toml %s (required since %s); compare with the shipped .agents/hosts/%s.toml", host, r.finding, r.since, host))
			}
		}
	}
	return warnings
}
