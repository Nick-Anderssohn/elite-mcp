package gamedata

// removedKinds are the kinds of module the game has removed, each with the
// update that removed it, in the order the updates came. It is the one list
// of them, kept in code beside moduleGroups. The source is Frontier's update
// notes of 4.5.0.0, "Law & Disorder", which removed the Kill Warrant
// Scanner from the game.
//
// A removed kind keeps every row of the tables: its modules, who works on it
// and its blueprints. Journal lines inside the look-back still name its
// modules, and the server must go on naming them. The removal is one fact
// beside those rows, and every lookup of the tables answers for the kind as
// before; what a tool says of a removed kind is the tool's.
var removedKinds = []struct {
	group  ModuleGroup
	update string
}{
	{"kill_warrant_scanner", "4.5.0.0"},
}

// RemovedIn returns the game's update that removed the kind of module g,
// such as "4.5.0.0", and true; or "" and false for a kind the game has not
// removed, or a key that is no kind.
func RemovedIn(g ModuleGroup) (update string, ok bool) {
	for _, r := range removedKinds {
		if r.group == g {
			return r.update, true
		}
	}
	return "", false
}

// RemovedKinds returns every kind of module the game has removed, in the
// order of the updates that removed them; RemovedIn gives each one's update.
// Each call returns a new slice.
func RemovedKinds() []ModuleGroup {
	out := make([]ModuleGroup, len(removedKinds))
	for i, r := range removedKinds {
		out[i] = r.group
	}
	return out
}
