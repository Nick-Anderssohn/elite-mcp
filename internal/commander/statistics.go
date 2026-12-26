package commander

import (
	"slices"
	"strings"
	"time"
)

// The game's lifetime statistics of the player, and the rules that keep and
// choose from them:
//
//   - What is held is the last StatisticsListed applied for the commander,
//     whole, with its time. Each replaces the one before; nothing is merged,
//     and no other event changes it.
//   - No section and no figure is named here: what the game's line had is
//     what is held, so one a game update adds is held too.
//   - Choosing sections, and the bounds of an answer, are ChooseStatistics', a
//     pure function over the view.

// The bounds of an answer about the statistics, applied after the sections
// are chosen.
const (
	// MaxStatisticsSections is the most sections a choice holds, and the most
	// section names it lists to choose from.
	MaxStatisticsSections = 40
	// MaxStatisticsFigures is the most figures a choice holds, over all its
	// sections.
	MaxStatisticsFigures = 400
	// MaxNamedSections is the most section names one question is meant to
	// hold, for the schema of the tool that asks; ChooseStatistics itself
	// takes any number.
	MaxNamedSections = 20
)

// heldStatistics is one commander's last statistics line.
type heldStatistics struct {
	listed bool
	line   StatisticsListed
}

// list applies a StatisticsListed: it replaces what was held, whole.
func (h *heldStatistics) list(e StatisticsListed) {
	*h = heldStatistics{listed: true, line: e}
}

// Statistics is the game's lifetime statistics of the current commander: its
// last line of them, whole. Its values are set only when Known is KnownYes,
// which is once a line is held.
type Statistics struct {
	Known Known
	// ListedAt is the time of the game's line: every figure is as of then.
	ListedAt time.Time
	// Sections are every section of the line, in order of name.
	Sections []StatisticsSection
	// ValuesOutside is how many of the line's own keys are no section.
	ValuesOutside int
}

// Statistics returns the game's last statistics of the current commander.
// When no line is held for them, they are not written yet during a login
// still arriving, and otherwise not found, for the reason the walk back
// ended.
func (s *State) Statistics() Statistics {
	c := s.current
	if c == nil || !c.statistics.listed {
		return Statistics{Known: s.reason(c, false)}
	}
	line := c.statistics.line
	out := Statistics{
		Known:         KnownYes,
		ListedAt:      line.At,
		Sections:      make([]StatisticsSection, 0, len(line.Sections)),
		ValuesOutside: line.ValuesOutside,
	}
	for _, sec := range line.Sections {
		sec.Figures = slices.Clone(sec.Figures)
		out.Sections = append(out.Sections, sec)
	}
	return out
}

// statisticsListed says whether a statistics line is held for the current
// commander.
func (s *State) statisticsListed() bool {
	return s.current != nil && s.current.statistics.listed
}

// StatisticsChoice is the sections of the statistics an answer shows, within
// its bounds, with what the bounds left out counted.
type StatisticsChoice struct {
	// Sections are the sections kept, in order of name, at most
	// MaxStatisticsSections, with at most MaxStatisticsFigures figures over
	// them all, filled in order: a section's NotShown also counts the figures
	// past that bound.
	Sections []StatisticsSection
	// SectionsLeftOut is how many more sections were kept.
	SectionsLeftOut int
	// NamesNotMatched are, when names are given, each name, as typed with its
	// outer spaces trimmed, that matches no section, once each, in the order
	// typed. Nil when none is given.
	NamesNotMatched []string
	// SectionNames are the names of the line's own sections, to choose from,
	// in order, at most MaxStatisticsSections: given only when NamesNotMatched
	// holds a name.
	SectionNames []string
}

// ChooseStatistics returns the sections of the statistics that match a name,
// or every section when no name is given, within the bounds of an answer. Two
// names match when, in lower case, with each underscore read as a space and
// each run of white space made one space with none at either end, they are
// equal. A name that is empty or only spaces is none. It changes nothing it
// is given, shares nothing with it, and gives nothing for statistics not
// known.
func ChooseStatistics(st Statistics, names []string) StatisticsChoice {
	if st.Known != KnownYes {
		return StatisticsChoice{}
	}
	names = slices.DeleteFunc(slices.Clone(names), blank)
	sections := st.Sections
	var out StatisticsChoice
	if len(names) > 0 {
		asked := map[string]bool{} // each folded name typed, and whether a section matched it
		for _, n := range names {
			asked[foldSection(n)] = false
		}
		sections = nil
		for _, sec := range st.Sections {
			f := foldSection(sec.Name)
			if _, ok := asked[f]; ok {
				asked[f] = true
				sections = append(sections, sec)
			}
		}
		out.NamesNotMatched = []string{}
		for _, n := range names {
			if f := foldSection(n); !asked[f] {
				asked[f] = true // once, however often it was typed
				out.NamesNotMatched = append(out.NamesNotMatched, strings.TrimSpace(n))
			}
		}
	}
	if len(out.NamesNotMatched) > 0 {
		out.SectionNames = []string{}
		for _, sec := range st.Sections[:min(len(st.Sections), MaxStatisticsSections)] {
			out.SectionNames = append(out.SectionNames, sec.Name)
		}
	}
	shown := min(len(sections), MaxStatisticsSections)
	out.SectionsLeftOut = len(sections) - shown
	out.Sections = make([]StatisticsSection, 0, shown)
	room := MaxStatisticsFigures
	for _, sec := range sections[:shown] {
		n := min(len(sec.Figures), room)
		room -= n
		sec.NotShown += len(sec.Figures) - n
		sec.Figures = slices.Clone(sec.Figures[:n])
		out.Sections = append(out.Sections, sec)
	}
	return out
}

// foldSection returns a section's name as a choice compares it: as foldName
// gives it, with each underscore read as a space, since the game joins the
// words of a name with one.
func foldSection(s string) string {
	return foldName(strings.ReplaceAll(s, "_", " "))
}
