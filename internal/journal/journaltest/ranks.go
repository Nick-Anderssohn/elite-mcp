package journaltest

import "time"

// The builders of the rank lines: Rank and Progress, which the game writes at
// every login with a value for every ladder, and Promotion. They follow the
// rules of the builders in lines.go. Every rank and percentage is made up.

// Ladders is one value for each ladder of the pilot ranks, by the key the
// journal writes it under. A rank line writes them in the game's order:
// Combat, Trade, Explore, Soldier, Exobiologist, Empire, Federation, CQC. The
// zero value writes 0 for each.
type Ladders struct {
	Combat, Trade, Explore, Soldier, Exobiologist, Empire, Federation, CQC int
}

// keys returns the ladders' keys and values, in the game's order.
func (l Ladders) keys() []KeyValue {
	return []KeyValue{
		{"Combat", l.Combat}, {"Trade", l.Trade}, {"Explore", l.Explore}, {"Soldier", l.Soldier},
		{"Exobiologist", l.Exobiologist}, {"Empire", l.Empire}, {"Federation", l.Federation}, {"CQC", l.CQC},
	}
}

// Rank is the line the game writes at every login with the player's rank on
// every ladder.
type Rank struct {
	At    time.Time
	Ranks Ladders
	Omit  []string
}

// Line returns the line.
func (r Rank) Line() string { return build(r.At, "Rank", r.Omit, r.Ranks.keys()...) }

// Progress is the line the game writes at every login, just after Rank, with
// how far the player is toward the next rank of every ladder, in percent.
type Progress struct {
	At      time.Time
	Percent Ladders
	Omit    []string
}

// Line returns the line.
func (p Progress) Line() string { return build(p.At, "Progress", p.Omit, p.Percent.keys()...) }

// Promotion is the line the game writes when the player rises to a new rank,
// with the new rank of the one ladder it names.
type Promotion struct {
	At     time.Time
	Ladder string // the ladder's key, such as Trade; "" means Combat
	Rank   int    // 0 means 1
	Omit   []string
}

// Line returns the line.
func (p Promotion) Line() string {
	return build(p.At, "Promotion", p.Omit, KeyValue{or(p.Ladder, "Combat"), or(p.Rank, 1)})
}
