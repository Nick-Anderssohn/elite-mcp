package journal

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The two formats of the time in a journal file's name: the current one,
// Journal.2026-12-01T233654.01.log, and the one used before 2022,
// Journal.261201233654.01.log. Both are local time with no zone.
const (
	nameLayout    = "2006-01-02T150405"
	oldNameLayout = "060102150405"
)

// Only files with this prefix are journal files. JournalBeta. and
// JournalAlpha. files, which test clients write, are not.
const (
	namePrefix = "Journal."
	nameSuffix = ".log"
)

// sameHour is how close two name times must be for the names alone not to
// decide their order. A name is in local time, so the change of clocks in
// autumn can repeat or reorder an hour of names.
const sameHour = time.Hour

// parseName reads a journal file's name. ok is false for any name that is
// not a journal file's.
//
// The NameTime it returns holds the clock reading of the name, in UTC only
// because a time must have some zone: it is local time, and it is compared
// with another file's NameTime, never with a line's timestamp.
func parseName(name string) (ref commander.FileRef, ok bool) {
	rest, ok := strings.CutPrefix(name, namePrefix)
	if !ok {
		return commander.FileRef{}, false
	}
	rest, ok = strings.CutSuffix(rest, nameSuffix)
	if !ok {
		return commander.FileRef{}, false
	}
	stamp, partText, ok := strings.Cut(rest, ".")
	// The part is two digits, 01 to 99. A part above 99 has never been seen;
	// it is accepted with no leading zero, so that one number has one name.
	if !ok || !shaped(partText, strings.Repeat("0", len(partText))) ||
		len(partText) < 2 || len(partText) > 2 && partText[0] == '0' {
		return commander.FileRef{}, false
	}
	part, err := strconv.Atoi(partText)
	if err != nil {
		return commander.FileRef{}, false
	}
	for _, layout := range []string{nameLayout, oldNameLayout} {
		if !shaped(stamp, layout) {
			continue
		}
		at, err := time.Parse(layout, stamp)
		if err != nil {
			return commander.FileRef{}, false
		}
		return commander.FileRef{NameTime: at, Part: part}, true
	}
	return commander.FileRef{}, false
}

// shaped reports whether s has the shape of layout: the same length, a digit
// wherever layout has one, and layout's own byte everywhere else.
func shaped(s, layout string) bool {
	if len(s) != len(layout) {
		return false
	}
	for i := range len(s) {
		isDigit := s[i] >= '0' && s[i] <= '9'
		if layout[i] >= '0' && layout[i] <= '9' {
			if !isDigit {
				return false
			}
		} else if s[i] != layout[i] {
			return false
		}
	}
	return true
}

// listed is a journal file found in the folder.
type listed struct {
	name string
	ref  commander.FileRef
}

// order sorts files oldest first.
//
// Files are ordered by the time in the name, then by the part number. A run
// of files whose name times are each less than an hour from the next is
// then ordered by the timestamps of their first lines, which are in UTC:
// each file of the run whose first line is known takes its place by that
// timestamp, among the places of such files, and a file with no first line
// yet keeps its place by name.
//
// header returns a file's header, reading its first line when it is not
// known yet.
func order(files []listed, header func(listed) commander.Header) {
	slices.SortStableFunc(files, func(a, b listed) int {
		if c := a.ref.NameTime.Compare(b.ref.NameTime); c != 0 {
			return c
		}
		if c := a.ref.Part - b.ref.Part; c != 0 {
			return c
		}
		return strings.Compare(a.name, b.name)
	})
	for start := 0; start < len(files); {
		end := start + 1
		for end < len(files) && files[end].ref.NameTime.Sub(files[end-1].ref.NameTime) < sameHour {
			end++
		}
		if end-start > 1 {
			byFirstLine(files[start:end], header)
		}
		start = end
	}
}

// byFirstLine reorders a run of files close in name: the files whose first
// line is known are put in the order of its timestamp, in the places such
// files hold; the others stay where they are.
func byFirstLine(run []listed, header func(listed) commander.Header) {
	type known struct {
		file    listed
		started time.Time
	}
	var places []int
	var files []known
	for i, f := range run {
		h := header(f)
		if !h.Known {
			continue
		}
		places = append(places, i)
		files = append(files, known{f, h.Started})
	}
	// Stable, so that two first lines of the same second keep the order of
	// their names.
	slices.SortStableFunc(files, func(a, b known) int {
		if c := a.started.Compare(b.started); c != 0 {
			return c
		}
		return a.file.ref.Part - b.file.ref.Part
	})
	for i, place := range places {
		run[place] = files[i].file
	}
}
