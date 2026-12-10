package searchtools_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// valueMissing returns the error of a string Spansh's list no longer holds,
// as the adapter gives it, wrapped as a search would wrap it.
func valueMissing(list, missing, value, detail string) error {
	return fmt.Errorf("searching: %w", &search.SourceValueMissingError{
		SourceContractError: search.SourceContractError{Source: "spansh", Detail: detail},
		List:                list, Missing: missing, Value: value,
	})
}

// TestValueMissingText checks the text the model reads when a string the
// search needs is not in Spansh's list any more: with the argument's value
// that stands for it, with none, and on a search from the player's system,
// whose log holds the list and the string and nothing of the detail. The
// text is not the one of any other contract error, and says nothing of an
// answer, since no search was made.
func TestValueMissingText(t *testing.T) {
	const (
		withValue = `The value "record_cleaner" stands for "UnderworldContact", which Spansh's services list no longer holds: ` +
			`Spansh has probably renamed it. No search was made. ` +
			`This server must be updated before it can search for "record_cleaner" again; tell the user. ` +
			`The other values are not affected: a search that leaves "record_cleaner" out can still be made.`
		withoutValue = `This search needs "Drake-Class Carrier" from Spansh's type list, which no longer holds it: ` +
			`Spansh has probably renamed it. No search was made. ` +
			`This server checks "Drake-Class Carrier" on every search of this kind, whatever values the call gives, ` +
			`so no such search can be made until the server is updated; tell the user. ` +
			`Do not call again with other values: each such call fails the same way.`
		classValue = `The value "5" is no longer in Spansh's modules class list: Spansh has probably renamed it. No search was made. ` +
			`This server must be updated before it can search for "5" again; tell the user. ` +
			`The other values are not affected: a search that leaves "5" out can still be made.`
	)
	for _, c := range []struct {
		name    string
		err     error
		want    string
		wantLog string
	}{
		{"with_value", valueMissing("services", "UnderworldContact", "record_cleaner", `"UnderworldContact" is not in Spansh's services list`),
			withValue, `spansh broke its contract: "UnderworldContact" is not in Spansh's services list`},
		{"without_value", valueMissing("type", "Drake-Class Carrier", "", `"Drake-Class Carrier" is not in Spansh's type list`),
			withoutValue, `spansh broke its contract: "Drake-Class Carrier" is not in Spansh's type list`},
		{"class_value", valueMissing("modules class", "5", "5", `"5" is not in Spansh's modules class list`),
			classValue, `spansh broke its contract: "5" is not in Spansh's modules class list`},
	} {
		t.Run(c.name, func(t *testing.T) {
			cs, logs := connect(t, &fakeSearcher{err: c.err}, fixedNow)
			text := errorResultText(t, callTool(t, cs, findStations, map[string]any{"reference_system": "Sol"}))
			if text != c.want {
				t.Errorf("\n got: %s\nwant: %s", text, c.want)
			}
			if strings.Contains(text, "returned") {
				t.Errorf("the text says Spansh returned something: %s", text)
			}
			calls := logs.ToolCalls(t)
			if len(calls) != 1 {
				t.Fatalf("%d tool call log lines, want 1", len(calls))
			}
			if calls[0]["level"] != "WARN" || calls[0]["error"] != c.wantLog {
				t.Errorf("log line level, error = %v, %v; want WARN, %q", calls[0]["level"], calls[0]["error"], c.wantLog)
			}
		})
	}
	t.Run("from_the_players_system", func(t *testing.T) {
		// The detail is the adapter's prose; one that named the system must
		// not reach the log.
		err := valueMissing("services", "UnderworldContact", "record_cleaner", "near "+playerHome)
		for _, name := range searchTools {
			f := answering(playerHome)
			f.err = err
			cs, logs := connectWithPlayer(t, f, fixedNow, atHome().system)
			text := errorResultText(t, callTool(t, cs, name, argsFor(name, nil)))
			if text != withValue {
				t.Errorf("%s:\n got: %s\nwant: %s", name, text, withValue)
			}
			calls := logs.ToolCalls(t)
			if len(calls) != 1 {
				t.Fatalf("%s: %d tool call log lines, want 1", name, len(calls))
			}
			detail, _ := calls[0]["error"].(string)
			if calls[0]["level"] != "WARN" || !strings.Contains(detail, `services list no longer holds "UnderworldContact"`) {
				t.Errorf("%s: the log line does not say which value is missing: %v", name, calls[0])
			}
			if strings.Contains(logs.String(), playerHome) {
				t.Errorf("%s: the log holds the player's system: %s", name, logs.String())
			}
		}
	})
}
