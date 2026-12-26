package statetools

import (
	"context"
	"strconv"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// careerStatisticsName is the tool's name.
const careerStatisticsName = "career_statistics"

// careerStatisticsDescription is what the model reads to decide when and how
// to call the tool. What the tool reports comes first, then what it reads; as
// of when the figures are and what writes them again; what those of crime and
// of the bank are not, and which tools answer that; that the names and the
// numbers are the game's and the server keeps no list of them;
// mercCoinFigureSentence, the one sentence that names a figure; how a section
// is named, and what is given for a name not found; the bounds, read from
// commander's constants; and one example call.
var careerStatisticsDescription = "Reports the player's career statistics in Elite Dangerous: the lifetime figures the game itself keeps, section by section, " +
	"of combat, trading, mining, exploration and more, such as how far from the start they have been. " +
	"It reads the game's own journal files on this PC, and changes nothing; it calls no outside service. " +
	"The game writes them at each login, so every figure is as of statistics_as_of, the time of its last such line, " +
	"and nothing the player did since is in any of them; " +
	"going to the main menu and back into the game is a login, which writes them again. " +
	"They are totals and records as of that login: those of crime are not what the player owes now, nor those of the bank what they hold now. " +
	"fines_and_bounties reports the fines and bounties the journal recorded, and commander_status gives the credits. " +
	"Each section and each figure has the game's own name, and each value is the number the game wrote, with no unit: " +
	"the server keeps no list of them, so one a game update adds is shown too. " +
	mercCoinFigureSentence +
	"sections keeps the sections named, up to " + strconv.Itoa(commander.MaxNamedSections) + ", " +
	"matched ignoring case, extra spaces and whether a space or an underscore joins the words; " +
	"sections_not_found lists each name the line has no section of, and section_names then gives the sections to choose from. " +
	"An answer holds at most " + strconv.Itoa(commander.MaxStatisticsSections) + " sections and " +
	strconv.Itoa(commander.MaxStatisticsFigures) + " figures and counts what it leaves out; name sections to see the rest. " +
	envelopeSentences + "\n" +
	`Example: {"sections": ["Exploration"]}`

// mercCoinFigureSentence is what career_statistics says of the one figure a
// text names: that its meaning rests on its name, since Frontier does not
// document it. engineering_plan names the same figure, in its description and
// in the text of merc_coin_total. The three are read again when the game
// updates.
const mercCoinFigureSentence = "MercCoins_Current is by its name the player's Merc Coin at that login; the game writes it, and Frontier does not document it. "

// The refusals of a name of sections. Neither holds a name typed.
var (
	blankSectionNameRefused = "A name of sections is empty or only spaces. " +
		"Give each section by the game's name for it, such as Exploration, or leave sections out for every section."
	longSectionNameRefused = "A name of sections has more than " + strconv.Itoa(maxNameRunes) + " characters, the most a name may have. " +
		"Give each section by the game's name for it, such as Exploration."
)

// careerStatisticsInput is the tool's arguments.
type careerStatisticsInput struct {
	Sections []string `json:"sections,omitempty" jsonschema:"Only these sections, each by the game's name for it, such as Exploration. Matched ignoring case, extra spaces and whether a space or an underscore joins the words. Every section when absent."`
}

// careerStatisticsOutput is the tool's answer. When the statistics are not
// known, statistics is empty and listed in not_known, and nothing else of the
// tool's own is given.
type careerStatisticsOutput struct {
	StatisticsAsOf        string                    `json:"statistics_as_of,omitempty" jsonschema:"The time of the game's line every figure comes from, in UTC, RFC 3339. The game writes the statistics at each login, and nothing the player did since is in them. Absent when the statistics are not known."`
	Statistics            []statisticsSectionOutput `json:"statistics" jsonschema:"One row for each section kept, in order of name. Empty when the line has none of the sections asked for, or none at all, or when the statistics are not known, which not_known then says."`
	SectionsLeftOut       *int                      `json:"sections_left_out,omitempty" jsonschema:"How many more sections were kept than one answer holds, and are not in statistics. Present only above 0."`
	ValuesOutsideSections *int                      `json:"values_outside_sections,omitempty" jsonschema:"How many values of the game's line are not shown as a section, whatever sections were asked for: a value that is no object, and a section whose name is blank or too long. Present only above 0."`
	SectionsNotFound      *[]string                 `json:"sections_not_found,omitempty" jsonschema:"Given when sections names any and the statistics are known: each name the line has no section of, as typed, its outer spaces trimmed. Empty when every name was found."`
	SectionNames          *[]string                 `json:"section_names,omitempty" jsonschema:"The line's own section names, in order, to choose from, as many as one answer holds. Given only when sections_not_found is not empty."`
	envelope
}

// statisticsSectionOutput is one section of the statistics.
type statisticsSectionOutput struct {
	Section string `json:"section" jsonschema:"The section, as the game names it."`
	// Figures is never nil: a nil map would be written as null, which the
	// output schema refuses.
	Figures  map[string]float64 `json:"figures" jsonschema:"Each figure by the game's own name, with the number the game wrote and no unit. An empty object when the section has none."`
	NotShown *int               `json:"not_shown,omitempty" jsonschema:"How many values of the section are not in figures: a value that is no number, a number too large to pass on unaltered, one whose name is blank or too long, and the figures past the most one answer holds. Present only above 0."`
}

// statisticsPart is the statistics when they are not known.
var statisticsPart = part{
	name:     "statistics",
	how:      "The game writes the career statistics at each login: going to the main menu and back into the game is a login.",
	arriving: "The game writes them up to about a minute into a login; ask again then.",
}

// careerStatisticsDef returns the tool's Def. The most names of sections come
// from commander. The tool reads files on this PC only, so it is not
// open-world.
func careerStatisticsDef() toolkit.Def {
	maxNames := commander.MaxNamedSections
	return toolkit.Def{
		Name:        careerStatisticsName,
		Description: careerStatisticsDescription,
		OpenWorld:   false,
		Props:       map[string]toolkit.Prop{"sections": {MaxItems: &maxNames}},
	}
}

func addCareerStatistics(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, careerStatisticsDef(), func(ctx context.Context, in careerStatisticsInput) (careerStatisticsOutput, error) {
		if err := refuseNames(in.Sections, blankSectionNameRefused, longSectionNameRefused); err != nil {
			return careerStatisticsOutput{}, err
		}
		v, err := ask(ctx, e, t.Statistics, func(v commander.StatisticsView) commander.Meta { return v.Meta })
		if err != nil {
			return careerStatisticsOutput{}, err
		}
		return careerStatisticsOut(v, in.Sections), nil
	})
}

// careerStatisticsOut maps a view to the answer, field by field, with the
// sections the names keep. Which sections are kept, their order, the bounds
// and every count are commander's ChooseStatistics', and every figure is
// passed on as the view holds it: none is rounded, added or given a unit.
func careerStatisticsOut(v commander.StatisticsView, names []string) careerStatisticsOutput {
	out := careerStatisticsOutput{Statistics: []statisticsSectionOutput{}}
	st := v.Statistics
	if st.Known != commander.KnownYes {
		out.envelope = newEnvelope(v.Meta, []notKnown{statisticsPart.missing(st.Known)})
		return out
	}
	chosen := commander.ChooseStatistics(st, names)
	out.StatisticsAsOf = timestamp(st.ListedAt)
	for _, sec := range chosen.Sections {
		row := statisticsSectionOutput{Section: sec.Name, Figures: make(map[string]float64, len(sec.Figures)), NotShown: aboveZero(sec.NotShown)}
		for _, f := range sec.Figures {
			row.Figures[f.Name] = f.Value
		}
		out.Statistics = append(out.Statistics, row)
	}
	out.SectionsLeftOut = aboveZero(chosen.SectionsLeftOut)
	out.ValuesOutsideSections = aboveZero(st.ValuesOutside)
	out.SectionsNotFound = listGiven(chosen.NamesNotMatched)
	out.SectionNames = listGiven(chosen.SectionNames)
	out.envelope = newEnvelope(v.Meta, nil)
	return out
}
