package commander

import (
	"cmp"
	"slices"
	"strings"
	"time"
)

// The player's reputation with each minor faction met, and the rules that
// keep it:
//
//   - A place line (Located, Jumped or CarrierJumped) gives a figure for each
//     faction of its system. What is held is, for each faction by its name as
//     written, the figure of the last such line applied that gave one, with
//     that line's system and time, whichever system it was: a reputation
//     belongs to the faction, not to the faction in one system.
//   - It is fed from the same Politics as the politics of the system the
//     player is in, so for a faction whose figure the last place line gives
//     the two agree.
//   - A faction listed with no figure changes nothing, and neither does a
//     line whose factions are absent or unreadable: an older figure stays
//     held, while the politics of the system show none. An entry whose name is
//     empty or only spaces is not kept, and of two entries of one name in a
//     line the later one with a figure counts.
//   - No other event changes it, a login and a death among them.
//
// A faction no line gave a figure for is not seen, which is never a
// reputation of 0.

// The bounds of the question about the reputation with factions.
const (
	// DefaultFactionReputationRows and MaxFactionReputationRows are the
	// default and the largest number of factions of one page. The list itself
	// has no bound.
	DefaultFactionReputationRows = 50
	MaxFactionReputationRows     = 50
	// MaxNamedFactions is the most faction names a query is meant to hold,
	// for the schema of the tool that asks; the question itself takes any
	// number.
	MaxNamedFactions = 25
)

// FactionReputationQuery is what the reputation with factions is asked for.
// It is never changed.
type FactionReputationQuery struct {
	// Factions keeps the factions whose name matches one of the names, by the
	// fold of foldName: case and white space only. A name that is empty or
	// only spaces is none; with no name, every faction whose figure is not 0
	// is kept.
	Factions []string
}

// FactionRecord is the last figure held for one faction.
type FactionRecord struct {
	// Faction is the faction's name as the game writes it.
	Faction string
	// Reputation is the number the game wrote.
	Reputation float64
	// System and SeenAt are the star system and the time of the line that
	// gave it.
	System string
	SeenAt time.Time
}

// FactionReputations is the current commander's reputation with the minor
// factions a query keeps. Its values are set only when Known is KnownYes,
// which is once a commander is held.
type FactionReputations struct {
	Known Known
	// Records are every faction the query keeps, by figure, highest first,
	// then by name, byte by byte.
	Records []FactionRecord
	// AtZero is, for a query with no name, how many factions have a last
	// figure of 0 and are left out of Records; 0 for a query with names, which
	// leaves none out.
	AtZero int
	// NotSeen are, for a query with names, each name, as typed with its outer
	// spaces trimmed, that matches no faction held, once each by the fold, in
	// the order typed: the reputation with it is not known, which is not a
	// reputation of 0. Nil for a query with none.
	NotSeen []string
	// CountsFrom is the time the record counts from, the start of the oldest
	// journal file applied, and CountsFromReason why, by the words of the
	// fines and bounties. CountsFrom is zero when no journal file read gave
	// its start.
	CountsFrom       time.Time
	CountsFromReason CrimeCountsFromReason
}

// heldFactions is one commander's last figure for each faction, by its name
// as written.
type heldFactions map[string]FactionRecord

// place keeps the figures of a place line.
func (h *heldFactions) place(system string, at time.Time, p Politics) {
	if p.FactionsPart != PartGiven {
		return
	}
	for _, f := range p.Factions {
		if !f.Reputation.Given || blank(f.Name) {
			continue
		}
		if *h == nil {
			*h = heldFactions{}
		}
		(*h)[f.Name] = FactionRecord{Faction: f.Name, Reputation: f.Reputation.Value, System: system, SeenAt: at}
	}
}

// FactionReputation returns the current commander's reputation with the minor
// factions a query keeps. When no commander is held, it is not found, for the
// reason the walk back ended; with one held and no place line, it is known,
// with no faction. The query is not changed.
func (s *State) FactionReputation(q FactionReputationQuery) FactionReputations {
	c := s.current
	if c == nil {
		return FactionReputations{Known: s.reason(c, false)}
	}
	out := FactionReputations{
		Known:            KnownYes,
		Records:          []FactionRecord{},
		CountsFrom:       s.oldestStart,
		CountsFromReason: CrimesCountFromOldestJournal,
	}
	if s.walkStoppedAtLookBack() {
		out.CountsFromReason = CrimesCountFromLookBackLimit
	}
	asked := map[string]bool{} // each folded name typed, and whether a faction matched it
	for _, n := range q.Factions {
		if !blank(n) {
			asked[foldName(n)] = false
		}
	}
	for _, r := range c.factions {
		if len(asked) > 0 {
			f := foldName(r.Faction)
			if _, ok := asked[f]; !ok {
				continue
			}
			asked[f] = true
		} else if r.Reputation == 0 {
			out.AtZero++
			continue
		}
		out.Records = append(out.Records, r)
	}
	slices.SortFunc(out.Records, func(a, b FactionRecord) int {
		return cmp.Or(cmp.Compare(b.Reputation, a.Reputation), cmp.Compare(a.Faction, b.Faction))
	})
	if len(asked) > 0 {
		out.NotSeen = []string{}
		for _, n := range q.Factions {
			if f := foldName(n); !blank(n) && !asked[f] {
				asked[f] = true // once, however often it was typed
				out.NotSeen = append(out.NotSeen, strings.TrimSpace(n))
			}
		}
	}
	return out
}
