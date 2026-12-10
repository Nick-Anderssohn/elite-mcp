package gamedata

import (
	"slices"
	"testing"
)

// TestRemovedKinds checks the list of the kinds of module the game has
// removed: the Kill Warrant Scanner, removed in 4.5.0.0, and no other kind;
// that every entry is a kind; and that the tables still hold the removed
// kind's rows and every lookup still answers for it.
func TestRemovedKinds(t *testing.T) {
	const kws ModuleGroup = "kill_warrant_scanner"

	t.Run("kill_warrant_scanner", func(t *testing.T) {
		update, ok := RemovedIn(kws)
		if !ok || update != "4.5.0.0" {
			t.Errorf("RemovedIn(%q) = %q, %v; want 4.5.0.0, true", kws, update, ok)
		}
		if got := RemovedKinds(); !slices.Equal(got, []ModuleGroup{kws}) {
			t.Errorf("RemovedKinds() = %v, want the Kill Warrant Scanner alone", got)
		}
	})

	t.Run("a_kind_not_removed", func(t *testing.T) {
		for _, g := range ModuleGroups() {
			if g == kws {
				continue
			}
			if update, ok := RemovedIn(g); ok || update != "" {
				t.Errorf("RemovedIn(%q) = %q, %v; want no removal", g, update, ok)
			}
		}
		for _, g := range []ModuleGroup{"", "no_such_kind", "Kill Warrant Scanner"} {
			if update, ok := RemovedIn(g); ok || update != "" {
				t.Errorf("RemovedIn(%q) = %q, %v; a key that is no kind is not removed", g, update, ok)
			}
		}
	})

	t.Run("every_removed_kind_is_a_kind", func(t *testing.T) {
		seen := map[ModuleGroup]bool{}
		for _, r := range removedKinds {
			if !r.group.Valid() {
				t.Errorf("%q is removed but is no kind of moduleGroups", r.group)
			}
			if r.update == "" {
				t.Errorf("%q is removed by no update", r.group)
			}
			if seen[r.group] {
				t.Errorf("%q is listed twice", r.group)
			}
			seen[r.group] = true
		}
	})

	t.Run("tables_keep_their_rows", func(t *testing.T) {
		m, ok := ModuleByCode("Hpt_CrimeScanner_Size0_Class1")
		if !ok || m.Group != kws || m.Name != "Kill Warrant Scanner" {
			t.Errorf("ModuleByCode = %+v, %v; want the Kill Warrant Scanner", m, ok)
		}
		if name, ok, _ := FindModule("kill warrant scanner"); !ok || name != "Kill Warrant Scanner" {
			t.Errorf("FindModule = %q, %v; want the Kill Warrant Scanner", name, ok)
		}
		if g, ok := ModuleGroupNamed("Kill Warrant Scanner"); !ok || g != kws {
			t.Errorf("ModuleGroupNamed = %q, %v; want the kind", g, ok)
		}
		if g, ok, _ := FindModuleGroup("kill warrant scanners"); !ok || g != kws {
			t.Errorf("FindModuleGroup = %q, %v; want the kind", g, ok)
		}
		if groups, _ := FindModuleGroups("kill warrant scanner"); !slices.Equal(groups, []ModuleGroup{kws}) {
			t.Errorf("FindModuleGroups = %v, want the kind alone", groups)
		}
		// Five engineers work on it and it takes six blueprints, in the
		// tables this cycle keeps as they are.
		offers := OffersFor(kws)
		if len(offers) < 5 {
			t.Errorf("OffersFor gives %d engineers, want the table's five rows kept", len(offers))
		}
		for _, o := range offers {
			if !slices.ContainsFunc(OffersOf(o.EngineerID), func(p EngineerOffer) bool { return p.Group == kws }) {
				t.Errorf("OffersOf(%d) lacks the Kill Warrant Scanner, which OffersFor gives", o.EngineerID)
			}
		}
		blueprints := BlueprintsFor(kws)
		if len(blueprints) < 6 {
			t.Errorf("BlueprintsFor gives %d blueprints, want the table's six rows kept", len(blueprints))
		}
		for _, b := range blueprints {
			if found, ok, _ := FindBlueprint(kws, b.Name); !ok || found.Key != b.Key {
				t.Errorf("FindBlueprint(%q) = %q, %v; want the row", b.Name, found.Key, ok)
			}
			if found, ok := BlueprintByJournal(0, b.Key); !ok || found.Key != b.Key {
				t.Errorf("BlueprintByJournal(%q) = %q, %v; want the row", b.Key, found.Key, ok)
			}
		}
	})
}
