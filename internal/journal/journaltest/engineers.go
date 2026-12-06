package journaltest

import "time"

// The builders of the engineer progress line, in its two forms. Each follows
// the rules of the builders in lines.go: the game's key names in the game's
// order, a zero value means the made-up default, Omit leaves keys out, and
// the Unread keys come last.
//
// An engineer is named by the game's own name and id; every stage, rank and
// percentage is made up.

// The progress lines' event name, and the keys of Every for its two forms.
const (
	EngineerProgressEvent = "EngineerProgress"
	// EveryEngineerList is the key of Every for the list the game writes at
	// every login.
	EveryEngineerList = EngineerProgressEvent + formSeparator + "list"
	// EveryEngineerUpdate is the key of Every for the line the game writes
	// for one engineer between logins.
	EveryEngineerUpdate = EngineerProgressEvent + formSeparator + "engineer"
)

// EngineerEntry is one engineer of an EngineerProgress list: the game writes
// a rank and a percentage only once the engineer is unlocked.
type EngineerEntry struct {
	Engineer   string // the engineer's name, written as given
	EngineerID uint64 // written as given
	Progress   string // the stage, written as given; "" writes none
	// Rank and RankProgress are written as given, a value of the wrong type
	// included; nil writes none.
	Rank         any
	RankProgress any
	Omit         []string
}

// object returns the entry as the game writes it.
func (e EngineerEntry) object() string {
	return object(e.Omit, engineerKeys(e.Engineer, e.EngineerID, e.Progress, e.Rank, e.RankProgress)...)
}

// engineerKeys are the keys of one engineer's progress, as an entry of a
// list or a single line writes them: the name, the id, and each of the
// stage, the percentage and the rank that is given.
func engineerKeys(name string, id uint64, progress string, rank, rankProgress any) []KeyValue {
	fields := []KeyValue{{"Engineer", name}, {"EngineerID", id}}
	if progress != "" {
		fields = append(fields, KeyValue{"Progress", progress})
	}
	if rankProgress != nil {
		fields = append(fields, KeyValue{"RankProgress", rankProgress})
	}
	if rank != nil {
		fields = append(fields, KeyValue{"Rank", rank})
	}
	return fields
}

// DefaultEngineers is the list an EngineerProgress line writes when it is
// given none: one engineer unlocked, one known and one invited.
var DefaultEngineers = []EngineerEntry{
	{Engineer: DefaultEngineer, EngineerID: DefaultEngineerID, Progress: "Unlocked", Rank: 3, RankProgress: 62},
	{Engineer: "The Dweller", EngineerID: 300180, Progress: "Known"},
	{Engineer: "Marco Qwent", EngineerID: 300200, Progress: "Invited"},
}

// EngineerProgress is the line the game writes at every login with the
// player's progress with every engineer they have dealt with.
type EngineerProgress struct {
	At        time.Time
	Engineers []EngineerEntry // nil means DefaultEngineers; empty writes an empty list
	Omit      []string
}

// Line returns the line.
func (p EngineerProgress) Line() string {
	entries := p.Engineers
	if entries == nil {
		entries = DefaultEngineers
	}
	items := make([]string, len(entries))
	for i, e := range entries {
		items[i] = e.object()
	}
	return build(p.At, EngineerProgressEvent, p.Omit, KeyValue{"Engineers", list(items)})
}

// EngineerUpdate is the EngineerProgress line the game writes for one
// engineer between logins, with what changed: the stage alone, the stage
// and the rank, or the rank alone.
type EngineerUpdate struct {
	At         time.Time
	Engineer   string // "" means DefaultEngineer
	EngineerID uint64 // 0 means DefaultEngineerID
	Progress   string // the stage, written as given; "" writes none
	// Rank and RankProgress are written as given, a value of the wrong type
	// included; nil writes none. The game has never been seen to write a
	// percentage on this line.
	Rank         any
	RankProgress any
	Omit         []string
}

// Line returns the line.
func (u EngineerUpdate) Line() string {
	return build(u.At, EngineerProgressEvent, u.Omit,
		engineerKeys(or(u.Engineer, DefaultEngineer), or(u.EngineerID, DefaultEngineerID), u.Progress, u.Rank, u.RankProgress)...)
}
