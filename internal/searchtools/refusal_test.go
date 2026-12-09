package searchtools_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// The words every refusal of a list's names shares, written out here so that
// the tests hold them word for word.
const (
	closeMeansText = "A name is close here when it differs only by a final s, writes out an abbreviation, " +
		"is close in spelling, or shares a word with the name typed."
	refusalEndOne = "No search was made. Call again with the name the user meant. " +
		"If none of the names shown is what the user meant, try another name for it, or tell the user that Spansh does not list it."
	refusalEndMany = "No search was made. Call again with the name the user meant in place of each. " +
		"If none of the names shown is what the user meant, try another name for it, or tell the user that Spansh does not list it."
)

// refused is the error search.Service returns for a call whose lists lack
// names.
func refused(names ...*search.UnknownNameError) error {
	return &search.UnknownNamesError{Names: names}
}

// refusalOf calls tool with args on a searcher that answers err, and returns
// the text of the error result, failing the test when the result is not an
// error or the call's one log line is not at info level.
func refusalOf(t *testing.T, tool string, args map[string]any, err error) string {
	t.Helper()
	cs, logs := connect(t, &fakeSearcher{err: err}, fixedNow)
	res := callTool(t, cs, tool, args)
	if !res.IsError {
		t.Fatalf("result is not an error: %s", mcptest.OnlyText(t, res))
	}
	if res.StructuredContent != nil {
		t.Errorf("an error result has structured content: %v", res.StructuredContent)
	}
	recs := logs.ToolCalls(t)
	if len(recs) != 1 || recs[0]["outcome"] != "error" || recs[0]["level"] != "INFO" {
		t.Errorf("log lines = %v, want one error at info level", recs)
	}
	if _, has := recs[0]["error"]; has {
		t.Errorf("the log line holds the refusal's text: %v", recs[0])
	}
	return mcptest.OnlyText(t, res)
}

// madeUpNames returns n names of the given length, each its own, in order.
func madeUpNames(prefix string, n, length int) []string {
	out := make([]string, n)
	for i := range out {
		name := fmt.Sprintf("%s %d ", prefix, i)
		out[i] = name + strings.Repeat("x", max(0, length-len(name)))
	}
	return out
}

func quotedList(names []string) string {
	q := make([]string, len(names))
	for i, n := range names {
		q[i] = fmt.Sprintf("%q", n)
	}
	return strings.Join(q, ", ")
}

// TestRefusalText checks the text of a call refused for names its lists
// lack: each name as typed with its list's word, its closest names, each
// list once and whole, a long list held back, that no search was made and
// what to do, and that the texts of an unknown station and system are as
// before.
func TestRefusalText(t *testing.T) {
	subtypes := []string{"Earth-like world", "Water world", "M (Red dwarf) Star", "MS-type Star"}
	atmospheres := []string{"Ammonia", "Water", "Carbon dioxide"}
	bodyArgs := map[string]any{"reference_system": "Sol", "subtypes": []string{"x"}}

	t.Run("one_name", func(t *testing.T) {
		got := refusalOf(t, findBodies, bodyArgs, refused(&search.UnknownNameError{
			Vocabulary: search.VocabBodySubtype, Name: "Earthlike",
			Suggestions: []string{"Earth-like world", "Water world"}, Listed: subtypes, ListSize: len(subtypes)}))
		want := `No body subtype is named "Earthlike". Its closest names are: "Earth-like world", "Water world". ` + closeMeansText +
			` Every body subtype Spansh lists, 4 names: "Earth-like world", "Water world", "M (Red dwarf) Star", "MS-type Star". ` +
			refusalEndOne
		if got != want {
			t.Errorf("text = %q\nwant   %q", got, want)
		}
	})

	t.Run("none_close", func(t *testing.T) {
		got := refusalOf(t, findBodies, bodyArgs, refused(&search.UnknownNameError{
			Vocabulary: search.VocabBodySubtype, Name: "Qwxzzy", Listed: subtypes, ListSize: len(subtypes)}))
		want := `No body subtype is named "Qwxzzy", and no name Spansh lists is close to it. ` + closeMeansText +
			` Every body subtype Spansh lists, 4 names: "Earth-like world", "Water world", "M (Red dwarf) Star", "MS-type Star". ` +
			refusalEndOne
		if got != want {
			t.Errorf("text = %q\nwant   %q", got, want)
		}
	})

	t.Run("two_names_one_list", func(t *testing.T) {
		got := refusalOf(t, findBodies, bodyArgs, refused(
			&search.UnknownNameError{Vocabulary: search.VocabBodySubtype, Name: "M-type Star",
				Suggestions: []string{"MS-type Star"}, Listed: subtypes, ListSize: len(subtypes)},
			&search.UnknownNameError{Vocabulary: search.VocabBodySubtype, Name: "Earthlike",
				Suggestions: []string{"Earth-like world"}, Listed: subtypes, ListSize: len(subtypes)},
		))
		// Each name with its closest names, the words on what is close
		// once, and the list once, after both names.
		want := `No body subtype is named "M-type Star". Its closest names are: "MS-type Star". ` + closeMeansText +
			` No body subtype is named "Earthlike". Its closest names are: "Earth-like world".` +
			` Every body subtype Spansh lists, 4 names: "Earth-like world", "Water world", "M (Red dwarf) Star", "MS-type Star". ` +
			refusalEndMany
		if got != want {
			t.Errorf("text = %q\nwant   %q", got, want)
		}
	})

	t.Run("two_lists", func(t *testing.T) {
		got := refusalOf(t, findBodies, bodyArgs, refused(
			&search.UnknownNameError{Vocabulary: search.VocabBodySubtype, Name: "Earthlike",
				Suggestions: []string{"Earth-like world"}, Listed: subtypes, ListSize: len(subtypes)},
			&search.UnknownNameError{Vocabulary: search.VocabAtmosphere, Name: "Amonia",
				Suggestions: []string{"Ammonia"}, Listed: atmospheres, ListSize: len(atmospheres)},
		))
		want := `No body subtype is named "Earthlike". Its closest names are: "Earth-like world". ` + closeMeansText +
			` Every body subtype Spansh lists, 4 names: "Earth-like world", "Water world", "M (Red dwarf) Star", "MS-type Star".` +
			` No kind of atmosphere is named "Amonia". Its closest names are: "Ammonia".` +
			` Every kind of atmosphere Spansh lists, 3 names: "Ammonia", "Water", "Carbon dioxide". ` +
			refusalEndMany
		if got != want {
			t.Errorf("text = %q\nwant   %q", got, want)
		}
	})

	heldBack := refused(&search.UnknownNameError{Vocabulary: search.VocabCommodity, Name: "Opals",
		Suggestions: []string{"Void Opal", "Ngadandari Fire Opals"}, ListSize: 411})
	t.Run("held_back", func(t *testing.T) {
		got := refusalOf(t, findCommodityMarkets, marketArgs(map[string]any{"commodity": "Opals"}), heldBack)
		want := `No commodity is named "Opals". Every name Spansh lists that shares a word with it or differs from it only by a final s: ` +
			`"Void Opal", "Ngadandari Fire Opals". Spansh's commodity list holds 411 names, and none of the others shares a word with "Opals". ` +
			refusalEndOne
		if got != want {
			t.Errorf("text = %q\nwant   %q", got, want)
		}
		// A held-back list is never called whole, and the names shown are
		// never called close: they share a word or differ by an s.
		for _, never := range []string{"Every commodity Spansh lists", "whole", "closest", closeMeansText} {
			if strings.Contains(got, never) {
				t.Errorf("text %q holds %q", got, never)
			}
		}
	})

	t.Run("no_search_was_made", func(t *testing.T) {
		for _, c := range []struct {
			name string
			tool string
			args map[string]any
			err  error
		}{
			{"given", findBodies, bodyArgs, refused(&search.UnknownNameError{Vocabulary: search.VocabBodySubtype, Name: "Qwxzzy", Listed: subtypes, ListSize: 4})},
			{"held_back", findCommodityMarkets, marketArgs(map[string]any{"commodity": "Opals"}), heldBack},
			{"bare_name", findBodies, bodyArgs, &search.UnknownNameError{Vocabulary: search.VocabBodySubtype, Name: "Qwxzzy", Listed: subtypes, ListSize: 4}},
		} {
			t.Run(c.name, func(t *testing.T) {
				got := refusalOf(t, c.tool, c.args, c.err)
				for _, want := range []string{
					"No search was made.",
					"Call again with the name the user meant",
					"If none of the names shown is what the user meant, try another name for it, or tell the user that Spansh does not list it.",
				} {
					if !strings.Contains(got, want) {
						t.Errorf("text %q does not say %q", got, want)
					}
				}
			})
		}
	})

	t.Run("never_says_which_was_meant", func(t *testing.T) {
		// "Frame Shift Drive" is offered first for FSD and is not spelled
		// like it; "MS-type Star" is offered first for M-type Star and is
		// not what it means.
		modules := []string{"Frame Shift Drive", "Frame Shift Drive (SCO)", "Guardian FSD Booster"}
		for _, c := range []struct {
			name string
			tool string
			args map[string]any
			err  error
		}{
			{"fsd", findShipsAndModules, map[string]any{"reference_system": "Sol", "modules": []any{map[string]any{"name": "FSD"}}},
				refused(&search.UnknownNameError{Vocabulary: search.VocabModule, Name: "FSD",
					Suggestions: []string{"Frame Shift Drive", "Guardian FSD Booster"}, Listed: modules, ListSize: len(modules)})},
			{"m_type_star", findBodies, bodyArgs,
				refused(&search.UnknownNameError{Vocabulary: search.VocabBodySubtype, Name: "M-type Star",
					Suggestions: []string{"MS-type Star"}, Listed: subtypes, ListSize: len(subtypes)})},
			{"held_back", findCommodityMarkets, marketArgs(map[string]any{"commodity": "Opals"}), heldBack},
		} {
			t.Run(c.name, func(t *testing.T) {
				got := strings.ToLower(refusalOf(t, c.tool, c.args, c.err))
				for _, never := range []string{
					"did you mean", "probably", "likely", "the user meant \"", "meant one of", "is the name the user meant", "the user means",
					"spelled like", "spelt like", "similar spelling", "spelled similarly", "similar names", "sounds like",
					"is short for", "stands for", "abbreviation of",
				} {
					if strings.Contains(got, never) {
						t.Errorf("text %q holds %q", got, never)
					}
				}
			})
		}
	})

	t.Run("a_station_as_today", func(t *testing.T) {
		got := refusalOf(t, findStations, map[string]any{"reference_system": "Sol", "station_name": "Jameson Memorail"},
			&search.UnknownNameError{Vocabulary: search.VocabStation, Name: "Jameson Memorail",
				Suggestions: []string{"Jameson Memorial", "Example Memorial"}})
		want := `No station is named "Jameson Memorail". The closest names Spansh lists are: "Jameson Memorial", "Example Memorial". ` +
			`If one of them is what the user meant, call again with that name; otherwise check the name with the user.`
		if got != want {
			t.Errorf("text = %q\nwant   %q", got, want)
		}
		got = refusalOf(t, findStations, map[string]any{"reference_system": "Sol", "station_name": "Qwxzzy"},
			&search.UnknownNameError{Vocabulary: search.VocabStation, Name: "Qwxzzy"})
		want = `No station is named "Qwxzzy", and Spansh lists no similar names. Check the name with the user and call again.`
		if got != want {
			t.Errorf("text = %q\nwant   %q", got, want)
		}
	})

	t.Run("a_system_as_today", func(t *testing.T) {
		got := refusalOf(t, findBodies, bodyArgs, &search.UnknownSystemError{Field: "ReferenceSystem", Name: "Sool",
			Candidates: []string{"Sol", "Solati", "Sollaro", "Solong", "Solarya", "Solocates"}})
		want := `No system is named exactly "Sool". Spansh offered these names instead: "Sol", "Solati", "Sollaro", "Solong", "Solarya". ` +
			`If one of them is the system the user meant, call again with it as reference_system; otherwise check the spelling with the user.`
		if got != want {
			t.Errorf("text = %q\nwant   %q", got, want)
		}
		got = refusalOf(t, findBodies, bodyArgs, &search.UnknownSystemError{Field: "ReferenceSystem", Name: "Qwxzzy"})
		want = `No system is named exactly "Qwxzzy", and Spansh offered no similar names. ` +
			`Check the spelling of reference_system with the user and call again.`
		if got != want {
			t.Errorf("text = %q\nwant   %q", got, want)
		}
	})
}

// TestARefusalFitsTheBudget checks that a refusal stays within the result
// budget: it gives each list whole while it fits, leaves out whole a list
// that would take it past and says so with the list's count, and always
// gives the closest names.
func TestARefusalFitsTheBudget(t *testing.T) {
	// The longest names in the game are under 40 characters.
	const nameLen = 40

	t.Run("fits_whole", func(t *testing.T) {
		// The largest refusal of one list is the commodity list's, 411
		// names, for a name that shares no word with any.
		commodities := madeUpNames("Commodity", 411, nameLen)
		got := refusalOf(t, findCommodityMarkets, marketArgs(map[string]any{"commodity": "Qwxzzy"}),
			refused(&search.UnknownNameError{Vocabulary: search.VocabCommodity, Name: "Qwxzzy", Listed: commodities, ListSize: 411}))
		t.Logf("a refusal with the commodity list: %d characters of a budget of %d", len(got), toolkit.ResultBudgetChars)
		if len(got) > toolkit.ResultBudgetChars {
			t.Errorf("refusal is %d characters, over the budget of %d", len(got), toolkit.ResultBudgetChars)
		}
		if want := "Every commodity Spansh lists, 411 names: " + quotedList(commodities) + "."; !strings.Contains(got, want) {
			t.Errorf("the commodity list is not given whole: %.300q", got)
		}

		// The five lists of find_bodies at once, at the sizes Spansh lists.
		lists := []struct {
			vocab search.OpenVocabulary
			n     int
		}{
			{search.VocabMaterial, 25}, {search.VocabRingHotspot, 30}, {search.VocabBodySubtype, 61},
			{search.VocabVolcanism, 22}, {search.VocabAtmosphere, 78},
		}
		var names []*search.UnknownNameError
		for _, l := range lists {
			listed := madeUpNames(string(l.vocab), l.n, nameLen)
			names = append(names, &search.UnknownNameError{Vocabulary: l.vocab, Name: "Qwxzzy",
				Suggestions: listed[:search.MaxSuggestions], Listed: listed, ListSize: l.n})
		}
		got = refusalOf(t, findBodies, map[string]any{"reference_system": "Sol", "subtypes": []string{"x"}}, refused(names...))
		t.Logf("a refusal with the five lists of find_bodies: %d characters of a budget of %d", len(got), toolkit.ResultBudgetChars)
		if len(got) > toolkit.ResultBudgetChars {
			t.Errorf("refusal is %d characters, over the budget of %d", len(got), toolkit.ResultBudgetChars)
		}
		for _, n := range names {
			if want := fmt.Sprintf("Every %s Spansh lists, %d names: %s.", n.Vocabulary, n.ListSize, quotedList(n.Listed)); !strings.Contains(got, want) {
				t.Errorf("the %s list is not given whole", n.Vocabulary)
			}
		}
		if strings.Contains(got, "too many to show") {
			t.Errorf("a list that fits is left out: %.300q", got)
		}
	})

	// A list too long for the budget alone, and a short list after it.
	huge := madeUpNames("Atmosphere", 2000, nameLen)
	short := []string{"Earth-like world", "Water world"}
	tooLong := refused(
		&search.UnknownNameError{Vocabulary: search.VocabAtmosphere, Name: "Amonia",
			Suggestions: []string{huge[3], huge[1]}, Listed: huge, ListSize: len(huge)},
		&search.UnknownNameError{Vocabulary: search.VocabBodySubtype, Name: "Earthlike",
			Suggestions: []string{"Earth-like world"}, Listed: short, ListSize: len(short)},
	)
	args := map[string]any{"reference_system": "Sol", "subtypes": []string{"x"}}

	t.Run("one_list_left_out", func(t *testing.T) {
		got := refusalOf(t, findBodies, args, tooLong)
		if len(got) > toolkit.ResultBudgetChars {
			t.Errorf("refusal is %d characters, over the budget of %d", len(got), toolkit.ResultBudgetChars)
		}
		if want := "Spansh's kind of atmosphere list holds 2000 names, too many to show here."; !strings.Contains(got, want) {
			t.Errorf("text %.300q does not say %q", got, want)
		}
		// Left out whole: no name of it is shown but the closest names.
		if strings.Contains(got, "Every kind of atmosphere Spansh lists") || strings.Contains(got, fmt.Sprintf("%q", huge[0])) {
			t.Errorf("text shows some of a list it leaves out: %.300q", got)
		}
		// The short list after it still fits, and is given whole.
		if want := `Every body subtype Spansh lists, 2 names: "Earth-like world", "Water world".`; !strings.Contains(got, want) {
			t.Errorf("text %.300q does not give the list that fits: %q", got, want)
		}
	})

	t.Run("closest_names_stay", func(t *testing.T) {
		got := refusalOf(t, findBodies, args, tooLong)
		for _, want := range []string{
			fmt.Sprintf(`No kind of atmosphere is named "Amonia". Its closest names are: %q, %q.`, huge[3], huge[1]),
			`No body subtype is named "Earthlike". Its closest names are: "Earth-like world".`,
			refusalEndMany,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("text %.300q does not say %q", got, want)
			}
		}
	})
}
