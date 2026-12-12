package app

import (
	"bytes"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The end-to-end tests of a find_systems call by Powerplay role that names
// no Power: the real server, on a journal folder of the test's own written
// with journaltest, against scenario Y12's set, which answers a search for
// the systems within 40 ly of Sol that journaltest's DefaultPower, a Power
// that does not exist in the game, controls. Every call here names Sol, so
// only the Power is read from the journal; Y12 itself reads both.

// pledgeSetID is the scenario whose recorded set these tests use.
const pledgeSetID = "Y12"

// pledgeArgs is Y12's call with its system named and no Power.
var pledgeArgs = map[string]any{"reference_system": "Sol", "max_distance_ly": 40, "pledge_role": "reinforcement"}

// pledgeSet returns Y12's recorded set.
func pledgeSet(t *testing.T) fs.FS {
	t.Helper()
	set, err := scenarios.Set(pledgeSetID)
	if err != nil {
		t.Fatal(err)
	}
	return set
}

// pledgeFolder writes a journal folder in which the player logs in, in Sol,
// ten minutes before now, followed by lines, and returns its path.
func pledgeFolder(t *testing.T, now time.Time, lines ...func(at time.Time) string) string {
	t.Helper()
	at := now.Add(-10 * time.Minute)
	out := []string{
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at}.Line(),
		journaltest.LoadGame{At: at}.Line(),
		journaltest.Location{At: at, StarSystem: "Sol", Docked: true}.Line(),
	}
	for _, line := range lines {
		out = append(out, line(at))
	}
	out = append(out, journaltest.Missions{At: at}.Line())
	f := journaltest.New(t)
	f.Journal(journaltest.Name(at, 1), out...)
	return f.Dir()
}

// pledgedTo returns the line of a pledge to power: "" is journaltest's
// DefaultPower, and journaltest.Empty a Power of no name.
func pledgedTo(power string) func(at time.Time) string {
	return func(at time.Time) string { return journaltest.Powerplay{At: at, Power: power}.Line() }
}

// connectToPledge builds the server against srv on the journal folder dir,
// with the clock fixed at the time srv's set was recorded, and connects a
// client to it on path p.
func connectToPledge(t *testing.T, srv *spanshtest.Server, dir string, p mcptest.Path) (*mcp.ClientSession, *mcptest.LogBuffer) {
	t.Helper()
	return connectWith(t, srv.RecordedAt(), p, "--spansh-url="+srv.URL(), flagName+"="+dir)
}

// TestSearchFromThePledgeEndToEnd checks, through the real server, a role
// search that names no Power when the pledged Power cannot be used: no
// journal folder, a player who is not pledged, a pledge whose line names no
// Power, and a Power Spansh does not list. None sends a system search, and
// each text says why. It also checks that a role search that names its
// Power reads nothing of a journal folder that is there.
func TestSearchFromThePledgeEndToEnd(t *testing.T) {
	ask := func(t *testing.T, p mcptest.Path, dir string) (string, *spanshtest.Server) {
		t.Helper()
		srv := replay(t, pledgeSet(t))
		if dir == "" {
			dir = pledgeFolder(t, srv.RecordedAt())
		}
		cs, _ := connectToPledge(t, srv, dir, p)
		text := errorText(t, callTool(t, cs, "find_systems", pledgeArgs))
		if n := srv.RequestsTo(systemsSearchPath); n != 0 {
			t.Errorf("%d system searches reached Spansh, want none", n)
		}
		return text, srv
	}
	wantAll := func(t *testing.T, text string, wants ...string) {
		t.Helper()
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Errorf("the error lacks %q: %s", want, text)
			}
		}
	}
	t.Run("no_journal_folder", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			missing := missingJournalDir(t)
			text, _ := ask(t, p, missing)
			wantAll(t, text, "No role_power was named", "could not use a journal folder to read the player's pledge", flagName,
				"Ask the user which Power to search for")
			for _, unwanted := range []string{missing, filepath.Base(missing), missingFolderText} {
				if strings.Contains(text, unwanted) {
					t.Errorf("the error says %q: %s", unwanted, text)
				}
			}
		})
	})
	t.Run("not_pledged", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			text, _ := ask(t, p, "")
			wantAll(t, text, "No role_power was named", "the game's journal files do not show the player pledged to a Power",
				"Ask the user which Power to search for")
			if strings.Contains(text, flagName) {
				t.Errorf("the error names the flag, which only a folder problem does: %s", text)
			}
		})
	})
	t.Run("pledged_to_no_named_power", func(t *testing.T) {
		// A pledge whose line names no Power: the player is pledged, to a
		// Power the journal does not name.
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			srv := replay(t, pledgeSet(t))
			text, _ := ask(t, p, pledgeFolder(t, srv.RecordedAt(), pledgedTo(journaltest.Empty)))
			wantAll(t, text, "No role_power was named", "the game's journal files do not say which Power the player is pledged to")
			if strings.Contains(text, "do not show the player pledged") {
				t.Errorf("the error says the player is not pledged: %s", text)
			}
		})
	})
	t.Run("power_unknown_to_spansh", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			srv := replay(t, pledgeSet(t))
			text, _ := ask(t, p, pledgeFolder(t, srv.RecordedAt(), pledgedTo(journaltest.OtherPower)))
			wantAll(t, text,
				`No role_power was named, so the role was to be worked out for "`+journaltest.OtherPower+`", the Power the game's journal says the player is pledged to; Spansh lists no Power of that name.`,
				`Every Power Spansh lists, 13 names:`, `"`+journaltest.DefaultPower+`"`,
				"No search was made.", "Ask the user which Power to search for, and call again with it as role_power.")
			for _, unwanted := range []string{"the user meant", "spelling"} {
				if strings.Contains(text, unwanted) {
					t.Errorf("the error says %q, blaming an argument the model did not type: %s", unwanted, text)
				}
			}
		})
	})
	t.Run("named_power_reads_no_journal_file", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			srv := replay(t, pledgeSet(t))
			dir := pledgeFolder(t, srv.RecordedAt(), pledgedTo(journaltest.OtherPower))
			lines, files := journalLines(t, dir)
			cs, logs := connectToPledge(t, srv, dir, p)
			args := map[string]any{"role_power": journaltest.DefaultPower}
			for k, v := range pledgeArgs {
				args[k] = v
			}
			_, got := mcptest.Answer(t, callTool(t, cs, "find_systems", args))
			if got["role_power"] != journaltest.DefaultPower {
				t.Errorf("role_power = %v, want %s", got["role_power"], journaltest.DefaultPower)
			}
			for _, prop := range []string{"role_power_is_pledged_power", "pledge_as_of", "reference_is_player_location"} {
				if _, ok := got[prop]; ok {
					t.Errorf("the answer of a named Power and system holds %s: %v", prop, got)
				}
			}
			if _, ok := oneToolCall(t, logs)["counts"]; ok {
				t.Errorf("the named search's log line has read counts: %v", logs.ToolCalls(t))
			}
			mcptest.Answer(t, callTool(t, cs, statusTool, map[string]any{}))
			calls := logs.ToolCalls(t)
			counts := countsOf(t, calls[len(calls)-1])
			if counts["lines_read"] != float64(lines) || counts["files_walked"] != float64(files) {
				t.Errorf("the state call read %v lines of %v files, want all %d lines of %d files: the search read some",
					counts["lines_read"], counts["files_walked"], lines, files)
			}
		})
	})
}

// editedSet returns set with the file at name passed through edit, and
// every other file as it is.
func editedSet(t *testing.T, set fs.FS, name string, edit func([]byte) []byte) fs.FS {
	t.Helper()
	out := fstest.MapFS{}
	err := fs.WalkDir(set, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(set, path)
		if err != nil {
			return err
		}
		if path == name {
			b = edit(b)
		}
		out[path] = &fstest.MapFile{Data: b}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestSearchFromThePledgeLogsCounts checks the log line of a role search
// whose Power was read from the journal: it holds the three read counts, and
// never the Power's name, whether the call answers or fails. On a contract
// breach it holds the kind of the failure and no part of the breach's own
// text.
func TestSearchFromThePledgeLogsCounts(t *testing.T) {
	t.Run("answer", func(t *testing.T) {
		srv := replay(t, pledgeSet(t))
		cs, logs := connectToPledge(t, srv, pledgeFolder(t, srv.RecordedAt(), pledgedTo("")), mcptest.Newest)
		_, got := mcptest.Answer(t, callTool(t, cs, "find_systems", pledgeArgs))
		if got["role_power"] != journaltest.DefaultPower || got["role_power_is_pledged_power"] != true {
			t.Errorf("the answer is not for the pledged Power: %v", got)
		}
		call := oneToolCall(t, logs)
		checkReadCounts(t, call)
		if call["outcome"] != "ok" {
			t.Errorf("the call's outcome is %v, want ok", call["outcome"])
		}
		if strings.Contains(logs.String(), journaltest.DefaultPower) {
			t.Errorf("the log names the pledged Power:\n%s", logs.String())
		}
	})
	t.Run("source_contract_breach", func(t *testing.T) {
		// One row of the answer is controlled by another Power: no row of
		// a search for the Power's own systems may be.
		set := editedSet(t, pledgeSet(t), "responses/systems.json", func(b []byte) []byte {
			return bytes.Replace(b, []byte(`"controlling_power": "`+journaltest.DefaultPower+`"`), []byte(`"controlling_power": "Jerome Archer"`), 1)
		})
		srv := replay(t, set)
		cs, logs := connectToPledge(t, srv, pledgeFolder(t, srv.RecordedAt(), pledgedTo("")), mcptest.Newest)
		text := errorText(t, callTool(t, cs, "find_systems", pledgeArgs))
		if !strings.Contains(text, "does not match the search") {
			t.Errorf("the error does not say Spansh broke the search's contract: %s", text)
		}
		call := oneToolCall(t, logs)
		checkReadCounts(t, call)
		detail, _ := call["error"].(string)
		if call["level"] != "WARN" || !strings.Contains(detail, "broke its contract") {
			t.Errorf("the log line does not say the source broke its contract: %v", call)
		}
		for _, part := range []string{journaltest.DefaultPower, "Jerome Archer", "Sol"} {
			if strings.Contains(logs.String(), part) {
				t.Errorf("the log holds %q, a part of the breach's own text:\n%s", part, logs.String())
			}
		}
	})
}
