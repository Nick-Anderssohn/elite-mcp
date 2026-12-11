package commander

import (
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The player's reputation with the four superpowers, and the rule that keeps
// it, contract 5 of the plan of cycle 28: a ReputationListed, which the game
// writes at every login, replaces what was held, whole, with its time, and no
// other line changes it. Each number gets the band gamedata.ReputationBand
// gives it. The reputation is kept by commander, as every part of the state
// is.

// Superpower is one of the four superpowers, by this project's name for it.
// The journal writes each under its own key; journal owns those keys.
type Superpower string

// The superpowers, in the order an answer shows them.
const (
	SuperpowerFederation  Superpower = "federation"
	SuperpowerEmpire      Superpower = "empire"
	SuperpowerAlliance    Superpower = "alliance"
	SuperpowerIndependent Superpower = "independent"
)

// AllSuperpowers returns the closed list of superpowers, in the order an
// answer shows them: federation, empire, alliance, independent. Each call
// returns a new slice.
func AllSuperpowers() []Superpower {
	return []Superpower{SuperpowerFederation, SuperpowerEmpire, SuperpowerAlliance, SuperpowerIndependent}
}

// heldReputation is one commander's last list of reputations.
type heldReputation struct {
	listed bool
	at     time.Time
	values map[Superpower]Opt[float64]
}

// list applies a ReputationListed: it replaces what was held, whole.
func (h *heldReputation) list(e ReputationListed) {
	*h = heldReputation{listed: true, at: e.At, values: map[Superpower]Opt[float64]{
		SuperpowerFederation:  e.Federation,
		SuperpowerEmpire:      e.Empire,
		SuperpowerAlliance:    e.Alliance,
		SuperpowerIndependent: e.Independent,
	}}
}

// SuperpowerReputation is the player's reputation with one superpower.
type SuperpowerReputation struct {
	Superpower Superpower
	// Value is the number the game wrote, from -100 to 100; not given when
	// the list left the superpower out.
	Value Opt[float64]
	// Band is the word gamedata.ReputationBand gives Value; not given when
	// Value is not, or the rule gives none.
	Band Opt[string]
}

// Reputation is the player's reputation with the superpowers: the game's last
// list. Its values are set only when Known is KnownYes, which is once a list
// has been read.
type Reputation struct {
	Known Known
	// ListedAt is the time of the game's last list.
	ListedAt time.Time
	// Superpowers holds one entry for each of AllSuperpowers, in that order.
	Superpowers []SuperpowerReputation
}

// Of returns the reputation held with the superpower p. ok is false when no
// list is held or p is not one of AllSuperpowers.
func (r Reputation) Of(p Superpower) (rep SuperpowerReputation, ok bool) {
	for _, sr := range r.Superpowers {
		if sr.Superpower == p {
			return sr, true
		}
	}
	return SuperpowerReputation{}, false
}

// Reputation returns the current commander's reputation with the
// superpowers. When no list is held for them, it is not written yet during a
// login still arriving, and otherwise not found, for the reason the walk back
// ended.
func (s *State) Reputation() Reputation {
	c := s.current
	if c == nil || !c.reputation.listed {
		return Reputation{Known: s.reason(c, false)}
	}
	h := c.reputation
	out := Reputation{Known: KnownYes, ListedAt: h.at}
	for _, p := range AllSuperpowers() {
		r := SuperpowerReputation{Superpower: p, Value: h.values[p]}
		if r.Value.Given {
			if band, ok := gamedata.ReputationBand(r.Value.Value); ok {
				r.Band = Some(band)
			}
		}
		out.Superpowers = append(out.Superpowers, r)
	}
	return out
}
