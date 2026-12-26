package journal

import (
	"encoding/json"
	"maps"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The Statistics line, which the game writes at each login: an object for
// each section of its lifetime statistics of the player, holding numbers. An
// update of the game can add a section or a figure, so the decoder names
// none: it keeps every one the line holds, under the game's own name, and
// counts what it cannot pass on as the number the game wrote. No value that
// is left out is opened or kept.

// decodeStatistics decodes a Statistics line into a StatisticsListed. It
// requires the line's time alone.
func decodeStatistics(line []byte) ([]commander.Event, bool) {
	// Read as a map, by the exact name of each key: a section may have any.
	var keys map[string]json.RawMessage
	if json.Unmarshal(line, &keys) != nil {
		return nil, false
	}
	at := loosely[time.Time](keys["timestamp"])
	if !at.Given {
		return nil, false
	}
	delete(keys, "timestamp")
	delete(keys, "event")
	e := commander.StatisticsListed{Stamp: commander.Stamp{At: at.Value.UTC()}}
	for _, name := range slices.Sorted(maps.Keys(keys)) {
		if raw := keys[name]; raw[0] == '{' && statisticsName(name) {
			e.Sections = append(e.Sections, statisticsSection(name, raw))
		} else {
			e.ValuesOutside++
		}
	}
	return []commander.Event{e}, true
}

// statisticsSection reads one section, an object of a line already found to
// be JSON.
func statisticsSection(name string, raw json.RawMessage) commander.StatisticsSection {
	var values map[string]json.RawMessage
	_ = json.Unmarshal(raw, &values) // an object of a valid line always decodes
	s := commander.StatisticsSection{Name: name}
	for _, key := range slices.Sorted(maps.Keys(values)) {
		if v, ok := statisticsFigure(values[key]); ok && statisticsName(key) {
			s.Figures = append(s.Figures, commander.StatisticsFigure{Name: key, Value: v})
		} else {
			s.NotShown++
		}
	}
	return s
}

// statisticsName says whether a name of a section or a figure is passed on:
// one that holds more than spaces and is within the bound.
func statisticsName(name string) bool {
	return strings.TrimSpace(name) != "" && len(name) <= commander.MaxStatisticsNameBytes
}

// statisticsFigure reads a value as a figure. ok is false for a value that is
// no JSON number, and for a number past the bound, which a float64 may not
// hold as the game wrote it.
func statisticsFigure(raw json.RawMessage) (v float64, ok bool) {
	if raw[0] != '-' && (raw[0] < '0' || raw[0] > '9') {
		return 0, false
	}
	const limit = commander.MaxStatisticsFigure
	v, err := strconv.ParseFloat(string(raw), 64)
	switch size := math.Abs(v); {
	case err != nil || size > limit:
		return 0, false
	case size == limit:
		// A number just past the bound rounds to it. One of about this size
		// has no exponent that makes it costly to read exactly.
		exact, read := new(big.Rat).SetString(string(raw))
		if !read || exact.Abs(exact).Cmp(new(big.Rat).SetInt64(limit)) > 0 {
			return 0, false
		}
	}
	return v, true
}
