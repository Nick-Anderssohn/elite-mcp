package statetools

import (
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// TestLegalStateTextsNameEveryWord checks that the descriptions of
// commander_status and ship_cargo hold the one value about the legal state;
// that the value and the schema text of legal_state in both tools name every
// word of commander's list; that the value says the words are not explained,
// that one word is written at a time, and what was seen of Allied and of
// Hostile; and that no text of either tool says "such as Clean or Wanted".
func TestLegalStateTextsNameEveryWord(t *testing.T) {
	for _, w := range []string{
		"legal_state is the game's own word", "passed on unchanged",
		"the server knows the words", "neither says what they mean", "the server explains none of them",
		"the game writes one word at a time", "a passing one such as speeding takes the place of the word before it",
		"what has been seen, not a rule",
		"written allied while the player was in systems their own powerplay power controls",
		"hostile while the player was in a system another powerplay power controls",
		"no sign in the journal that the player was wanted there",
		"the legal state is known only while the game runs",
	} {
		if !strings.Contains(strings.ToLower(legalStateSentences), w) {
			t.Errorf("the value about the legal state does not say %q", w)
		}
	}
	requireEveryWord(t, "the value about the legal state", legalStateSentences)

	tags := map[string]string{}
	for _, c := range []struct {
		name        string
		description string
		output      any
	}{
		{commanderStatusName, commanderStatusDescription, commanderStatusOutput{}},
		{shipCargoName, shipCargoDescription, shipCargoOutput{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if !strings.Contains(c.description, legalStateSentences) {
				t.Error("the description does not hold the one value about the legal state")
			}
			tag := legalStateTag(t, c.output)
			tags[c.name] = tag
			requireEveryWord(t, "the schema text of legal_state", tag)
			for _, w := range []string{"passed on unchanged", "not explained"} {
				if !strings.Contains(tag, w) {
					t.Errorf("the schema text of legal_state does not say %q: %s", w, tag)
				}
			}
			for what, text := range map[string]string{"description": c.description, "schema text": tag} {
				if strings.Contains(strings.ToLower(text), "such as clean or wanted") {
					t.Errorf("the %s still says \"such as Clean or Wanted\"", what)
				}
			}
		})
	}
	if tags[commanderStatusName] != tags[shipCargoName] {
		t.Errorf("the schema texts of legal_state differ:\n%s\n%s", tags[commanderStatusName], tags[shipCargoName])
	}
}

// legalStateTag returns the schema text of an output type's legal_state.
func legalStateTag(t *testing.T, output any) string {
	t.Helper()
	ty := reflect.TypeOf(output)
	for i := range ty.NumField() {
		f := ty.Field(i)
		if name, _, _ := strings.Cut(f.Tag.Get("json"), ","); name == "legal_state" {
			return f.Tag.Get("jsonschema")
		}
	}
	t.Fatalf("%s has no legal_state", ty)
	return ""
}

// requireEveryWord fails the test when text does not name, as a whole word,
// each word of commander's list of legal state words, spelled as it is.
func requireEveryWord(t *testing.T, what, text string) {
	t.Helper()
	for _, w := range commander.AllLegalStateWords() {
		if !regexp.MustCompile(`\b` + regexp.QuoteMeta(w) + `\b`).MatchString(text) {
			t.Errorf("%s does not name %s", what, w)
		}
	}
}

// TestLegalStateTextsSayWhoseList checks that every text that names the legal
// state words says whose list each part is: the value about the legal state
// and the schema text of legal_state in both tools name the nine words in the
// order of commander's list and say that Frontier's journal manual lists the
// first seven and that Allied and Thargoid, the last two, are in the
// community's documentation of the journal. No text of either tool, nor the
// warning about a word not listed, says that the game's documentation lists
// the nine; the warning says the word is not on the server's list.
func TestLegalStateTextsSayWhoseList(t *testing.T) {
	words := commander.AllLegalStateWords()
	if len(words) != 9 || !slices.Equal(words[7:], []string{"Allied", "Thargoid"}) {
		t.Fatalf("commander's list is %q; the texts say its first seven are the manual's and its last two Allied and Thargoid", words)
	}
	named := strings.Join(words[:8], ", ") + " and " + words[8]
	const (
		manual    = "Frontier's journal manual lists the first seven"
		community = "Allied and Thargoid are in the community's documentation of the journal"
	)
	texts := map[string]string{
		"the value about the legal state":           legalStateSentences,
		"commander_status' schema text":             legalStateTag(t, commanderStatusOutput{}),
		"ship_cargo's schema text":                  legalStateTag(t, shipCargoOutput{}),
		"the description of " + commanderStatusName: commanderStatusDescription,
		"the description of " + shipCargoName:       shipCargoDescription,
	}
	for what, text := range texts {
		for _, want := range []string{named, manual, community} {
			if !strings.Contains(text, want) {
				t.Errorf("%s does not say %q: %s", what, want, text)
			}
		}
	}

	warning := warningText(commander.Warning{Kind: commander.WarnLegalStateNotListed})
	if !strings.Contains(warning, "not on the server's list") {
		t.Errorf("the warning about a word not listed does not say it is not on the server's list: %q", warning)
	}
	texts["the warning about a word not listed"] = warning
	for what, text := range texts {
		for _, not := range []string{"the game's documentation", "documentation lists"} {
			if strings.Contains(strings.ToLower(text), not) {
				t.Errorf("%s says %q: %s", what, not, text)
			}
		}
	}
}
