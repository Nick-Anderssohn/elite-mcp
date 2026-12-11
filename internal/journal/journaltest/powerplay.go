package journaltest

import "time"

// The builders of the Powerplay lines the reader decodes: Powerplay, which the
// game writes for a commander pledged to a Power, at many logins and at other
// times, PowerplayJoin, PowerplayLeave, PowerplayDefect, PowerplayMerits and
// PowerplayRank; and of the Reputation line, which the game writes at every
// login. They follow the rules of the builders in lines.go. Every value is
// made up, and each Power is one that does not exist in the game.
//
// A number field of type any is written as given, so that a test can write 0,
// a negative number or a value of a type the game never writes; nil writes
// the made-up default. A Power field takes Empty, which writes an empty name.

// The made-up Powers the builders write.
const (
	// DefaultPower is the Power a builder writes when none is given.
	DefaultPower = "Made Up Power"
	// OtherPower is a second made-up Power, for a test of a line of another
	// Power than the one held.
	OtherPower = "Another Made Up Power"
)

// Powerplay is the line the game writes for a commander pledged to a Power,
// with the Power, the Powerplay rank, the merits and how long the commander
// has been pledged.
type Powerplay struct {
	At          time.Time
	Power       string // "" means DefaultPower; Empty writes an empty name
	Rank        any    // nil means 3
	Merits      any    // nil means 1234
	TimePledged any    // seconds; nil means 86400
	Omit        []string
}

// Line returns the line.
func (p Powerplay) Line() string {
	return build(p.At, "Powerplay", p.Omit,
		KeyValue{"Power", orText(p.Power, DefaultPower)},
		KeyValue{"Rank", orAny(p.Rank, 3)},
		KeyValue{"Merits", orAny(p.Merits, 1234)},
		KeyValue{"TimePledged", orAny(p.TimePledged, 86400)},
	)
}

// PowerplayJoin is the line the game writes when the player pledges to a
// Power.
type PowerplayJoin struct {
	At    time.Time
	Power string // "" means DefaultPower; Empty writes an empty name
	Omit  []string
}

// Line returns the line.
func (p PowerplayJoin) Line() string {
	return build(p.At, "PowerplayJoin", p.Omit, KeyValue{"Power", orText(p.Power, DefaultPower)})
}

// PowerplayLeave is the line the game writes when the player leaves their
// Power.
type PowerplayLeave struct {
	At    time.Time
	Power string // "" means DefaultPower; Empty writes an empty name
	Omit  []string
}

// Line returns the line.
func (p PowerplayLeave) Line() string {
	return build(p.At, "PowerplayLeave", p.Omit, KeyValue{"Power", orText(p.Power, DefaultPower)})
}

// PowerplayDefect is the line the game wrote when the player left one Power
// for another.
type PowerplayDefect struct {
	At        time.Time
	FromPower string // "" means DefaultPower; Empty writes an empty name
	ToPower   string // "" means OtherPower; Empty writes an empty name
	Omit      []string
}

// Line returns the line.
func (p PowerplayDefect) Line() string {
	return build(p.At, "PowerplayDefect", p.Omit,
		KeyValue{"FromPower", orText(p.FromPower, DefaultPower)},
		KeyValue{"ToPower", orText(p.ToPower, OtherPower)},
	)
}

// PowerplayMerits is the line the game writes when a pledged player earns
// merits.
type PowerplayMerits struct {
	At           time.Time
	Power        string // "" means DefaultPower; Empty writes an empty name
	MeritsGained any    // nil means 50
	TotalMerits  any    // nil means 1284
	Omit         []string
}

// Line returns the line.
func (p PowerplayMerits) Line() string {
	return build(p.At, "PowerplayMerits", p.Omit,
		KeyValue{"Power", orText(p.Power, DefaultPower)},
		KeyValue{"MeritsGained", orAny(p.MeritsGained, 50)},
		KeyValue{"TotalMerits", orAny(p.TotalMerits, 1284)},
	)
}

// PowerplayRank is the line the game writes when a pledged player's Powerplay
// rank changes, with the new rank.
type PowerplayRank struct {
	At    time.Time
	Power string // "" means DefaultPower; Empty writes an empty name
	Rank  any    // nil means 4
	Omit  []string
}

// Line returns the line.
func (p PowerplayRank) Line() string {
	return build(p.At, "PowerplayRank", p.Omit,
		KeyValue{"Power", orText(p.Power, DefaultPower)},
		KeyValue{"Rank", orAny(p.Rank, 4)},
	)
}

// Reputation is the line the game writes at every login with the player's
// reputation with each superpower, a number from -100 to 100.
type Reputation struct {
	At          time.Time
	Empire      any // nil means 12.5
	Federation  any // nil means 45.25
	Alliance    any // nil means -3.75
	Independent any // nil means 0.5
	Omit        []string
}

// Line returns the line.
func (r Reputation) Line() string {
	return build(r.At, "Reputation", r.Omit,
		KeyValue{"Empire", orAny(r.Empire, 12.5)},
		KeyValue{"Federation", orAny(r.Federation, 45.25)},
		KeyValue{"Alliance", orAny(r.Alliance, -3.75)},
		KeyValue{"Independent", orAny(r.Independent, 0.5)},
	)
}

// orAny returns v, or def when v is nil.
func orAny(v, def any) any {
	if v == nil {
		return def
	}
	return v
}
