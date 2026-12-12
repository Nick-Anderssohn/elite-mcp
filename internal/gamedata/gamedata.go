// Package gamedata holds the game facts the journal does not state outright,
// and owns the normal form of a game symbol.
//
// Its rules: the normal form of a symbol; which vessel codes of a login name
// something other than the player's ship; how a module code gives its class,
// rating, mount and size; what kind of slot a slot name is; a material's
// cap from its grade; and the order of game versions, with the version the
// server was last checked against.
//
// Its lists in code, beside the module groups: the kinds of module the game
// has removed, and the kinds whose engineering no source read settles, each
// with its update. Beside the synthesis table: the kinds of synthesis that
// another source lists and the table lacks, with the date of its list.
//
// Its tables: module names with their groups, stock power plant capacities,
// star classes, materials with their category, grade and trader group, the
// engineers and who works on what, the engineering blueprints with their
// recipes by grade, the experimental effects with theirs, the names of the
// pilot ranks, the codes of the commodities of the Powerplay category, and
// the synthesis recipes by kind and grade.
// Each table is a
// file under data/, embedded in the binary
// and read once at its first use, with an entry in data/manifest.json that
// says where its values came from. table.go describes the pattern; a new
// table follows it: a data file, a tableDef added to tableDefs, a manifest
// entry, and a subtest of TestTableIntegrity.
//
// It imports match, to look a typed name up loosely, and nothing else of the
// project: no file access but its own embedded files, and no MCP.
package gamedata

import (
	"slices"
	"strings"
)

// Normalize returns a game symbol in its normal form: lower case, with a
// leading "$" and a trailing "_name;" or ";" removed.
//
// The journal writes one symbol in several forms: "$int_powerplant_size2_class1_name;"
// in one line, "Int_PowerPlant_Size2_Class1" in another. Their normal forms
// are equal. A normal form is its own normal form: the wrapper is removed
// until none is left, so Normalize(Normalize(s)) is Normalize(s) for every s.
//
// gamedata owns this form: commander applies it when it stores a symbol, and
// no other package lower-cases or strips a symbol itself.
func Normalize(symbol string) string {
	s := strings.ToLower(symbol)
	for {
		before := s
		s = strings.TrimPrefix(s, "$")
		if t, ok := strings.CutSuffix(s, "_name;"); ok {
			s = t
		} else {
			s = strings.TrimSuffix(s, ";")
		}
		if s == before {
			return s
		}
	}
}

// VesselKind is what a login's vessel code names: the player's ship, or a
// vessel that is not a ship of theirs.
type VesselKind int

// The kinds of vessel a login can be in. The zero value is VesselShip.
const (
	// VesselShip is one of the player's own ships.
	VesselShip VesselKind = iota
	// VesselSuit is a suit: the player logged in on foot.
	VesselSuit
	// VesselSRV is a surface vehicle.
	VesselSRV
	// VesselTaxi is a taxi or a shuttle the player rides in.
	VesselTaxi
	// VesselFighter is a ship-launched fighter.
	VesselFighter
)

// String returns the kind's name, for logs and test failures.
func (k VesselKind) String() string {
	switch k {
	case VesselShip:
		return "ship"
	case VesselSuit:
		return "suit"
	case VesselSRV:
		return "SRV"
	case VesselTaxi:
		return "taxi"
	case VesselFighter:
		return "fighter"
	}
	return "unknown vessel kind"
}

// srvCodes are the vessel codes of the surface vehicles, in normal form.
var srvCodes = []string{"testbuggy", "combat_multicrew_srv_01"}

// VesselKindOf says what kind of vessel a login's vessel code names.
//
// The rule, on the normal form of the code: a suit when it contains "suit"
// (flightsuit, tacticalsuit_class1); an SRV for testbuggy and
// combat_multicrew_srv_01; a taxi when it ends in "_taxi"; a fighter when it
// contains "_fighter"; otherwise a ship. It is a rule, not a table, so a
// ship the game adds later is a ship without a change here.
func VesselKindOf(code string) VesselKind {
	c := Normalize(code)
	switch {
	case strings.Contains(c, "suit"):
		return VesselSuit
	case slices.Contains(srvCodes, c):
		return VesselSRV
	case strings.HasSuffix(c, "_taxi"):
		return VesselTaxi
	case strings.Contains(c, "_fighter"):
		return VesselFighter
	}
	return VesselShip
}
