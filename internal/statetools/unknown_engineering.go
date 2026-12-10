package statetools

import (
	"fmt"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// This file words, in one place, a kind of module whose engineering no
// source read settles. gamedata owns the fact, EngineeringNotKnown;
// engineers and the plan entries of engineering_plan and material_trade
// share the words. Such a kind is neither a removed kind nor an unknown one:
// a word finds it as it finds any kind, and no text says the game removed
// it, that no engineer works on it or that it cannot be engineered, since
// the server does not know. ship_loadout, stored_modules and material_trade
// without a plan show a module of such a kind by its name, as any other.

// unknownEngineeringSentence is the one sentence about a kind of module
// whose engineering is not known: the server's tables hold no engineer and
// no blueprint for it, the game added it in the update gamedata gives, and
// the server does not know whether it can be engineered.
func unknownEngineeringSentence(g gamedata.ModuleGroup, update string) string {
	return fmt.Sprintf("The server's tables hold no engineer and no blueprint for the %s, which the game added in its update %s, "+
		"and the server does not know whether it can be engineered.", moduleGroupName(g), update)
}

// kindsOfUnknownEngineeringSentence is the one sentence a description gives
// of the kinds of module whose engineering is not known, naming every kind
// gamedata lists with the update that added it, so that it stays true when
// the list changes. refused says what the tool does with such a kind, such
// as "offers refuses them".
func kindsOfUnknownEngineeringSentence(refused string) string {
	return "The server's tables hold no engineer and no blueprint for some kinds of module the game has added, " +
		"and it does not know whether they can be engineered, so " + refused + ": " + kindsOfUnknownEngineeringListed() + ". "
}

// kindsOfUnknownEngineeringListed names every kind of module whose
// engineering is not known, as gamedata lists them, those of one update
// together and each update once: "the Scanner Scrambler and the Manifest
// Scan Neutraliser, added in the game's update 4.5.0.0".
func kindsOfUnknownEngineeringListed() string {
	var (
		updates []string
		kinds   = map[string][]string{}
	)
	for _, g := range gamedata.KindsOfUnknownEngineering() {
		update, _ := gamedata.EngineeringNotKnown(g)
		if _, seen := kinds[update]; !seen {
			updates = append(updates, update)
		}
		kinds[update] = append(kinds[update], "the "+moduleGroupName(g))
	}
	parts := make([]string, len(updates))
	for i, u := range updates {
		parts[i] = fmt.Sprintf("%s, added in the game's update %s", andList(kinds[u]), u)
	}
	return strings.Join(parts, "; ")
}

// andList joins names as a sentence lists them: "a", "a and b", "a, b and c".
func andList(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// unknownEngineeringError is a plan entry whose kind of module has
// engineering that is not known, named by module_kind or found by
// fitted_module. Update is the one gamedata gives.
type unknownEngineeringError struct {
	Group  gamedata.ModuleGroup
	Update string
}

func (e *unknownEngineeringError) Error() string {
	return fmt.Sprintf("the engineering of the %s, added in %s, is not known", e.Group, e.Update)
}

// unknownEngineeringOf is an *unknownEngineeringError for a kind whose
// engineering is not known, and nil for any other.
func unknownEngineeringOf(g gamedata.ModuleGroup) error {
	if update, ok := gamedata.EngineeringNotKnown(g); ok {
		return &unknownEngineeringError{Group: g, Update: update}
	}
	return nil
}
