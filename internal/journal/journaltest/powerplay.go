package journaltest

import "time"

// The builders of the Powerplay lines the reader decodes: Powerplay, which the
// game writes at the login of a commander pledged to a Power and at other
// times, PowerplayJoin, PowerplayMerits and PowerplayRank. They follow the
// rules of the builders in lines.go. The reader reads the time of each and no
// other key. Every value is made up, and the Power is one that does not exist
// in the game.

// DefaultPower is the made-up Power the Powerplay builders write.
const DefaultPower = "Made Up Power"

// Powerplay is the line the game writes for a commander pledged to a Power,
// at login among other times, with the Power, the Powerplay rank, the merits
// and how long the commander has been pledged.
type Powerplay struct {
	At   time.Time
	Omit []string
}

// Line returns the line.
func (p Powerplay) Line() string {
	return build(p.At, "Powerplay", p.Omit,
		KeyValue{"Power", DefaultPower},
		KeyValue{"Rank", 3},
		KeyValue{"Merits", 1234},
		KeyValue{"TimePledged", 86400},
	)
}

// PowerplayJoin is the line the game writes when the player pledges to a
// Power.
type PowerplayJoin struct {
	At   time.Time
	Omit []string
}

// Line returns the line.
func (p PowerplayJoin) Line() string {
	return build(p.At, "PowerplayJoin", p.Omit, KeyValue{"Power", DefaultPower})
}

// PowerplayMerits is the line the game writes when a pledged player earns
// merits.
type PowerplayMerits struct {
	At   time.Time
	Omit []string
}

// Line returns the line.
func (p PowerplayMerits) Line() string {
	return build(p.At, "PowerplayMerits", p.Omit,
		KeyValue{"Power", DefaultPower},
		KeyValue{"MeritsGained", 50},
		KeyValue{"TotalMerits", 1284},
	)
}

// PowerplayRank is the line the game writes when a pledged player's Powerplay
// rank changes, with the new rank.
type PowerplayRank struct {
	At   time.Time
	Omit []string
}

// Line returns the line.
func (p PowerplayRank) Line() string {
	return build(p.At, "PowerplayRank", p.Omit,
		KeyValue{"Power", DefaultPower},
		KeyValue{"Rank", 4},
	)
}
