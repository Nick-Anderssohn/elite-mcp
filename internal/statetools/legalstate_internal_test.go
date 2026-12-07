package statetools

import (
	"reflect"
	"regexp"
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
		"the game's documentation lists", "does not say what they mean", "the server explains none of them",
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
