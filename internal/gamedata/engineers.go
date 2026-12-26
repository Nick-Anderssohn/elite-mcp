package gamedata

import (
	"cmp"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// EngineerID is the game's id of an engineer, as the journal writes it in
// EngineerID: an unsigned 64-bit integer. It is the one representation of an
// engineer's id in the project: commander's EngineerID is this type.
type EngineerID uint64

// Engineer is what the engineers table says about one engineer.
type Engineer struct {
	// ID is the game's id, the table's key. The journal names an engineer by
	// it in every line this project reads.
	ID EngineerID
	// Name is the engineer's name, for display and for the loose lookup of a
	// typed name. Engineers are matched by ID, never by name.
	Name string
	// System, Body and Base say where the engineer's workshop is.
	System, Body, Base string
	// OnFoot is true for an engineer who works on suits and hand weapons,
	// false for one who works on ships.
	OnFoot bool
	// HowFound says how the player learns of the engineer.
	HowFound string
	// HowInvited says what earns the invitation.
	HowInvited string
	// HowUnlocked says what unlocks the engineer once invited.
	HowUnlocked string
	// HowRankRaised says what raises the player's rank with a ship engineer,
	// by kind of activity and with no amounts. It is one source's reading. It
	// is empty for an engineer on foot, of whom that source says nothing.
	HowRankRaised string
	// Unsure is empty, or why the row is in doubt. An answer that uses a row
	// in doubt repeats the reason as a warning.
	Unsure string
}

// EngineerOffer is one row of the table of who works on what: a ship
// engineer, a module group they work on, and the highest grade they offer on
// it. The game offers every blueprint of a module to the same grade at one
// engineer, so one grade stands for the pair.
type EngineerOffer struct {
	EngineerID EngineerID
	Group      ModuleGroup
	// MaxGrade is 1 to 5.
	MaxGrade int
	// Unsure is empty, or why the pair is in doubt. An answer that uses a
	// pair in doubt repeats the reason as a warning.
	Unsure string
}

// The lowest and highest grade an engineer offers.
const (
	MinOfferGrade = 1
	MaxOfferGrade = 5
)

// The engineers table. One row for each of the game's engineers, keyed by
// the id. The id, name, system, body and base come from EDDI; what raises the
// player's rank with a ship engineer is EliteDangerousCore's, in the project's
// own words; whether the engineer works on foot, the three texts on finding,
// invitation and unlocking and the reason a row is in doubt are written by
// hand. The column of the rank is empty for an engineer on foot, so a row need
// not fill it.
var engineersDef = tableDef{
	name: "engineers",
	file: "engineers.tsv",
	key:  []string{"id"},
	columns: []column{
		{"id", true},
		{"name", true},
		{"system", true},
		{"body", true},
		{"base", true},
		{"on_foot", true},
		{"how_found", true},
		{"how_invited", true},
		{"how_unlocked", true},
		{"how_rank_raised", false},
		{"unsure", false},
	},
}

// The table of who works on what. One row for each pair of a ship engineer
// and a module group, keyed by the pair. The highest grade is EDEngineer's;
// the rest is written by hand.
var engineerOffersDef = tableDef{
	name: "engineer_offers",
	file: "engineer_offers.tsv",
	key:  []string{"engineer_id", "module_group"},
	columns: []column{
		{"engineer_id", true},
		{"module_group", true},
		{"max_grade", true},
		{"unsure", false},
	},
}

// parseEngineerID reads an id as the tables write it: a whole number in
// base 10.
func parseEngineerID(s string) (EngineerID, error) {
	n, err := strconv.ParseUint(s, 10, 64)
	return EngineerID(n), err
}

// engineerIndex is the engineers table, ready for lookups.
type engineerIndex struct {
	rows []Engineer // in name order
	byID map[EngineerID]Engineer
}

// loadEngineers reads the engineers table from fsys.
func loadEngineers(fsys fs.FS) (*engineerIndex, error) {
	rows, err := readTable(fsys, engineersDef)
	if err != nil {
		return nil, err
	}
	idx := &engineerIndex{byID: map[EngineerID]Engineer{}}
	for _, r := range rows {
		id, err := parseEngineerID(r.fields["id"])
		if err != nil {
			return nil, fmt.Errorf("table engineers, line %d: id %q is not a whole number", r.line, r.fields["id"])
		}
		onFoot, err := yesNo(r, "on_foot")
		if err != nil {
			return nil, fmt.Errorf("table engineers, %w", err)
		}
		e := Engineer{
			ID:            id,
			Name:          r.fields["name"],
			System:        r.fields["system"],
			Body:          r.fields["body"],
			Base:          r.fields["base"],
			OnFoot:        onFoot,
			HowFound:      r.fields["how_found"],
			HowInvited:    r.fields["how_invited"],
			HowUnlocked:   r.fields["how_unlocked"],
			HowRankRaised: r.fields["how_rank_raised"],
			Unsure:        r.fields["unsure"],
		}
		if _, dup := idx.byID[id]; dup {
			return nil, fmt.Errorf("table engineers, line %d: id %d is given twice", r.line, id)
		}
		idx.rows = append(idx.rows, e)
		idx.byID[id] = e
	}
	slices.SortStableFunc(idx.rows, func(a, b Engineer) int { return cmp.Compare(a.Name, b.Name) })
	return idx, nil
}

// engineers is the engineers table, read at its first use.
var engineers = newLazy(func() (*engineerIndex, error) { return loadEngineers(dataFiles) })

// EngineerByID says who an engineer is, by the id the journal gives. It
// returns false for an id the table does not know. That is not an error: the
// caller keeps the engineer, by the name the journal gives, with a warning.
func EngineerByID(id EngineerID) (Engineer, bool) {
	e, ok := engineers.get().byID[id]
	return e, ok
}

// nickname finds a nickname written in quotes inside a name, with the space
// before it, as in "Tod 'The Blaster' McQuinn".
var nickname = regexp.MustCompile(`\s*['"][^'"]*['"]`)

// FindEngineer finds the engineer a typed name means, matched loosely against
// the table's names: case, spaces and punctuation are ignored. A name the
// table writes with a nickname in quotes is also found without it, so "Tod
// McQuinn" finds "Tod 'The Blaster' McQuinn". When none matches it returns
// the closest names instead.
func FindEngineer(name string) (e Engineer, ok bool, suggestions []string) {
	rows := engineers.get().rows
	e, ok, suggestions = findLoose(name, rows, func(e Engineer) string { return e.Name })
	if ok {
		return e, true, nil
	}
	var nicknamed []Engineer
	for _, r := range rows {
		if nickname.MatchString(r.Name) {
			nicknamed = append(nicknamed, r)
		}
	}
	if e, ok, _ := findLoose(name, nicknamed, func(e Engineer) string { return nickname.ReplaceAllString(e.Name, "") }); ok {
		return e, true, nil
	}
	return Engineer{}, false, suggestions
}

// AllEngineers returns every row of the engineers table, in name order. Each
// call returns a new slice.
func AllEngineers() []Engineer {
	return slices.Clone(engineers.get().rows)
}

// offerIndex is the table of who works on what, ready for lookups.
type offerIndex struct {
	byEngineer map[EngineerID][]EngineerOffer // in the order of ModuleGroups
	byGroup    map[ModuleGroup][]EngineerOffer
}

// loadEngineerOffers reads the table of who works on what from fsys. That
// every engineer it names is in the engineers table and works on ships is
// checked by TestTableIntegrity.
func loadEngineerOffers(fsys fs.FS) (*offerIndex, error) {
	rows, err := readTable(fsys, engineerOffersDef)
	if err != nil {
		return nil, err
	}
	idx := &offerIndex{byEngineer: map[EngineerID][]EngineerOffer{}, byGroup: map[ModuleGroup][]EngineerOffer{}}
	seen := map[string]bool{}
	for _, r := range rows {
		id, err := parseEngineerID(r.fields["engineer_id"])
		if err != nil {
			return nil, fmt.Errorf("table engineer_offers, line %d: engineer_id %q is not a whole number", r.line, r.fields["engineer_id"])
		}
		g := ModuleGroup(r.fields["module_group"])
		if !g.Valid() {
			return nil, fmt.Errorf("table engineer_offers, line %d: module_group %q is not a module group", r.line, g)
		}
		grade, err := strconv.Atoi(r.fields["max_grade"])
		if err != nil || grade < MinOfferGrade || grade > MaxOfferGrade {
			return nil, fmt.Errorf("table engineer_offers, line %d: max_grade %q is not a whole number from %d to %d", r.line, r.fields["max_grade"], MinOfferGrade, MaxOfferGrade)
		}
		key := engineerOffersDef.keyOf(r)
		if seen[key] {
			return nil, fmt.Errorf("table engineer_offers, line %d: the pair %s is given twice", r.line, key)
		}
		seen[key] = true
		o := EngineerOffer{EngineerID: id, Group: g, MaxGrade: grade, Unsure: r.fields["unsure"]}
		idx.byEngineer[id] = append(idx.byEngineer[id], o)
		idx.byGroup[g] = append(idx.byGroup[g], o)
	}
	groupOrder := map[ModuleGroup]int{}
	for i, g := range ModuleGroups() {
		groupOrder[g] = i
	}
	for _, offers := range idx.byEngineer {
		slices.SortFunc(offers, func(a, b EngineerOffer) int { return cmp.Compare(groupOrder[a.Group], groupOrder[b.Group]) })
	}
	for _, offers := range idx.byGroup {
		slices.SortFunc(offers, func(a, b EngineerOffer) int {
			return cmp.Or(cmp.Compare(b.MaxGrade, a.MaxGrade), cmp.Compare(a.EngineerID, b.EngineerID))
		})
	}
	return idx, nil
}

// engineerOffers is the table of who works on what, read at its first use.
var engineerOffers = newLazy(func() (*offerIndex, error) { return loadEngineerOffers(dataFiles) })

// OffersOf returns what an engineer works on: one offer for each module
// group, in the fixed order of ModuleGroups. It is empty for an on-foot
// engineer, whose offers are outside the table, and for an id the table does
// not know. Each call returns a new slice.
func OffersOf(id EngineerID) []EngineerOffer {
	return slices.Clone(engineerOffers.get().byEngineer[id])
}

// OffersFor returns who works on a module group: one offer for each engineer,
// the highest grade first, and engineers that offer the same grade by id. It
// is empty for a group nobody engineers. Each call returns a new slice.
func OffersFor(g ModuleGroup) []EngineerOffer {
	return slices.Clone(engineerOffers.get().byGroup[g])
}

// OfferKey is the key the table and the manifest give the pair of an
// engineer and a module group: the id in base 10 and the group, joined by
// keySeparator, as in "300100/frame_shift_drive". The cross-check names a
// pair by it, whether or not the table holds the pair.
func OfferKey(id EngineerID, g ModuleGroup) string {
	return strings.Join([]string{strconv.FormatUint(uint64(id), 10), string(g)}, keySeparator)
}
