package statetools

import (
	"fmt"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// This file words, in one place, a kind of module the game has removed.
// gamedata owns the fact, RemovedIn; engineers and the plan entries of
// engineering_plan and material_trade share the words. ship_loadout,
// stored_modules and material_trade without a plan say nothing of a removed
// kind: they show what the journal recorded.

// removedKindSentence is the one sentence about a kind of module the game has
// removed: its English name and the update that removed it.
func removedKindSentence(g gamedata.ModuleGroup, update string) string {
	return fmt.Sprintf("The game removed the %s in its update %s.", moduleGroupName(g), update)
}

// removedKindsListed names every kind of module the game has removed, each
// with its update, as gamedata lists them, so that a description that names
// them stays true when the list grows: "the Kill Warrant Scanner, removed in
// the game's update 4.5.0.0".
func removedKindsListed() string {
	var parts []string
	for _, g := range gamedata.RemovedKinds() {
		update, _ := gamedata.RemovedIn(g)
		parts = append(parts, fmt.Sprintf("the %s, removed in the game's update %s", moduleGroupName(g), update))
	}
	return strings.Join(parts, "; ")
}

// removedKindError is a plan entry whose kind of module the game has
// removed, named by module_kind or found by fitted_module. Update is the one
// gamedata gives.
type removedKindError struct {
	Group  gamedata.ModuleGroup
	Update string
}

func (e *removedKindError) Error() string {
	return fmt.Sprintf("the %s was removed from the game in %s", e.Group, e.Update)
}

// removedKindOf is a *removedKindError for a kind the game has removed, and
// nil for any other.
func removedKindOf(g gamedata.ModuleGroup) error {
	if update, ok := gamedata.RemovedIn(g); ok {
		return &removedKindError{Group: g, Update: update}
	}
	return nil
}
