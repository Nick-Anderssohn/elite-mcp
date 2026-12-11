package commander

import (
	"cmp"
	"slices"
	"time"
)

// The politics of the system the player is in, and the rules that keep them.
// Each rule is one of the plan of cycle 28, contract 4:
//
//   - The politics are what the last Located, Jumped or CarrierJumped applied
//     for the commander gave, whole: each such line replaces them, and no
//     other line changes them. So they are of the system the place names, as
//     of that line's time, which is not the place's SeenAt.
//   - The factions are ordered by influence, highest first, then as the line
//     lists them; a faction whose influence the line does not give comes
//     after those whose influence it gives. Every other list keeps the
//     line's order. A faction controls the system when its name is the
//     controlling faction's, compared as written.
//   - The view adds what the pledge says: the Power the commander is pledged
//     to, whether it controls the system and whether it is one of the line's
//     Powers. The two answers are given only when the commander is pledged
//     to a known Power and the line gave the Powerplay part. Powers are
//     compared as written.
//
// The politics are kept by commander, as every part of the state is.

// heldPolitics is the politics of the last place line applied for a
// commander.
type heldPolitics struct {
	held     bool
	system   string
	at       time.Time
	politics Politics
}

// place keeps the politics of a place line, whole.
func (h *heldPolitics) place(system string, at time.Time, p Politics) {
	*h = heldPolitics{held: true, system: system, at: at, politics: p}
}

// SystemFaction is one faction of the system, as the place line gave it,
// with whether it controls the system.
type SystemFaction struct {
	Faction
	// ControlsSystem is true when the faction's name is the controlling
	// faction's, compared as written.
	ControlsSystem bool
}

// SystemPolitics is the politics of the system the player is in, as the game
// wrote them in its last line that placed the player there. Its values are
// set only when Known is KnownYes, which is once a place line is held.
type SystemPolitics struct {
	Known Known
	// System is the system the line names, and At the time of the line.
	System string
	At     time.Time

	// The texts of the system, each given only when the line gave it.
	Allegiance         Opt[string]
	Government         Opt[string]
	Security           Opt[string]
	ControllingFaction Opt[string]

	// PowerplayPart says whether the line gave the Powerplay part;
	// Powerplay holds it only when it did.
	PowerplayPart Part
	Powerplay     SystemPowerplay
	// FactionsPart says whether the line gave the factions; Factions holds
	// them, by influence, only when it did.
	FactionsPart Part
	Factions     []SystemFaction
	// ConflictsPart says whether the line gave the conflicts; Conflicts holds
	// them, in the line's order, only when it did.
	ConflictsPart Part
	Conflicts     []Conflict

	// Pledged says whether the commander is pledged to a Power, and
	// PledgedPower is that Power, given only when a line gave it: pledged
	// with no PledgedPower means the pledged Power is not known.
	Pledged      bool
	PledgedPower Opt[string]
	// ControlledByPledgedPower says whether the controlling Power is the
	// pledged Power: false in a system no Power controls. PledgedPowerPresent
	// says whether the pledged Power is one of the line's Powers. Both are
	// given only when the commander is pledged to a known Power and the
	// Powerplay part is given.
	ControlledByPledgedPower Opt[bool]
	PledgedPowerPresent      Opt[bool]
}

// Politics returns the politics of the system the current commander is in,
// with what their pledge adds: the pledge held, read as it is, since whether
// a commander is pledged and to which Power depends on no clock. When no
// place line is held, they are not known, for the reason the place is not.
func (s *State) Politics() SystemPolitics {
	c := s.current
	if c == nil || !c.politics.held {
		return SystemPolitics{Known: s.reason(c, false)}
	}
	h := c.politics
	p := h.politics
	out := SystemPolitics{
		Known:              KnownYes,
		System:             h.system,
		At:                 h.at,
		Allegiance:         p.Allegiance,
		Government:         p.Government,
		Security:           p.Security,
		ControllingFaction: p.ControllingFaction,
		PowerplayPart:      p.PowerplayPart,
		FactionsPart:       p.FactionsPart,
		ConflictsPart:      p.ConflictsPart,
	}
	if p.PowerplayPart == PartGiven {
		out.Powerplay = copyPowerplay(p.Powerplay)
	}
	if p.FactionsPart == PartGiven {
		out.Factions = factionsOf(p.Factions, p.ControllingFaction)
	}
	if p.ConflictsPart == PartGiven {
		out.Conflicts = slices.Clone(p.Conflicts)
	}
	pledge := c.pledge
	out.Pledged = pledge.said && pledge.pledged
	if !out.Pledged {
		return out
	}
	out.PledgedPower = pledge.power
	if pledge.power.Given && p.PowerplayPart == PartGiven {
		power := pledge.power.Value
		control := out.Powerplay.ControllingPower
		out.ControlledByPledgedPower = Some(control.Given && control.Value == power)
		out.PledgedPowerPresent = Some(slices.Contains(out.Powerplay.Powers, power))
	}
	return out
}

// copyPowerplay returns the Powerplay part with its lists copied, so that the
// view shares nothing with the state.
func copyPowerplay(p SystemPowerplay) SystemPowerplay {
	p.Powers = slices.Clone(p.Powers)
	p.ConflictProgress = slices.Clone(p.ConflictProgress)
	return p
}

// factionsOf returns the factions as a view shows them: copied, by influence,
// highest first, then in the line's order, each with whether it controls the
// system.
func factionsOf(fs []Faction, controlling Opt[string]) []SystemFaction {
	out := make([]SystemFaction, 0, len(fs))
	for _, f := range fs {
		f.ActiveStates = slices.Clone(f.ActiveStates)
		f.PendingStates = slices.Clone(f.PendingStates)
		f.RecoveringStates = slices.Clone(f.RecoveringStates)
		out = append(out, SystemFaction{Faction: f, ControlsSystem: controlling.Given && f.Name == controlling.Value})
	}
	slices.SortStableFunc(out, func(a, b SystemFaction) int {
		ai, bi := a.Influence, b.Influence
		switch {
		case ai.Given && bi.Given:
			return cmp.Compare(bi.Value, ai.Value)
		case ai.Given:
			return -1
		case bi.Given:
			return 1
		}
		return 0
	})
	return out
}
