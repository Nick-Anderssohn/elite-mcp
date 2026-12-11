package gamedata

import (
	"math"
	"time"
)

// This file holds three rules about Powerplay and reputation. Each is a rule
// in code, not a table, and nothing is copied from a source.

// PowerplayCycleLength is the length of one Powerplay cycle: seven days.
//
// Source: Frontier's notes on Powerplay, read 2026-12-10: the cycle turns
// over weekly, on Thursdays, in the weekly maintenance.
const PowerplayCycleLength = 7 * 24 * time.Hour

// powerplayTurnHourUTC is the hour of the day, in UTC, at which the weekly
// maintenance starts and the Powerplay cycle turns over.
const powerplayTurnHourUTC = 7

// PowerplayCycleStart returns the start of the Powerplay cycle that t falls
// in: the latest Thursday 07:00:00 UTC at or before t, in UTC, whatever zone
// t is in. A cycle holds its start and not its end, so the very second of a
// turn-over is the start of the new cycle.
//
// Source: Frontier's notes on Powerplay, read 2026-12-10: the cycle turns
// over on Thursdays, in the weekly maintenance, which starts at 07:00 UTC.
func PowerplayCycleStart(t time.Time) time.Time {
	u := t.UTC()
	back := (int(u.Weekday()) - int(time.Thursday) + 7) % 7
	start := time.Date(u.Year(), u.Month(), u.Day()-back, powerplayTurnHourUTC, 0, 0, 0, time.UTC)
	if start.After(u) {
		start = start.AddDate(0, 0, -7)
	}
	return start
}

// maxPowerplayRank is the highest rank PowerplayRankMerits gives a value
// for. It keeps every sum far from overflowing a 64-bit integer.
const maxPowerplayRank = 1_000_000

// powerplayFirstRanks holds the total merits ranks 1 to 5 take, in order.
var powerplayFirstRanks = [...]int64{0, 2000, 5000, 9000, 15000}

// powerplayRankStep is the merits each rank above 5 takes beyond the one
// before it.
const powerplayRankStep = 8000

// PowerplayRankMerits returns the total merits a Powerplay rank takes: 0,
// 2,000, 5,000, 9,000 and 15,000 for ranks 1 to 5, and 15,000 + 8,000 x
// (rank - 5) above. ok is false for a rank below 1 and for one above
// 1,000,000, so that no sum overflows.
//
// Source: community sources that agree, read 2026-12-10. Frontier has
// published no such rule.
func PowerplayRankMerits(rank int) (merits int64, ok bool) {
	if rank < 1 || rank > maxPowerplayRank {
		return 0, false
	}
	if rank <= len(powerplayFirstRanks) {
		return powerplayFirstRanks[rank-1], true
	}
	last := powerplayFirstRanks[len(powerplayFirstRanks)-1]
	return last + powerplayRankStep*int64(rank-len(powerplayFirstRanks)), true
}

// PowerplayRankOf returns the highest rank whose merits, by
// PowerplayRankMerits, are at most merits: 1 for anything below 2,000, and
// never above 1,000,000.
func PowerplayRankOf(merits int64) int {
	last := powerplayFirstRanks[len(powerplayFirstRanks)-1]
	if merits >= last {
		steps := (merits - last) / powerplayRankStep
		if steps >= maxPowerplayRank-int64(len(powerplayFirstRanks)) {
			return maxPowerplayRank
		}
		return len(powerplayFirstRanks) + int(steps)
	}
	rank := 1
	for i, m := range powerplayFirstRanks {
		if m <= merits {
			rank = i + 1
		}
	}
	return rank
}

// The reputation bands, lowest first.
const (
	ReputationHostile    = "hostile"
	ReputationUnfriendly = "unfriendly"
	ReputationNeutral    = "neutral"
	ReputationCordial    = "cordial"
	ReputationFriendly   = "friendly"
	ReputationAllied     = "allied"
)

// reputationBand is a band with the lowest reputation it holds.
type reputationBand struct {
	name string
	from float64
}

// reputationBandRules holds the bands from the highest down, so that the
// first whose lower bound is at or below a value is the value's band.
var reputationBandRules = [...]reputationBand{
	{ReputationAllied, 90},
	{ReputationFriendly, 35},
	{ReputationCordial, 4},
	{ReputationNeutral, -35},
	{ReputationUnfriendly, -90},
	{ReputationHostile, math.Inf(-1)},
}

// ReputationBands returns the six reputation bands, lowest first.
func ReputationBands() []string {
	n := len(reputationBandRules)
	bands := make([]string, n)
	for i, b := range reputationBandRules {
		bands[n-1-i] = b.name
	}
	return bands
}

// ReputationBand returns the band of a reputation with a superpower: hostile
// below -90, unfriendly from -90, neutral from -35, cordial from 4, friendly
// from 35 and allied from 90. ok is false below -100, above 100 and for a
// value that is not a number.
//
// Source: Frontier's journal manual, which gives each threshold to two
// bands; this rule gives it to the higher one. Read 2026-12-10.
func ReputationBand(v float64) (band string, ok bool) {
	if math.IsNaN(v) || v < -100 || v > 100 {
		return "", false
	}
	for _, b := range reputationBandRules {
		if v >= b.from {
			return b.name, true
		}
	}
	return "", false
}
