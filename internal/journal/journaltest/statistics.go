package journaltest

import (
	"encoding/json"
	"time"
)

// The builder of the Statistics line, the game's own lifetime statistics of
// the player, which it writes at each login. It follows the rules of the
// builders in lines.go. Every figure is made up.

// StatisticsSection is one section of a Statistics line: an object that holds
// figures.
type StatisticsSection struct {
	Name string // written as given, an empty name among them
	// Figures are written in the order given, each name and each value as
	// given, so that a test can write a text, a list or one name twice; a
	// json.Number writes the digits as they are.
	Figures []KeyValue
}

// Statistics is the line the game writes at each login with an object for
// each section of its statistics.
type Statistics struct {
	At time.Time
	// Sections are written in the order given; nil writes
	// DefaultStatistics(), and an empty list none.
	Sections []StatisticsSection
	// Outside are keys of the line's own that a test writes after the
	// sections, each value as given, such as one that is no object.
	Outside []KeyValue
	Omit    []string
}

// DefaultStatistics returns the sections a Statistics line writes when given
// none: three of the game's own, each with a few of its names, and made-up
// figures, a whole number of nine digits and a decimal among them.
func DefaultStatistics() []StatisticsSection {
	return []StatisticsSection{
		{Name: "Bank_Account", Figures: []KeyValue{
			{"Current_Wealth", 123456789}, {"Insurance_Claims", 2}, {"MercCoins_Current", 40},
		}},
		{Name: "Crime", Figures: []KeyValue{{"Fines", 3}, {"Total_Fines", 1500}}},
		{Name: "Exploration", Figures: []KeyValue{
			{"Systems_Visited", 12}, {"Greatest_Distance_From_Start", json.Number("1234.567891")},
		}},
	}
}

// Line returns the line.
func (s Statistics) Line() string {
	sections := s.Sections
	if sections == nil {
		sections = DefaultStatistics()
	}
	fields := make([]KeyValue, 0, len(sections)+len(s.Outside))
	for _, sec := range sections {
		fields = append(fields, KeyValue{sec.Name, verbatim(object(nil, sec.Figures...))})
	}
	return build(s.At, "Statistics", s.Omit, append(fields, s.Outside...)...)
}
