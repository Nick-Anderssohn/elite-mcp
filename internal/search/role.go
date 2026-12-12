package search

import "slices"

// RoleFor returns s's role for a pilot pledged to power, a Power in the
// source's spelling, or "" when it has none. It is the one place the rule is
// written: verification, the mark Service gives a row and the requests a
// source builds (see SearchedControllingPowers, SearchedPowers and
// SearchedPowerStates) all follow it.
//
//   - A system in the unoccupied state is controlled by no Power. It is
//     acquisition when its list of Powers, as the source returned it, holds
//     power, and has no role otherwise. Spansh has been seen to name a
//     controlling Power on such a row; the state decides.
//   - Any other system is reinforcement when power controls it, and
//     undermining when another Power controls it.
//   - A system no Power controls and that is not unoccupied has no role.
//
// Powers are compared exactly, as the source spells them. An empty power
// gives no role.
func (s SystemInfo) RoleFor(power string) PledgeRole {
	switch {
	case power == "":
		return ""
	case s.PowerState == PowerStateUnoccupied:
		if slices.Contains(s.Powers, power) {
			return RoleAcquisition
		}
		return ""
	case s.ControllingPower == power:
		return RoleReinforcement
	case s.ControllingPower != "":
		return RoleUndermining
	}
	return ""
}

// powerStates returns the Powerplay states a system of role r is in, by the
// rule RoleFor holds: the unoccupied state for acquisition, and every other
// state for reinforcement and undermining, in the order of AllPowerStates.
// It returns nil for no role.
func (r PledgeRole) powerStates() []PowerState {
	switch r {
	case RoleAcquisition:
		return []PowerState{PowerStateUnoccupied}
	case RoleReinforcement, RoleUndermining:
		return slices.DeleteFunc(AllPowerStates(), func(s PowerState) bool { return s == PowerStateUnoccupied })
	}
	return nil
}

// SearchedPowerStates returns the Powerplay states a system the search is
// for may be in: PowerStates when the query gives any, and otherwise those
// of its role, by RoleFor. A source writes its Powerplay state filter from
// it. RolePowerStates says which of the two it is.
func (q SystemQuery) SearchedPowerStates() []PowerState {
	if len(q.PowerStates) > 0 {
		return slices.Clone(q.PowerStates)
	}
	return q.PledgeRole.powerStates()
}

// RolePowerStates reports whether SearchedPowerStates are those of the
// query's role, rather than states the caller named: a source that cannot
// ask for one of them then names the role, not the state, as the value the
// caller gave.
func (q SystemQuery) RolePowerStates() bool {
	return len(q.PowerStates) == 0 && q.PledgeRole != ""
}

// SearchedPowers returns the Powers a system's list must hold one of for
// the search: the role's Power for acquisition, and Powers otherwise. A
// source writes its filter on a system's list of Powers from it.
func (q SystemQuery) SearchedPowers() []string {
	if q.PledgeRole == RoleAcquisition {
		return []string{q.RolePower}
	}
	return slices.Clone(q.Powers)
}

// SearchedControllingPowers returns the Powers a system the search is for
// may be controlled by, given powers, the source's whole list of controlling
// Powers: the role's Power for reinforcement; every Power of powers but the
// role's, in its order, for undermining, since a source has no "not"; none
// for acquisition, which asks for systems no Power controls; and
// ControllingPowers with no role. For undermining it is empty when powers
// holds no other Power, and the search can then match no system. A source
// writes its controlling Power filter from it.
func (q SystemQuery) SearchedControllingPowers(powers []string) []string {
	switch q.PledgeRole {
	case RoleReinforcement:
		return []string{q.RolePower}
	case RoleUndermining:
		var others []string
		for _, p := range powers {
			if p != q.RolePower && !slices.Contains(others, p) {
				others = append(others, p)
			}
		}
		return others
	case RoleAcquisition:
		return nil
	}
	return slices.Clone(q.ControllingPowers)
}
