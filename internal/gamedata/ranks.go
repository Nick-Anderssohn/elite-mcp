package gamedata

import (
	"fmt"
	"io/fs"
	"strconv"
)

// The rank names table: the English name of each rank of each of the eight
// ladders of the pilot ranks, keyed by the ladder and the number the journal
// writes for the rank. Names only: no other fact about a rank is bundled.
//
// The ladders are named as commander names them ("combat", "exploration",
// "mercenary"): commander owns that list, because its events name them, and
// a test there checks that each has names here. The numbers of a ladder run
// from 0 to its top with no gap.
var ranksDef = tableDef{
	name: "ranks",
	file: "ranks.tsv",
	key:  []string{"ladder", "number"},
	columns: []column{
		{"ladder", true},
		// number is the rank as the journal writes it, from 0.
		{"number", true},
		{"name", true},
	},
}

// rankIndex is the rank names table, ready for lookups: each ladder's names,
// by number.
type rankIndex struct {
	names map[string][]string
}

// loadRanks reads the rank names table from fsys. It fails on a number that
// is not a whole number from 0, a rank given twice, and a ladder whose
// numbers have a gap or do not start at 0.
func loadRanks(fsys fs.FS) (*rankIndex, error) {
	rows, err := readTable(fsys, ranksDef)
	if err != nil {
		return nil, err
	}
	idx := &rankIndex{names: map[string][]string{}}
	for _, r := range rows {
		ladder := r.fields["ladder"]
		if ladder != Normalize(ladder) {
			return nil, fmt.Errorf("table ranks, line %d: ladder %q is not in normal form", r.line, ladder)
		}
		n, err := strconv.Atoi(r.fields["number"])
		if err != nil || n < 0 {
			return nil, fmt.Errorf("table ranks, line %d: number %q is not a whole number from 0", r.line, r.fields["number"])
		}
		names := idx.names[ladder]
		switch {
		case n < len(names):
			return nil, fmt.Errorf("table ranks, line %d: rank %s/%d is given twice", r.line, ladder, n)
		case n > len(names):
			return nil, fmt.Errorf("table ranks, line %d: rank %s/%d leaves a gap: the ladder's ranks run from 0, in order", r.line, ladder, n)
		}
		idx.names[ladder] = append(names, r.fields["name"])
	}
	return idx, nil
}

// ranks is the rank names table, read at its first use.
var ranks = newLazy(func() (*rankIndex, error) { return loadRanks(dataFiles) })

// RankName returns the English name of a rank. ladder is one of the eight
// names commander gives the ladders ("combat", "trade", "exploration",
// "mercenary", "exobiologist", "cqc", "federation", "empire"); number is the
// rank as the journal writes it. ok is false for a ladder or a number the
// table does not hold.
func RankName(ladder string, number int) (name string, ok bool) {
	names := ranks.get().names[ladder]
	if number < 0 || number >= len(names) {
		return "", false
	}
	return names[number], true
}

// TopRank returns the highest number the table holds for a ladder. ok is
// false for a ladder the table does not hold.
func TopRank(ladder string) (number int, ok bool) {
	names, ok := ranks.get().names[ladder]
	if !ok {
		return 0, false
	}
	return len(names) - 1, true
}
