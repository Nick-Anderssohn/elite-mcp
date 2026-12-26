package livecheck

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The check of the Statistics line: every Statistics line of a journal
// folder, decoded through journal, against the raw lines counted here, from
// the raw bytes, with no decoder, so a decoder that reads nothing cannot
// pass once the folder holds such a line. It names no section and no figure:
// an update can add either.
//
// What it counts is fixed by the plan of cycle 48, contract 9, and may not
// change to get a pass. Of the StatisticsListed events, and of the raw
// Statistics lines for the figure of the same name with raw_ before it:
//
//   - lines: the lines.
//   - sections: the sections; raw: the keys of a line but timestamp and event
//     that hold an object and whose name is kept.
//   - figures: the figures; raw: the keys of a section that hold a JSON
//     number of at most statisticsLimit either way and whose name is kept.
//   - not_figures: the values a section counts and does not give; raw: every
//     other key of a section.
//   - outside: the values of a line that are counted and are no section; raw:
//     every other key of a line.
//   - values_changed: the figures given whose shortest decimal form, which is
//     how an answer writes them, is not the same number as the raw digits of
//     the same line, section and name, compared as exact decimals; a figure
//     the raw line does not hold there is one of them.
//
// A name is kept when it holds more than spaces and has at most
// statisticsNameBytes bytes. The two bounds are written out here, apart from
// commander's, so that a bound changed there alone fails the check.
//
// It passes when each figure equals its raw figure and values_changed is 0.
//
// Its line, `live statistics:`, holds counts only, and a failure names one of
// the figures above and counts, never a section, a figure or a value of the
// folder.
//
// The owner may be playing while the check runs. The raw lines are counted
// before the reader reads the folder and again after it, and a taking is one
// reading when the two counts are the same: no Statistics line was written
// while the reader read. A taking that is not is taken again, at most
// statisticsTries times in all; the last is judged.

const (
	eventStatistics = "Statistics"

	keyTimestamp = "timestamp"
	keyEvent     = "event"

	// statisticsNameBytes is the most bytes of the name of a section or a
	// figure that is kept.
	statisticsNameBytes = 80
	// statisticsLimit is the largest number that is a figure, and its
	// negative the smallest: 2 to the power of 53, less 1.
	statisticsLimit = "9007199254740991"

	// statisticsTries is the most times the folder is taken.
	statisticsTries = 3
)

// statisticsCount is what the check found, in counts.
type statisticsCount struct {
	Got           statisticsTotals // what the reader gave
	Raw           statisticsTotals // what the raw lines hold
	ValuesChanged int              // figures given that are not the raw number
}

// statisticsTotals is what one side of the check holds, in counts.
type statisticsTotals struct {
	Lines      int
	Sections   int
	Figures    int
	NotFigures int
	Outside    int
}

// String is the one line the check logs. It holds counts only.
func (c statisticsCount) String() string {
	return fmt.Sprintf("live statistics: lines=%d raw_lines=%d sections=%d raw_sections=%d figures=%d raw_figures=%d not_figures=%d raw_not_figures=%d outside=%d raw_outside=%d values_changed=%d",
		c.Got.Lines, c.Raw.Lines, c.Got.Sections, c.Raw.Sections, c.Got.Figures, c.Raw.Figures,
		c.Got.NotFigures, c.Raw.NotFigures, c.Got.Outside, c.Raw.Outside, c.ValuesChanged)
}

// failures returns what is wrong, in words of this test's own and counts;
// none when it passes.
func (c statisticsCount) failures() []string {
	var out []string
	for _, p := range []struct {
		what     string
		got, raw int
	}{
		{"lines", c.Got.Lines, c.Raw.Lines},
		{"sections", c.Got.Sections, c.Raw.Sections},
		{"figures", c.Got.Figures, c.Raw.Figures},
		{"not_figures", c.Got.NotFigures, c.Raw.NotFigures},
		{"outside", c.Got.Outside, c.Raw.Outside},
	} {
		if p.got != p.raw {
			out = append(out, fmt.Sprintf("%s: the reader gave %d, and the raw Statistics lines hold %d", p.what, p.got, p.raw))
		}
	}
	if c.ValuesChanged != 0 {
		out = append(out, fmt.Sprintf("values_changed: %d figures given are not the number the raw line holds", c.ValuesChanged))
	}
	return out
}

// rawFigures is the raw digits of each figure of one raw Statistics line, by
// its section and its name.
type rawFigures map[string]map[string]string

// rawStatistics is what the raw Statistics lines of a folder hold.
type rawStatistics struct {
	totals statisticsTotals
	// byTime is the figures of each line, by the line's time, in Unix
	// seconds. Two lines of one second keep the order of their files' names,
	// then the order in the file. A line whose time cannot be read is not
	// here, though it is counted.
	byTime map[int64][]rawFigures
}

// checkStatisticsFolder reads the journal folder dir, raw and through
// journal, and checks it, taking it again while a Statistics line was written
// during the reading, at most statisticsTries times in all.
func checkStatisticsFolder(ctx context.Context, dir string) (statisticsCount, error) {
	var c statisticsCount
	for range statisticsTries {
		before, err := readRawStatistics(dir)
		if err != nil {
			return statisticsCount{}, err
		}
		batches, err := readFolder(ctx, dir)
		if err != nil {
			return statisticsCount{}, err
		}
		after, err := readRawStatistics(dir)
		if err != nil {
			return statisticsCount{}, err
		}
		c = judgeStatistics(batches, after)
		if before.totals == after.totals {
			break
		}
	}
	return c, nil
}

// judgeStatistics counts the statistics events of batches beside raw, and
// compares each figure they give with the raw digits of the line of the same
// time. It reads every event the reader decoded, whatever its file: raw was
// read from the same files.
func judgeStatistics(batches []commander.Batch, raw rawStatistics) statisticsCount {
	c := statisticsCount{Raw: raw.totals}
	taken := map[int64]int{} // the raw lines of a time already compared
	for _, b := range batches {
		for _, e := range b.Events {
			line, ok := e.(commander.StatisticsListed)
			if !ok {
				continue
			}
			c.Got.Lines++
			c.Got.Sections += len(line.Sections)
			c.Got.Outside += line.ValuesOutside
			at := line.At.Unix()
			var held rawFigures
			if n := taken[at]; n < len(raw.byTime[at]) {
				held = raw.byTime[at][n]
				taken[at]++
			}
			for _, s := range line.Sections {
				c.Got.Figures += len(s.Figures)
				c.Got.NotFigures += s.NotShown
				for _, f := range s.Figures {
					digits, ok := held[s.Name][f.Name]
					if !ok || decimalOf(digits) != decimalOf(strconv.FormatFloat(f.Value, 'g', -1, 64)) {
						c.ValuesChanged++
					}
				}
			}
		}
	}
	return c
}

// readRawStatistics reads the raw Statistics lines of every journal file of
// dir that the reader reads.
func readRawStatistics(dir string) (rawStatistics, error) {
	files, _, err := rawJournals(dir)
	if err != nil {
		return rawStatistics{}, err
	}
	r := rawStatistics{byTime: map[int64][]rawFigures{}}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if readerReads(name) {
			r.addFile(files[name])
		}
	}
	return r, nil
}

// addFile adds the Statistics lines of one raw journal file. It reads the
// lines rawEvents gives: as the reader does, only whole lines, and none that
// is not a JSON object.
func (r *rawStatistics) addFile(data []byte) {
	for event, fields := range rawEvents(data) {
		if event != eventStatistics {
			continue
		}
		r.totals.Lines++
		figures := rawFigures{}
		for name, value := range fields {
			switch {
			case name == keyTimestamp || name == keyEvent:
			case isJSONObject(value) && keptStatisticsName(name):
				r.totals.Sections++
				figures[name] = r.addSection(value)
			default:
				r.totals.Outside++
			}
		}
		if at, err := time.Parse(time.RFC3339, stringOf(fields[keyTimestamp])); err == nil {
			r.byTime[at.Unix()] = append(r.byTime[at.Unix()], figures)
		}
	}
}

// addSection counts the values of one raw section, a JSON object, and returns
// the raw digits of its figures, by name.
func (r *rawStatistics) addSection(section json.RawMessage) map[string]string {
	var values map[string]json.RawMessage
	_ = json.Unmarshal(section, &values) // an object of a whole line always decodes
	figures := map[string]string{}
	for name, value := range values {
		if keptStatisticsName(name) && isRawFigure(value) {
			r.totals.Figures++
			figures[name] = string(value)
		} else {
			r.totals.NotFigures++
		}
	}
	return figures
}

// keptStatisticsName says whether the name of a section or a figure is kept.
func keptStatisticsName(name string) bool {
	return strings.TrimSpace(name) != "" && len(name) <= statisticsNameBytes
}

// isRawFigure says whether a raw value is a JSON number that is at most
// statisticsLimit, with its sign set aside.
func isRawFigure(raw json.RawMessage) bool {
	if b := firstByte(raw); b != '-' && (b < '0' || b > '9') {
		return false
	}
	return decimalOf(string(raw)).within(decimalOf(statisticsLimit))
}

// decimal is an exact decimal number in the one form each number has: 0 and
// its digits, with no zero at either end, times 10 to the power of point. Two
// are the same number exactly when they are equal. The zero value is 0.
type decimal struct {
	negative bool
	digits   string
	point    int
}

// decimalOf returns the number that text, a JSON number, writes.
func decimalOf(text string) decimal {
	text, negative := strings.CutPrefix(text, "-")
	exponent := 0
	if i := strings.IndexAny(text, "eE"); i >= 0 {
		// An exponent past an int is read as the int nearest to it, and then
		// brought within a bound that no length of digits can overflow.
		const most = 1 << 30
		exponent, _ = strconv.Atoi(text[i+1:])
		exponent = max(-most, min(exponent, most))
		text = text[:i]
	}
	whole, fraction, _ := strings.Cut(text, ".")
	all := whole + fraction
	digits := strings.TrimLeft(all, "0")
	d := decimal{
		negative: negative,
		digits:   strings.TrimRight(digits, "0"),
		point:    len(whole) + exponent - (len(all) - len(digits)),
	}
	if d.digits == "" {
		return decimal{}
	}
	return d
}

// within says whether d is at most limit, a number above 0, with the sign of
// d set aside.
func (d decimal) within(limit decimal) bool {
	if d.digits == "" || d.point != limit.point {
		return d.digits == "" || d.point < limit.point
	}
	return d.digits <= limit.digits
}

// TestLiveStatistics runs the check of the Statistics line over the real
// journal folder. It passes when the reader gave every line, section and
// figure the raw lines hold, counted every other value, and changed no
// number. It logs one line of counts, and on a failure counts only.
func TestLiveStatistics(t *testing.T) {
	dir := journalFolder(t)
	c, err := checkStatisticsFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	for _, f := range c.failures() {
		t.Error(f)
	}
}
