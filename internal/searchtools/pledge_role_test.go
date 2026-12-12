package searchtools_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/searchtools"
)

// The tests of a find_systems call by Powerplay role: its Power, and, when
// the call names none, the Power the player is pledged to, which the
// function handed to Register gives. Every Power here is made up.

// pledgedPowerName is the made-up Power the fake player is pledged to.
const pledgedPowerName = "Made Up Power"

// pledgeAsOf is when the fake journal last said anything of the pledge.
var pledgeAsOf = fixedNow.Add(-3 * time.Hour)

// fakePledge is a PlayerPledge that counts its calls and gives power, or
// err.
type fakePledge struct {
	mu    sync.Mutex
	calls int
	power searchtools.PledgedPower
	err   error
}

func (p *fakePledge) get(context.Context) (searchtools.PledgedPower, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	return p.power, p.err
}

func (p *fakePledge) callCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls
}

// pledged returns a player pledged to pledgedPowerName.
func pledged() *fakePledge {
	return &fakePledge{power: searchtools.PledgedPower{Name: pledgedPowerName, AsOf: pledgeAsOf}}
}

// rolePage returns a page from Sol whose rows are marked for power, as
// search.Service marks them: one row the Power controls and one another
// Power controls. An empty power gives a page with no role, as for a call
// with none.
func rolePage(power string) search.SystemPage {
	p := emptySystemPage()
	p.Systems = []search.SystemInfo{
		{ID: 1, Name: "Test System", DistanceLY: 4, ControllingPower: power, PowerState: search.PowerStateFortified,
			Powers: []string{power}, UpdatedAt: fixedNow},
		{ID: 2, Name: "Test System 2", DistanceLY: 6, ControllingPower: "Another Made Up Power", PowerState: search.PowerStateExploited,
			Powers: []string{"Another Made Up Power"}, UpdatedAt: fixedNow},
	}
	p.Total = 2
	if power != "" {
		p.RolePower = power
		p.Systems[0].PledgeRole = search.RoleReinforcement
		p.Systems[1].PledgeRole = search.RoleUndermining
	}
	return p
}

// pledgeAnswerProps are the two properties an answer whose Power came from
// the journal holds, and no other does.
var pledgeAnswerProps = []string{"role_power_is_pledged_power", "pledge_as_of"}

// TestPledgeRoleFromTheJournal checks that a role search that names no
// Power searches for the pledged Power, and its answer says so; that a
// search that names its Power, or asks for no role, never asks for the
// pledged Power, and its answer says nothing of the journal; and that a
// name blank once trimmed is no name.
func TestPledgeRoleFromTheJournal(t *testing.T) {
	t.Run("power_from_the_journal", func(t *testing.T) {
		for _, role := range search.AllPledgeRoles() {
			for _, blank := range []any{nil, "", "   "} {
				f := &fakeSearcher{systemPage: rolePage(pledgedPowerName)}
				pledge := pledged()
				cs, _ := connectWithJournal(t, f, fixedNow, nil, pledge.get)
				args := map[string]any{"reference_system": "Sol", "pledge_role": string(role)}
				if blank != nil {
					args["role_power"] = blank
				}
				mcptest.Answer(t, callTool(t, cs, findSystems, args))
				q := f.lastSystemQuery(t)
				if q.RolePower != pledgedPowerName || q.PledgeRole != role {
					t.Errorf("%s, role_power %q: the query asks for %q of %q, want %q of the pledged Power", role, blank, q.PledgeRole, q.RolePower, role)
				}
				if n := pledge.callCount(); n != 1 {
					t.Errorf("%s, role_power %q: the pledged Power was asked for %d times, want once", role, blank, n)
				}
			}
		}
	})
	t.Run("answer_says_so", func(t *testing.T) {
		cs, _ := connectWithJournal(t, &fakeSearcher{systemPage: rolePage(pledgedPowerName)}, fixedNow, nil, pledged().get)
		_, got := mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol", "pledge_role": "reinforcement"}))
		for key, want := range map[string]any{
			"role_power":                  pledgedPowerName,
			"role_power_is_pledged_power": true,
			"pledge_as_of":                pledgeAsOf.UTC().Format(time.RFC3339),
		} {
			if got[key] != want {
				t.Errorf("%s = %v, want %v", key, got[key], want)
			}
		}
		rows, _ := got["systems"].([]any)
		if len(rows) != 2 {
			t.Fatalf("the answer has %d rows, want 2", len(rows))
		}
		for i, want := range []string{"reinforcement", "undermining"} {
			if r := rows[i].(map[string]any); r["pledge_role"] != want {
				t.Errorf("row %d's pledge_role = %v, want %s", i, r["pledge_role"], want)
			}
		}
		// The system was named, so nothing says it is the player's.
		if _, ok := got["reference_is_player_location"]; ok {
			t.Errorf("the answer says its named system is the player's: %v", got)
		}
	})
	t.Run("named_power_never_asks", func(t *testing.T) {
		for _, args := range []map[string]any{
			{"pledge_role": "undermining", "role_power": "made up power"},
			{"role_power": "made up power"},
		} {
			args["reference_system"] = "Sol"
			f := &fakeSearcher{systemPage: rolePage(pledgedPowerName)}
			pledge := pledged()
			cs, _ := connectWithJournal(t, f, fixedNow, nil, pledge.get)
			_, got := mcptest.Answer(t, callTool(t, cs, findSystems, args))
			if n := pledge.callCount(); n != 0 {
				t.Errorf("%v: the pledged Power was asked for %d times, want never", args, n)
			}
			if q := f.lastSystemQuery(t); q.RolePower != "made up power" {
				t.Errorf("%v: RolePower = %q, want the name as typed", args, q.RolePower)
			}
			if got["role_power"] != pledgedPowerName {
				t.Errorf("%v: role_power = %v, want the source's spelling %q", args, got["role_power"], pledgedPowerName)
			}
			for _, key := range pledgeAnswerProps {
				if v, ok := got[key]; ok {
					t.Errorf("%v: the answer of a named Power holds %s = %v", args, key, v)
				}
			}
		}
	})
	t.Run("no_role_never_asks", func(t *testing.T) {
		for _, pledge := range []*fakePledge{pledged(), nil} {
			f := &fakeSearcher{systemPage: rolePage("")}
			var get searchtools.PlayerPledge
			if pledge != nil {
				get = pledge.get
			}
			// With no function, the call works as it always did: it needs
			// no journal folder.
			cs, _ := connectWithJournal(t, f, fixedNow, nil, get)
			_, got := mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol", "power_state": []string{"fortified"}}))
			if pledge != nil && pledge.callCount() != 0 {
				t.Errorf("the pledged Power was asked for %d times, want never", pledge.callCount())
			}
			if q := f.lastSystemQuery(t); q.RolePower != "" || q.PledgeRole != "" {
				t.Errorf("a call with no role asks for %q of %q", q.PledgeRole, q.RolePower)
			}
			for _, key := range append([]string{"role_power"}, pledgeAnswerProps...) {
				if v, ok := got[key]; ok {
					t.Errorf("the answer of a call with no role holds %s = %v", key, v)
				}
			}
			for _, r := range got["systems"].([]any) {
				if v, ok := r.(map[string]any)["pledge_role"]; ok {
					t.Errorf("a row of a call with no role holds pledge_role %v", v)
				}
			}
		}
	})
}

// noPledgeCases are the reasons the pledged Power cannot be given, each with
// the words of its why.
var noPledgeCases = []struct {
	name   string
	pledge searchtools.PlayerPledge // nil: no function given
	why    string
}{
	{"no_function", nil, "this server was started with no way to read the player's pledge."},
	{"no_journal_folder", failingPledge(&searchtools.NoPledgedPowerError{
		Reason: searchtools.NoPledgeJournalFolder, Cause: fmt.Errorf("open %s: the folder is missing", aPath),
	}), "the server could not use a journal folder to read the player's pledge from. The journal folder is set with --" + journalDirFlag + " when the server starts."},
	{"not_pledged", failingPledge(&searchtools.NoPledgedPowerError{Reason: searchtools.NotPledged}),
		"the game's journal files do not show the player pledged to a Power."},
	{"power_not_known", failingPledge(&searchtools.NoPledgedPowerError{Reason: searchtools.PledgedPowerNotKnown}),
		"the game's journal files do not say which Power the player is pledged to."},
	{"could_not_be_read", failingPledge(&searchtools.NoPledgedPowerError{
		Reason: searchtools.PledgeCouldNotBeRead, Cause: context.DeadlineExceeded,
	}), "the player's pledge could not be read just now."},
}

// failingPledge returns a PlayerPledge that always fails with err.
func failingPledge(err error) searchtools.PlayerPledge {
	return func(context.Context) (searchtools.PledgedPower, error) {
		return searchtools.PledgedPower{}, err
	}
}

// noPledgeTextOf is the text of a role search with no Power named when the
// pledged Power cannot be given, for why.
func noPledgeTextOf(why string) string {
	return "No role_power was named, and the server cannot supply the Power the player is pledged to: " + why +
		" Ask the user which Power to search for, and call again with it as role_power."
}

// TestNoPledgedPowerWording checks the text of each reason the pledged Power
// cannot be given, word for word: the folder's names the flag and never a
// path; an error that is not a NoPledgedPowerError is one that could not be
// read; and a blank name is a Power that is not known, never "not pledged".
// TestRefusedRoleReadsNoJournal checks that a call whose role the domain
// refuses, on the call's own arguments, is refused in the domain's words
// before the player's system or the pledged Power is asked for, whether or
// not the call names its system and its Power; and that the stand-ins the
// arguments are checked with reach no search, no text and no log line.
func TestRefusedRoleReadsNoJournal(t *testing.T) {
	notWithRole := func(arg, value string) string {
		return fmt.Sprintf("The argument %s has the value %q, which cannot be given together with the pledge_role asked for. "+
			"Leave one of the two out and call again.", arg, value)
	}
	cases := []struct {
		name string
		args map[string]any
		want string
	}{
		{"acquisition_with_a_power_state", map[string]any{"pledge_role": "acquisition", "power_state": []string{"exploited"}},
			notWithRole("power_state", "exploited")},
		{"acquisition_with_powers", map[string]any{"pledge_role": "acquisition", "powers": []string{"Another Made Up Power"}},
			notWithRole("powers", "Another Made Up Power")},
		{"a_role_with_a_controlling_power", map[string]any{"pledge_role": "undermining", "controlling_power": []string{"Another Made Up Power"}},
			notWithRole("controlling_power", "Another Made Up Power")},
		{"reinforcement_with_the_unoccupied_state", map[string]any{"pledge_role": "reinforcement", "power_state": []string{"unoccupied"}},
			notWithRole("power_state", "unoccupied")},
		// A rule of the domain that is not of the role: three factions named
		// where two may be.
		{"too_many_factions", map[string]any{"pledge_role": "reinforcement",
			"factions_present": []string{"Made Up Faction A", "Made Up Faction B"}, "controlling_faction": "Made Up Faction C"}, ""},
	}
	for _, c := range cases {
		for label, named := range map[string]map[string]any{
			"naming_neither":    nil,
			"naming_the_system": {"reference_system": "Sol"},
			"naming_the_power":  {"role_power": "A Made Up Power"},
			"naming_both":       {"reference_system": "Sol", "role_power": "A Made Up Power"},
		} {
			t.Run(c.name+"/"+label, func(t *testing.T) {
				args := maps.Clone(c.args)
				maps.Copy(args, named)
				fake, player, pledge := &fakeSearcher{systemPage: rolePage(pledgedPowerName)}, atHome(), pledged()
				cs, logs := connectWithJournal(t, fake, fixedNow, player.system, pledge.get)
				res := callTool(t, cs, findSystems, args)
				if !res.IsError {
					t.Fatalf("the call was answered, want it refused")
				}
				text := errorResultText(t, res)
				if c.want != "" && text != c.want {
					t.Errorf("refusal = %q\nwant      %q", text, c.want)
				}
				if n, m := player.callCount(), pledge.callCount(); n != 0 || m != 0 {
					t.Errorf("the player's system was asked for %d times and the pledged Power %d times, want never", n, m)
				}
				if starts := fake.startsOf(); len(starts) != 0 {
					t.Errorf("the searcher was asked %v, want nothing", starts)
				}
				if strings.Contains(text, "stand-in") || strings.Contains(logs.String(), "stand-in") {
					t.Errorf("the stand-in reached a text or the log: %q, %s", text, logs.String())
				}
			})
		}
	}

	// A call the domain does not refuse goes on to read what it left to the
	// journal, and the search is given what the journal gave, never a
	// stand-in.
	t.Run("a_valid_call_reads_the_journal", func(t *testing.T) {
		fake, player, pledge := &fakeSearcher{systemPage: rolePage(pledgedPowerName)}, atHome(), pledged()
		cs, _ := connectWithJournal(t, fake, fixedNow, player.system, pledge.get)
		mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{"pledge_role": "reinforcement"}))
		if n, m := player.callCount(), pledge.callCount(); n != 1 || m != 1 {
			t.Errorf("the player's system was asked for %d times and the pledged Power %d times, want once each", n, m)
		}
		q := fake.lastSystemQuery(t)
		if q.ReferenceSystem != playerHome || q.RolePower != pledgedPowerName {
			t.Errorf("the search started from %q for %q, want the journal's %q and %q", q.ReferenceSystem, q.RolePower, playerHome, pledgedPowerName)
		}
	})
}

func TestNoPledgedPowerWording(t *testing.T) {
	for _, c := range noPledgeCases {
		t.Run(c.name, func(t *testing.T) {
			cs, _ := connectWithJournal(t, &fakeSearcher{systemPage: rolePage(pledgedPowerName)}, fixedNow, nil, c.pledge)
			text := errorResultText(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol", "pledge_role": "acquisition"}))
			if want := noPledgeTextOf(c.why); text != want {
				t.Errorf("\n got: %s\nwant: %s", text, want)
			}
			for _, unwanted := range []string{aPath, "not found", "missing"} {
				if strings.Contains(text, unwanted) {
					t.Errorf("the text says %q: %s", unwanted, text)
				}
			}
		})
	}
	t.Run("any_other_error", func(t *testing.T) {
		cs, _ := connectWithJournal(t, &fakeSearcher{}, fixedNow, nil, failingPledge(errors.New("some failure")))
		text := errorResultText(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol", "pledge_role": "undermining"}))
		if want := noPledgeTextOf("the player's pledge could not be read just now."); text != want {
			t.Errorf("an error that is not a NoPledgedPowerError is not worded as one that could not be read: %s", text)
		}
	})
	t.Run("a_blank_name", func(t *testing.T) {
		blank := &fakePledge{power: searchtools.PledgedPower{Name: "  ", AsOf: pledgeAsOf}}
		cs, _ := connectWithJournal(t, &fakeSearcher{}, fixedNow, nil, blank.get)
		text := errorResultText(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol", "pledge_role": "undermining"}))
		if want := noPledgeTextOf("the game's journal files do not say which Power the player is pledged to."); text != want {
			t.Errorf("a blank name is not worded as a Power that is not known: %s", text)
		}
	})
}

// TestNoSearchRunsWithoutAPledgedPower checks that when the pledged Power
// cannot be given, find_systems does not search, and the call is logged as
// an error with nothing of the folder's path.
func TestNoSearchRunsWithoutAPledgedPower(t *testing.T) {
	for _, c := range noPledgeCases {
		t.Run(c.name, func(t *testing.T) {
			f := &fakeSearcher{systemPage: rolePage(pledgedPowerName)}
			cs, logs := connectWithJournal(t, f, fixedNow, atHome().system, c.pledge)
			errorResultText(t, callTool(t, cs, findSystems, map[string]any{"pledge_role": "reinforcement"}))
			if got := f.startsOf(); len(got) != 0 {
				t.Errorf("the searcher was asked %q, want nothing", got)
			}
			calls := logs.ToolCalls(t)
			if len(calls) != 1 || calls[0]["outcome"] != "error" {
				t.Errorf("tool call log lines = %v, want one error", calls)
			}
			if strings.Contains(logs.String(), aPath) {
				t.Errorf("the log names the folder's path: %s", logs.String())
			}
		})
	}
}

// journalPowerRefused is the refusal of the pledged Power, as search.Service
// gives it for a Power its list lacks.
func journalPowerRefused() *search.UnknownNameError {
	return &search.UnknownNameError{Vocabulary: search.VocabPower, Name: pledgedPowerName,
		Suggestions: []string{"Aisling Duval"}, Listed: []string{"A. Lavigny-Duval", "Aisling Duval"}, ListSize: 2}
}

// journalPowerSentence is the first sentence of the text of a pledged Power
// the source does not list.
const journalPowerSentence = `No role_power was named, so the role was to be worked out for "Made Up Power", ` +
	`the Power the game's journal says the player is pledged to; Spansh lists no Power of that name.`

// TestJournalPowerUnknownToSpansh checks the text of a pledged Power the
// source does not list: it says where the name came from, gives the source's
// Powers as a refusal lists them, says no search was made, asks for a Power
// to be named and blames no argument; and a name the call typed that a list
// lacks too keeps its ordinary words beside it.
func TestJournalPowerUnknownToSpansh(t *testing.T) {
	ask := func(t *testing.T, err error, extra map[string]any) string {
		t.Helper()
		args := map[string]any{"reference_system": "Sol", "pledge_role": "reinforcement"}
		for k, v := range extra {
			args[k] = v
		}
		cs, logs := connectWithJournal(t, &fakeSearcher{err: err}, fixedNow, nil, pledged().get)
		text := errorResultText(t, callTool(t, cs, findSystems, args))
		if strings.Contains(logs.String(), pledgedPowerName) {
			t.Errorf("the log names the pledged Power: %s", logs.String())
		}
		return text
	}
	t.Run("alone", func(t *testing.T) {
		want := journalPowerSentence + ` Every Power Spansh lists, 2 names: "A. Lavigny-Duval", "Aisling Duval". ` +
			`No search was made. Ask the user which Power to search for, and call again with it as role_power.`
		for _, err := range []error{refused(journalPowerRefused()), journalPowerRefused()} {
			text := ask(t, err, nil)
			if text != want {
				t.Errorf("\n got: %s\nwant: %s", text, want)
			}
			for _, unwanted := range []string{"spelling", "the user meant", "The argument", "has the value", "closest"} {
				if strings.Contains(text, unwanted) {
					t.Errorf("the text says %q, blaming an argument the model did not type: %s", unwanted, text)
				}
			}
		}
	})
	t.Run("a_list_held_back", func(t *testing.T) {
		// Were search to hold the list of Powers back, the text gives the
		// names it offers in the words of any held-back list, and never
		// calls them the closest names or the whole list.
		held := &search.UnknownNameError{Vocabulary: search.VocabPower, Name: pledgedPowerName,
			Suggestions: []string{"Made Up Powers"}, ListSize: 300}
		want := journalPowerSentence +
			` Every name Spansh lists that shares a word with it or differs from it only by a final s: "Made Up Powers". ` +
			`Spansh's Power list holds 300 names, and none of the others shares a word with "Made Up Power". ` +
			`No search was made. Ask the user which Power to search for, and call again with it as role_power.`
		for _, err := range []error{refused(held), held} {
			if text := ask(t, err, nil); text != want {
				t.Errorf("\n got: %s\nwant: %s", text, want)
			}
		}
	})
	t.Run("beside_a_typed_name", func(t *testing.T) {
		boon := &search.UnknownNameError{Vocabulary: search.VocabFactionState, Name: "Boon", Suggestions: []string{"Boom"},
			Listed: []string{"Boom", "Bust"}, ListSize: 2}
		text := ask(t, refused(boon, journalPowerRefused()), map[string]any{"faction_states": []string{"Boon"}})
		want := journalPowerSentence + ` Every Power Spansh lists, 2 names: "A. Lavigny-Duval", "Aisling Duval". ` +
			`No faction state is named "Boon". Its closest names are: "Boom". ` + closeMeansText +
			` Every faction state Spansh lists, 2 names: "Boom", "Bust". ` + refusalEndOne +
			` Ask the user which Power to search for, and call again with it as role_power.`
		if text != want {
			t.Errorf("\n got: %s\nwant: %s", text, want)
		}

		// A typed Power of powers the list lacks: the list of Powers is
		// given once, in the typed name's words.
		typed := &search.UnknownNameError{Vocabulary: search.VocabPower, Name: "Made Up Powr", Suggestions: []string{"Aisling Duval"},
			Listed: []string{"A. Lavigny-Duval", "Aisling Duval"}, ListSize: 2}
		text = ask(t, refused(journalPowerRefused(), typed), map[string]any{"powers": []string{"Made Up Powr"}})
		if n := strings.Count(text, `"A. Lavigny-Duval", "Aisling Duval"`); n != 1 {
			t.Errorf("the text gives the list of Powers %d times, want once: %s", n, text)
		}
		for _, w := range []string{journalPowerSentence, `No Power is named "Made Up Powr".`, refusalEndOne,
			"Ask the user which Power to search for, and call again with it as role_power."} {
			if !strings.Contains(text, w) {
				t.Errorf("the text lacks %q: %s", w, text)
			}
		}
	})
	t.Run("a_named_power_keeps_the_ordinary_words", func(t *testing.T) {
		// The model typed the Power, so the refusal is the ordinary one.
		cs, _ := connectWithJournal(t, &fakeSearcher{err: refused(journalPowerRefused())}, fixedNow, nil, pledged().get)
		text := errorResultText(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol", "pledge_role": "reinforcement", "role_power": pledgedPowerName}))
		if strings.Contains(text, "No role_power was named") || !strings.HasSuffix(text, refusalEndOne) {
			t.Errorf("a typed Power the list lacks is not refused in the ordinary words: %s", text)
		}
	})
}

// TestPledgedPowerNeverReachesTheLog checks that the log line of a search
// whose Power came from the journal holds nothing that can carry the
// Power's name, whether or not its system was named: the answer's line
// holds its outcome; a contract breach's, its kind and not its detail; an
// error the tools would pass on unchanged, its kind alone; and a pledged
// Power the source does not list, nothing of it.
func TestPledgedPowerNeverReachesTheLog(t *testing.T) {
	breach := &search.SourceContractError{
		Source: "spansh",
		Detail: fmt.Sprintf("row %q is not controlled by %q", "Example Row", pledgedPowerName),
		Err:    errors.New("the cause " + pledgedPowerName),
	}
	parseErr := &url.Error{Op: "parse", URL: "http://example.invalid/api?power=" + url.QueryEscape(pledgedPowerName), Err: errors.New("invalid character")}
	cases := []struct {
		name      string
		err       error
		outcome   string
		wantLevel string
		wantError string // a part of the log line's error, for the kind
	}{
		{"answer", nil, "ok", "INFO", ""},
		{"contract_breach", breach, "error", "WARN", "broke its contract"},
		{"unexpected_error", parseErr, "error", "ERROR", "unexpected error"},
		{"power_unknown_to_spansh", refused(journalPowerRefused()), "error", "INFO", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, named := range []bool{true, false} {
				f := &fakeSearcher{systemPage: rolePage(pledgedPowerName), err: c.err}
				cs, logs := connectWithJournal(t, f, fixedNow, atHome().system, pledged().get)
				args := map[string]any{"pledge_role": "reinforcement"}
				if named {
					args["reference_system"] = "Sol"
				}
				res := callTool(t, cs, findSystems, args)
				if res.IsError != (c.err != nil) {
					t.Fatalf("named %t: IsError = %t: %s", named, res.IsError, mcptest.OnlyText(t, res))
				}
				calls := logs.ToolCalls(t)
				if len(calls) != 1 {
					t.Fatalf("named %t: %d tool call log lines, want 1", named, len(calls))
				}
				detail, _ := calls[0]["error"].(string)
				if calls[0]["outcome"] != c.outcome || calls[0]["level"] != c.wantLevel || !strings.Contains(detail, c.wantError) {
					t.Errorf("named %t: the log line does not say how the call ended: %v", named, calls[0])
				}
				parts := []string{pledgedPowerName, url.QueryEscape(pledgedPowerName), playerHome}
				if c.err != nil {
					parts = append(parts, c.err.Error())
				}
				for _, part := range parts {
					if strings.Contains(logs.String(), part) {
						t.Errorf("named %t: the log holds %q: %s", named, part, logs.String())
					}
				}
			}
		})
	}
	t.Run("named_power_logs_as_before", func(t *testing.T) {
		f := &fakeSearcher{systemPage: rolePage(pledgedPowerName), err: breach}
		cs, logs := connectWithJournal(t, f, fixedNow, atHome().system, pledged().get)
		errorResultText(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol", "pledge_role": "reinforcement", "role_power": pledgedPowerName}))
		if !strings.Contains(logs.String(), "Example Row") {
			t.Errorf("a search whose Power was named no longer logs the breach's detail: %s", logs.String())
		}
	})
}

// TestSystemsTextsSayWhereTheRolePowerComesFrom checks that the description
// of find_systems and the text of role_power each say that, with pledge_role
// and no role_power, the Power is the one the game's journal says the player
// is pledged to, and that its name is then sent to Spansh; and that the
// answer's texts say when a Power came from the journal.
func TestSystemsTextsSayWhereTheRolePowerComesFrom(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{systemPage: emptySystemPage()}, fixedNow)
	tool := listedToolNamed(t, cs, findSystems)
	d := sentenceStarting(t, tool.Description, "With pledge_role and no role_power")
	for _, want := range []string{"the Power is the one the game's journal says the player is pledged to", "the answer says so",
		"its name is sent to Spansh"} {
		if !strings.Contains(d, want) {
			t.Errorf("the description's sentence does not say %q: %q", want, d)
		}
	}
	in, ok := propertyDescription(t, tool, "role_power")
	if !ok {
		t.Fatal("find_systems has no role_power")
	}
	for _, want := range []string{"With pledge_role and no role_power, it is the Power the game's journal says the player is pledged to",
		"that Power's name is then sent to Spansh", "Given without pledge_role, it marks every row with its role", "leaves no row out"} {
		if !strings.Contains(in, want) {
			t.Errorf("the text of role_power does not say %q: %q", want, in)
		}
	}
	out := schemaTexts(t, tool.OutputSchema)
	for path, want := range map[string]string{
		"role_power":                  "the Power the game's journal says the player is pledged to",
		"role_power_is_pledged_power": "True when role_power was not named in the call",
		"pledge_as_of":                "Present only when role_power_is_pledged_power is",
	} {
		if !strings.Contains(out[path], want) {
			t.Errorf("the text of the answer's %s does not say %q: %q", path, want, out[path])
		}
	}
}

// unsettledWords are words no text of find_systems may hold: a threshold of
// a system's Powerplay state, a system contested or near a threshold, what a
// role allows a player to do or earn, or whether a system must or need not
// be in a Power's range to be undermined. No source settles any of them.
var unsettledWords = []string{
	"threshold", "contested", "merit", "earn ", "earns", "can undermine", "range to undermine",
	"in range to be undermined", "must be within", "need not be", "must be in range",
}

// TestPledgeRoleTextsSayWhatIsWorkedOut checks that the texts of a role say
// that the server works it out, by which rule, and what Frontier and the
// community say of the range of acquisition, each as whose it is; what a
// role cannot be given with; and that no text of find_systems holds a word
// no source settles.
func TestPledgeRoleTextsSayWhatIsWorkedOut(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{systemPage: emptySystemPage()}, fixedNow)
	tool := listedToolNamed(t, cs, findSystems)
	in, ok := propertyDescription(t, tool, "pledge_role")
	if !ok {
		t.Fatal("find_systems has no pledge_role")
	}
	for _, want := range []string{
		"The server works the role out from Spansh's row by one rule; no data it reads gives the role.",
		"reinforcement: a system role_power controls.",
		"undermining: a system another Power controls.",
		"acquisition: a system in the unoccupied state whose list of Powers holds role_power.",
		"A system in the unoccupied state is never of the first two, whatever controlling Power Spansh names for it",
		"Frontier's in-game manual, as players quote it, lets a Power acquire an unoccupied system only inside the control range of one of its Fortified or Stronghold systems, and gives no distance",
		"on 2026-12-11 Spansh's lists fitted the community's figures for that range, 20 ly from a Fortified system and 30 ly from a Stronghold, in every case checked; that is what was seen that day, not a rule the server holds",
		"cannot be given with controlling_power",
		"acquisition cannot be given with power_state or powers",
		"reinforcement and undermining cannot be given with the unoccupied power_state",
	} {
		if !strings.Contains(in, want) {
			t.Errorf("the text of pledge_role does not say %q: %q", want, in)
		}
	}
	for _, r := range search.AllPledgeRoles() {
		if !strings.Contains(in, string(r)+": ") {
			t.Errorf("the text of pledge_role does not say what %s is: %q", r, in)
		}
	}
	out := schemaTexts(t, tool.OutputSchema)
	if row := out["systems.pledge_role"]; !strings.Contains(row, "worked out by the server from Spansh's row") || !strings.Contains(row, "Absent when") {
		t.Errorf("the text of a row's pledge_role does not say the server works it out, and when it is absent: %q", row)
	}

	texts := []string{tool.Description}
	for _, text := range propertyTexts(t, tool) {
		texts = append(texts, text)
	}
	for _, text := range out {
		texts = append(texts, text)
	}
	for _, text := range texts {
		lower := strings.ToLower(text)
		for _, unwanted := range unsettledWords {
			if strings.Contains(lower, unwanted) {
				t.Errorf("a text of find_systems says %q, which no source settles: %q", unwanted, text)
			}
		}
	}
}
