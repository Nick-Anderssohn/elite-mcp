package gamedata

// unknownEngineeringKinds are the kinds of module whose engineering no
// source read settles, each with the game's update that added it, in the
// order of moduleGroups. It is the one list of them, kept in code beside
// moduleGroups and removedKinds. The four kinds of update 4.5.0.0, "Law &
// Disorder", are on it: EDDI's develop branch gives their modules, and no
// source read says whether an engineer works on them or which blueprints
// they take.
//
// A kind on it has rows in the module table, so its modules are named as
// any other's, and none in the table of who works on what or in the
// blueprints table; it is not a removed kind. That the server does not know
// its engineering is not that it cannot be engineered: what a tool says of
// such a kind is the tool's. A kind leaves the list when a source settles
// its engineering and the tables gain its rows.
var unknownEngineeringKinds = []struct {
	group  ModuleGroup
	update string
}{
	{"emissions_sink_stabiliser", "4.5.0.0"},
	{"fsd_destabiliser_mine_launcher", "4.5.0.0"},
	{"scanner_scrambler", "4.5.0.0"},
	{"manifest_scan_neutraliser", "4.5.0.0"},
}

// EngineeringNotKnown returns the game's update that added the kind of
// module g, such as "4.5.0.0", and true, when no source read settles
// whether and how g can be engineered; or "" and false for a kind whose
// engineering the tables hold, or a key that is no kind.
func EngineeringNotKnown(g ModuleGroup) (update string, ok bool) {
	for _, k := range unknownEngineeringKinds {
		if k.group == g {
			return k.update, true
		}
	}
	return "", false
}

// KindsOfUnknownEngineering returns every kind of module whose engineering
// no source read settles, in the order of moduleGroups;
// EngineeringNotKnown gives each one's update. Each call returns a new
// slice.
func KindsOfUnknownEngineering() []ModuleGroup {
	out := make([]ModuleGroup, len(unknownEngineeringKinds))
	for i, k := range unknownEngineeringKinds {
		out[i] = k.group
	}
	return out
}
