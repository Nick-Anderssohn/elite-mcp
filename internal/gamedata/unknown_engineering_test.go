package gamedata

import (
	"slices"
	"testing"
)

// TestKindsOfUnknownEngineering checks the list of the kinds of module
// whose engineering no source read settles: the four kinds of update
// 4.5.0.0, in the order of moduleGroups, and no other kind; that each has a
// row in the module table, none in the table of who works on what, no
// blueprint and no experimental effect, and is not a removed kind; and that
// no update either list names is above CheckedGameVersion.
func TestKindsOfUnknownEngineering(t *testing.T) {
	four := []ModuleGroup{
		"emissions_sink_stabiliser",
		"fsd_destabiliser_mine_launcher",
		"scanner_scrambler",
		"manifest_scan_neutraliser",
	}

	t.Run("the_four_kinds", func(t *testing.T) {
		if got := KindsOfUnknownEngineering(); !slices.Equal(got, four) {
			t.Errorf("KindsOfUnknownEngineering() = %v, want %v", got, four)
		}
		for _, g := range four {
			if update, ok := EngineeringNotKnown(g); !ok || update != "4.5.0.0" {
				t.Errorf("EngineeringNotKnown(%q) = %q, %v; want 4.5.0.0, true", g, update, ok)
			}
		}
		var inGroupOrder []ModuleGroup
		for _, g := range ModuleGroups() {
			if slices.Contains(four, g) {
				inGroupOrder = append(inGroupOrder, g)
			}
		}
		if !slices.Equal(inGroupOrder, four) {
			t.Errorf("the kinds are listed as %v, not in the order of moduleGroups, %v", four, inGroupOrder)
		}
		got := KindsOfUnknownEngineering()
		got[0] = "frame_shift_drive"
		if KindsOfUnknownEngineering()[0] != four[0] {
			t.Error("KindsOfUnknownEngineering returned a slice its caller can change")
		}
	})

	t.Run("a_kind_with_engineers", func(t *testing.T) {
		for _, g := range ModuleGroups() {
			if slices.Contains(four, g) {
				continue
			}
			if update, ok := EngineeringNotKnown(g); ok || update != "" {
				t.Errorf("EngineeringNotKnown(%q) = %q, %v; want the engineering known", g, update, ok)
			}
		}
		for _, g := range []ModuleGroup{"frame_shift_drive", "mine_launcher", "manifest_scanner", "kill_warrant_scanner"} {
			if len(OffersFor(g)) == 0 {
				t.Errorf("OffersFor(%q) gives no engineer; the case is meant for a kind with engineers", g)
			}
			if _, ok := EngineeringNotKnown(g); ok {
				t.Errorf("EngineeringNotKnown(%q) is true for a kind engineers work on", g)
			}
		}
		for _, g := range []ModuleGroup{"", "no_such_kind", "Scanner Scrambler", "scanner scrambler"} {
			if update, ok := EngineeringNotKnown(g); ok || update != "" {
				t.Errorf("EngineeringNotKnown(%q) = %q, %v; a key that is no kind is not on the list", g, update, ok)
			}
		}
	})

	t.Run("rows", func(t *testing.T) {
		seen := map[ModuleGroup]bool{}
		for _, k := range unknownEngineeringKinds {
			g := k.group
			if !g.Valid() {
				t.Errorf("%q is on the list but is no kind of moduleGroups", g)
			}
			if seen[g] {
				t.Errorf("%q is listed twice", g)
			}
			seen[g] = true
			if !slices.ContainsFunc(modules.get().rows, func(r moduleRow) bool { return r.group == g }) {
				t.Errorf("%q has no row in the module table", g)
			}
			if offers := OffersFor(g); len(offers) != 0 {
				t.Errorf("OffersFor(%q) gives %d engineers; a kind whose engineers are known leaves the list", g, len(offers))
			}
			if blueprints := BlueprintsFor(g); len(blueprints) != 0 {
				t.Errorf("BlueprintsFor(%q) gives %d blueprints; a kind whose blueprints are known leaves the list", g, len(blueprints))
			}
			if effects := EffectsFor(g); len(effects) != 0 {
				t.Errorf("EffectsFor(%q) gives %d experimental effects; a kind whose engineering is known leaves the list", g, len(effects))
			}
		}
	})

	t.Run("not_removed", func(t *testing.T) {
		for _, g := range KindsOfUnknownEngineering() {
			if update, ok := RemovedIn(g); ok {
				t.Errorf("%q is of unknown engineering and removed in %q; a kind is one or the other", g, update)
			}
		}
		for _, g := range RemovedKinds() {
			if _, ok := EngineeringNotKnown(g); ok {
				t.Errorf("the removed kind %q is on the list of unknown engineering", g)
			}
		}
	})

	t.Run("updates_are_checked", func(t *testing.T) {
		var updates []string
		for _, k := range unknownEngineeringKinds {
			updates = append(updates, k.update)
		}
		for _, r := range removedKinds {
			updates = append(updates, r.update)
		}
		for _, u := range updates {
			if !VersionAtLeast(u, u) {
				t.Errorf("update %q is not a version", u)
			}
			if !VersionAtLeast(CheckedGameVersion, u) {
				t.Errorf("update %q is above CheckedGameVersion %q: the server is named as checked against an update it lists a change of", u, CheckedGameVersion)
			}
		}
	})
}
