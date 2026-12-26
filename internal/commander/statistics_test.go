package commander

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The tests of the career statistics. Every figure is made up.

// figure returns a figure of a section.
func figure(name string, v float64) StatisticsFigure { return StatisticsFigure{Name: name, Value: v} }

// section returns a section with its figures.
func section(name string, figures ...StatisticsFigure) StatisticsSection {
	return StatisticsSection{Name: name, Figures: figures}
}

// statsListed returns a StatisticsListed with its sections.
func statsListed(minutes int, sections ...StatisticsSection) StatisticsListed {
	return StatisticsListed{Stamp: st(minutes), Sections: sections}
}

// statisticsFrom asks a Tracker for Statistics and fails the test on an
// error.
func statisticsFrom(t *testing.T, tr *Tracker) StatisticsView {
	t.Helper()
	v, err := tr.Statistics(t.Context())
	if err != nil {
		t.Fatalf("Statistics: %v", err)
	}
	return v
}

// knownStatistics returns statistics known, with the sections given.
func knownStatistics(sections ...StatisticsSection) Statistics {
	return Statistics{Known: KnownYes, ListedAt: at(0), Sections: sections}
}

// sectionNames returns the names of sections, in order.
func sectionNames(ss []StatisticsSection) []string {
	out := []string{}
	for _, s := range ss {
		out = append(out, s.Name)
	}
	return out
}

func TestStatisticsRecord(t *testing.T) {
	first := statsListed(1, section("Crime", figure("Fines", 3)), section("Exploration", figure("Systems_Visited", 12)))
	second := statsListed(10, StatisticsSection{Name: "Exploration", Figures: []StatisticsFigure{figure("Systems_Visited", 20.5)}, NotShown: 2})
	second.ValuesOutside = 1
	want := Statistics{Known: KnownYes, ListedAt: at(10), Sections: second.Sections, ValuesOutside: 1}

	t.Run("the_last_line_whole", func(t *testing.T) {
		// Nothing of the first line is left: no section is merged.
		if got := withMaterials(first, second).Statistics(); !reflect.DeepEqual(got, want) {
			t.Errorf("the statistics are\n%+v\nwant\n%+v", got, want)
		}
		if got := withMaterials(statsListed(1)).Statistics(); got.Known != KnownYes || got.Sections == nil || len(got.Sections) != 0 {
			t.Errorf("a line with no section gives %+v, want it known and empty", got)
		}
	})
	t.Run("kept_by_commander", func(t *testing.T) {
		s := applied(login(0, pilot, pilotFID), second, login(20, other, otherFID))
		if got := s.Statistics(); got.Known != NotWrittenYet || got.Sections != nil {
			t.Errorf("another commander, whose login is arriving, is given %+v, want nothing", got)
		}
		s.Apply(first)
		s.Apply(login(30, pilot, pilotFID))
		if got := s.Statistics(); !reflect.DeepEqual(got, want) {
			t.Errorf("back at the first commander: %+v\nwant %+v", got, want)
		}
		if got := applied(second, login(20, pilot, pilotFID)).Statistics(); got.Known == KnownYes {
			t.Errorf("a line before any login gives %+v", got)
		}
	})
	t.Run("no_other_line_changes_it", func(t *testing.T) {
		s := withMaterials(second)
		for _, e := range append(session(20, pilot, pilotFID, "Sol", 5000),
			jumpedWith(30, "Achenar", factionsWith(reputed(gaia, 5))), Died{Stamp: st(31)}, Resurrected{Stamp: st(32)},
			fined(33, gaia, 100), GameClosed{Stamp: st(40)}) {
			s.Apply(e)
			if got := s.Statistics(); !reflect.DeepEqual(got, want) {
				t.Fatalf("after a %T: %+v\nwant %+v", e, got, want)
			}
		}
	})
	t.Run("a_view_is_a_copy", func(t *testing.T) {
		tr := track(source(file(0, login(0, pilot, pilotFID), second)))
		v := statisticsFrom(t, tr)
		choice := ChooseStatistics(v.Statistics, nil)
		choice.Sections[0].Figures[0].Value = 98
		choice.Sections[0].Name = "Changed"
		if !reflect.DeepEqual(v.Statistics, want) {
			t.Errorf("changing a choice changed the view: %+v", v.Statistics)
		}
		v.Statistics.Sections[0].Figures[0] = figure("Changed", 99)
		v.Statistics.Sections[0].Name = "Changed"
		if got := statisticsFrom(t, tr).Statistics; !reflect.DeepEqual(got, want) {
			t.Errorf("changing a view changed the Tracker: %+v", got)
		}
	})
}

// needStatisticsTest is the subtest of TestNeeds for the statistics.
func needStatisticsTest(t *testing.T) {
	for name, h := range map[string][]Batch{
		"nothing":                nil,
		"no login":               held(file(0, statsListed(0))),
		"a login alone":          held(file(0, login(0, pilot, pilotFID))),
		"another commander's":    held(file(0, login(0, other, otherFID), statsListed(1), login(2, pilot, pilotFID))),
		"one in a Legacy file":   held(legacyFile(0, login(0, pilot, pilotFID), statsListed(1)), file(1, login(1440, pilot, pilotFID))),
		"the superpowers' alone": held(file(0, login(0, pilot, pilotFID), ReputationListed{Stamp: st(1)})),
	} {
		if found(needStatistics, h) {
			t.Errorf("%s met the need", name)
		}
	}
	if !found(needStatistics, held(file(0, login(0, pilot, pilotFID), statsListed(1)))) {
		t.Error("a statistics line did not meet the need")
	}
	if !found(needStatistics, held(file(0, login(0, pilot, pilotFID), statsListed(1)), file(1, login(1440, pilot, pilotFID)))) {
		t.Error("an earlier login's statistics line did not meet the need")
	}
}

func TestStatisticsNeedALine(t *testing.T) {
	older := statsListed(-2879, section("Exploration", figure("Systems_Visited", 5)))
	middle := statsListed(-1439, section("Exploration", figure("Systems_Visited", 12)))
	folder := func() *fakeSource {
		return source(
			file(-2, append(traderLogin(-2880), older)...),
			file(-1, append(traderLogin(-1440), middle)...),
			// The newest login has not written its line.
			file(0, login(0, pilot, pilotFID)),
		)
	}
	t.Run("a_login_cut_off_before_its_line", func(t *testing.T) {
		src := folder()
		tr := track(src)
		v := statisticsFrom(t, tr)
		if v.Statistics.Known != KnownYes || !v.Statistics.ListedAt.Equal(at(-1439)) || v.Statistics.Sections[0].Figures[0].Value != 12 {
			t.Errorf("the statistics are %+v, want the earlier login's with its time", v.Statistics)
		}
		if !v.LoginArriving || v.Counts.FilesWalked != 2 {
			t.Errorf("arriving %v after %d files, want a login arriving and the walk stopped at the line", v.LoginArriving, v.Counts.FilesWalked)
		}
		// The line comes, and is used at once.
		src.add(src.files[2], statsListed(1, section("Exploration", figure("Systems_Visited", 13))))
		if got := statisticsFrom(t, tr).Statistics; !got.ListedAt.Equal(at(1)) {
			t.Errorf("once the line has come: %+v", got)
		}
	})
	t.Run("stops_at_the_newest_line", func(t *testing.T) {
		src := folder()
		src.files = src.files[:2]
		if v := statisticsFrom(t, track(src)); v.Counts.FilesWalked != 1 || src.olderCalls != 0 {
			t.Errorf("%d files walked, want the newest alone", v.Counts.FilesWalked)
		}
	})
	t.Run("no_line_in_reach", func(t *testing.T) {
		for _, c := range []struct {
			name string
			src  *fakeSource
			want Known
		}{
			{"in no file", source(file(-1, traderLogin(-1440)...), file(0, session(0, pilot, pilotFID, "Sol", 1000)...)), NotInJournals},
			{"past the cap", source(file(-181, append(traderLogin(-181*1440), statsListed(-181*1440+1))...),
				file(0, session(0, pilot, pilotFID, "Sol", 1000)...)), BeyondLookBack},
			{"login arriving", source(file(0, login(0, pilot, pilotFID))), NotWrittenYet},
			{"no login", source(file(0, statsListed(0))), NotInJournals},
		} {
			got := statisticsFrom(t, track(c.src)).Statistics
			if !reflect.DeepEqual(got, Statistics{Known: c.want}) {
				t.Errorf("%s: %+v, want %v and nothing else", c.name, got, c.want)
			}
		}
	})
	t.Run("the_same_whatever_was_asked_before", func(t *testing.T) {
		first := statisticsFrom(t, track(folder())).Statistics
		for question, ask := range map[string]func(*Tracker){
			"materials":          func(tr *Tracker) { _, _ = tr.Materials(t.Context()) },
			"status":             func(tr *Tracker) { status(t, tr) },
			"trades":             func(tr *Tracker) { tradesFrom(t, tr) },
			"faction_reputation": func(tr *Tracker) { factionsFrom(t, tr) },
			"statistics":         func(tr *Tracker) { statisticsFrom(t, tr) },
		} {
			tr := track(folder())
			ask(tr)
			if got := statisticsFrom(t, tr).Statistics; !reflect.DeepEqual(got, first) {
				t.Errorf("after %s: %+v\nwant %+v, as when asked first", question, got, first)
			}
		}
	})
	t.Run("reads_no_side_file", func(t *testing.T) {
		src := folder()
		statisticsFrom(t, track(src))
		if n := src.statusCalls + src.modulePowerCalls + src.routeCalls + src.cargoCalls + src.marketCalls; n != 0 {
			t.Errorf("the question read a side file %d times", n)
		}
	})
}

func TestStatisticsChosen(t *testing.T) {
	st := knownStatistics(section("Bank_Account", figure("Current_Wealth", 5)), section("CRIME"),
		section("Crime", figure("Fines", 3)), section("Exploration", figure("Systems_Visited", 12)))
	// many returns a number of sections, each with a number of figures.
	many := func(sections, figures int) Statistics {
		out := knownStatistics()
		for i := range sections {
			s := section(fmt.Sprintf("S%03d", i))
			for j := range figures {
				s.Figures = append(s.Figures, figure(fmt.Sprintf("f%03d", j), float64(j)))
			}
			out.Sections = append(out.Sections, s)
		}
		return out
	}

	t.Run("every_section_without_names", func(t *testing.T) {
		for _, names := range [][]string{nil, {}, {"", "  "}} {
			got := ChooseStatistics(st, names)
			if !reflect.DeepEqual(got, StatisticsChoice{Sections: got.Sections}) || !reflect.DeepEqual(sectionNames(got.Sections), sectionNames(st.Sections)) {
				t.Errorf("names %q choose %+v, want every section and nothing else", names, got)
			}
		}
		if got := ChooseStatistics(Statistics{Known: NotInJournals}, []string{"Crime"}); !reflect.DeepEqual(got, StatisticsChoice{}) {
			t.Errorf("statistics not known give %+v, want nothing", got)
		}
		if got := ChooseStatistics(knownStatistics(), nil); got.Sections == nil || len(got.Sections) != 0 {
			t.Errorf("a line with no section gives %+v, want an empty list", got)
		}
	})
	t.Run("case_spaces_and_underscores", func(t *testing.T) {
		for _, name := range []string{"Bank_Account", "bank account", "  BANK \t account ", "bank__account", "_bank_account_"} {
			if got := ChooseStatistics(st, []string{name}); !reflect.DeepEqual(sectionNames(got.Sections), []string{"Bank_Account"}) || len(got.NamesNotMatched) != 0 {
				t.Errorf("%q chooses %+v, want Bank_Account", name, got)
			}
		}
		// Nothing else is set aside.
		for _, name := range []string{"BankAccount", "bank-account", "bank", "bank account."} {
			if got := ChooseStatistics(st, []string{name}); len(got.Sections) != 0 || got.Sections == nil {
				t.Errorf("%q chooses %+v, want none", name, got.Sections)
			}
		}
		// Every section that matches is kept, in order of name whatever the
		// order typed.
		got := ChooseStatistics(st, []string{"exploration", "crime"})
		if want := []string{"CRIME", "Crime", "Exploration"}; !reflect.DeepEqual(sectionNames(got.Sections), want) {
			t.Errorf("chose %v, want %v", sectionNames(got.Sections), want)
		}
	})
	t.Run("a_name_not_found", func(t *testing.T) {
		names := []string{" Piracy  now ", "crime", "Fines", "_"}
		typed := slices.Clone(names)
		got := ChooseStatistics(st, names)
		if want := []string{"Piracy  now", "Fines", "_"}; !reflect.DeepEqual(got.NamesNotMatched, want) {
			t.Errorf("not matched: %q, want %q, as typed and in that order", got.NamesNotMatched, want)
		}
		if !reflect.DeepEqual(got.SectionNames, sectionNames(st.Sections)) {
			t.Errorf("the names to choose from are %q", got.SectionNames)
		}
		if !reflect.DeepEqual(names, typed) {
			t.Errorf("the names given were changed: %q", names)
		}
		// With every name found there is nothing to choose from.
		if got := ChooseStatistics(st, []string{"crime"}); got.NamesNotMatched == nil || len(got.NamesNotMatched) != 0 || got.SectionNames != nil {
			t.Errorf("every name found gives %+v, want an empty list and no names", got)
		}
		if got := ChooseStatistics(many(41, 0), []string{"x"}).SectionNames; len(got) != 40 || got[0] != "S000" || got[39] != "S039" {
			t.Errorf("%d names to choose from, want the first 40", len(got))
		}
	})
	t.Run("a_name_typed_twice", func(t *testing.T) {
		got := ChooseStatistics(st, []string{"Exploration", "EXPLORATION", "piracy", " Piracy", "PIRACY"})
		if !reflect.DeepEqual(sectionNames(got.Sections), []string{"Exploration"}) || !reflect.DeepEqual(got.NamesNotMatched, []string{"piracy"}) {
			t.Errorf("chose %v and did not match %q, want each once", sectionNames(got.Sections), got.NamesNotMatched)
		}
	})
	t.Run("the_bound_on_figures", func(t *testing.T) {
		if MaxStatisticsFigures != 400 {
			t.Errorf("the bound is %d figures, want 400", MaxStatisticsFigures)
		}
		if got := ChooseStatistics(many(2, 200), nil); got.Sections[0].NotShown != 0 || got.Sections[1].NotShown != 0 || len(got.Sections[1].Figures) != 200 {
			t.Errorf("400 figures: %d and %d not shown, want none", got.Sections[0].NotShown, got.Sections[1].NotShown)
		}
		in := many(3, 250)
		in.Sections[1].NotShown = 7
		got := ChooseStatistics(in, nil)
		for i, want := range []struct{ figures, notShown int }{{250, 0}, {150, 107}, {0, 250}} {
			if s := got.Sections[i]; len(s.Figures) != want.figures || s.NotShown != want.notShown {
				t.Errorf("section %d: %d figures and %d not shown, want %d and %d", i, len(s.Figures), s.NotShown, want.figures, want.notShown)
			}
		}
		if last := got.Sections[1].Figures[149]; last != figure("f149", 149) {
			t.Errorf("the last figure kept is %+v, want the first 150 in order", last)
		}
		if got.SectionsLeftOut != 0 || in.Sections[1].NotShown != 7 || len(in.Sections[2].Figures) != 250 {
			t.Errorf("%d sections left out, or what was given was changed", got.SectionsLeftOut)
		}
	})
	t.Run("the_bound_on_sections", func(t *testing.T) {
		if MaxStatisticsSections != 40 || MaxNamedSections != 20 {
			t.Errorf("the bounds are %d sections and %d names, want 40 and 20", MaxStatisticsSections, MaxNamedSections)
		}
		if got := ChooseStatistics(many(40, 1), nil); len(got.Sections) != 40 || got.SectionsLeftOut != 0 {
			t.Errorf("40 sections: %d kept and %d left out", len(got.Sections), got.SectionsLeftOut)
		}
		if got := ChooseStatistics(many(43, 1), nil); len(got.Sections) != 40 || got.SectionsLeftOut != 3 || got.Sections[39].Name != "S039" {
			t.Errorf("43 sections: %d kept and %d left out, want the first 40 and 3", len(got.Sections), got.SectionsLeftOut)
		}
	})
	t.Run("a_named_section_shows_what_was_left_out", func(t *testing.T) {
		in := many(42, 15) // a full answer runs out of figures and of sections
		full := ChooseStatistics(in, nil)
		if full.Sections[39].NotShown != 15 || full.SectionsLeftOut != 2 {
			t.Fatalf("the full answer leaves out too little: %d and %d", full.Sections[39].NotShown, full.SectionsLeftOut)
		}
		for _, name := range []string{"s039", "s041"} {
			got := ChooseStatistics(in, []string{name})
			if len(got.Sections) != 1 || !strings.EqualFold(got.Sections[0].Name, name) || len(got.Sections[0].Figures) != 15 ||
				got.Sections[0].NotShown != 0 || got.SectionsLeftOut != 0 {
				t.Errorf("%s: %+v, want the section whole", name, got)
			}
		}
	})
}
