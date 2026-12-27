package statetools_test

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The name of the tool, as a client calls it.
const engineers = "engineers"

// The ids of the engineers the tests name, the game's own.
const (
	felicityFarseer commander.EngineerID = 300100
	elviraMartuuk   commander.EngineerID = 300160
	theDweller      commander.EngineerID = 300180
	marcoQwent      commander.EngineerID = 300200
	billTurner      commander.EngineerID = 300010
	loriJameson     commander.EngineerID = 300230
	judeNavarro     commander.EngineerID = 400001
)

// The made-up times of an engineers view.
var (
	engineersListedAt = fixedNow.Add(-2 * time.Hour)
	engineerUpdatedAt = fixedNow.Add(-20 * time.Minute)
)

// standing is the player's progress with the engineer id, as a view of the
// Tracker gives it: what the table says of them, and the stage given, set at
// the time at.
func standing(id commander.EngineerID, stage commander.EngineerStage, at time.Time) commander.EngineerStanding {
	s := commander.EngineerStanding{ID: id, Stage: commander.Some(stage), StageAt: at}
	s.Engineer, s.InTable = gamedata.EngineerByID(id)
	if s.InTable {
		s.Name = commander.Some(s.Engineer.Name)
	} else {
		s.Engineer = gamedata.Engineer{ID: id}
	}
	return s
}

// ranked returns s with a rank, set at the time at.
func ranked(s commander.EngineerStanding, rank int, at time.Time) commander.EngineerStanding {
	s.Rank, s.RankAt = commander.Some(rank), at
	return s
}

// withPercent returns s with a percentage toward the next rank, set at the
// time at.
func withPercent(s commander.EngineerStanding, percent int, at time.Time) commander.EngineerStanding {
	s.RankProgress, s.RankProgressAt = commander.Some(percent), at
	return s
}

// engineersView is a view of the player's progress, with made-up stages and
// ranks: from the login's list, Felicity Farseer unlocked at rank 3 and 62
// percent, Elvira Martuuk at rank 5 and 0 percent, The Dweller known, and the
// on-foot engineer Jude Navarro at rank 2 and 40 percent; and, from a line
// after the list, Marco Qwent unlocked at rank 1, whose percentage is not
// known.
func engineersView() commander.EngineersView {
	at := engineersListedAt
	return commander.EngineersView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 20, FilesWalked: 1}},
		Engineers: commander.Engineers{
			Known: commander.KnownYes, ListedAt: at,
			Named: []commander.EngineerStanding{
				withPercent(ranked(standing(felicityFarseer, commander.StageUnlocked, at), 3, at), 62, at),
				withPercent(ranked(standing(elviraMartuuk, commander.StageUnlocked, at), 5, at), 0, at),
				standing(theDweller, commander.StageKnown, at),
				ranked(standing(marcoQwent, commander.StageUnlocked, engineerUpdatedAt), 1, engineerUpdatedAt),
				withPercent(ranked(standing(judeNavarro, commander.StageUnlocked, at), 2, at), 40, at),
			},
		},
	}
}

// namesOf returns the name of every row of an answer's engineers.
func namesOf(t *testing.T, got map[string]any) []any {
	t.Helper()
	return fieldsOf(rowsOf(t, got, "engineers"), "name")
}

// tableNames returns the table's name of each engineer, in name order.
func tableNames(ids ...commander.EngineerID) []any {
	var names []string
	for _, id := range ids {
		e, _ := gamedata.EngineerByID(id)
		names = append(names, e.Name)
	}
	slices.Sort(names)
	out := make([]any, len(names))
	for i, n := range names {
		out[i] = n
	}
	return out
}

// fullRowFields are the fields only a full row holds.
var fullRowFields = []string{"body", "base", "how_to_find", "how_to_get_invited", "how_to_unlock", "how_to_raise_rank", "offers"}

// offersOf returns the offers of a full row, as the answer gives them.
func offersOf(t *testing.T, row map[string]any) []map[string]any {
	t.Helper()
	return rowsOf(t, row, "offers")
}

// wantOffers returns the offers of the engineer id, as an answer gives them:
// every one of the table's but those of a kind the game has removed.
func wantOffers(id commander.EngineerID) []map[string]any {
	var out []map[string]any
	for _, o := range gamedata.OffersOf(id) {
		if _, removed := gamedata.RemovedIn(o.Group); removed {
			continue
		}
		m := map[string]any{"module_group": o.Group.Name(), "max_grade": float64(o.MaxGrade)}
		if o.Unsure != "" {
			m["unsure"] = o.Unsure
		}
		out = append(out, m)
	}
	return out
}

// warningsWith returns the warnings of an answer that hold every one of
// words.
func warningsWith(t *testing.T, got map[string]any, words ...string) []string {
	t.Helper()
	var out []string
	for _, w := range warningsOf(t, got) {
		all := true
		for _, word := range words {
			all = all && strings.Contains(w, word)
		}
		if all {
			out = append(out, w)
		}
	}
	return out
}

// TestEngineersBuildsOutput checks that engineers maps a view and the tables
// to the answer it specifies: short rows for all, full rows for the named,
// each filter alone and together, and each part that is in doubt or not
// known.
func TestEngineersBuildsOutput(t *testing.T) {
	all := gamedata.AllEngineers()

	t.Run("all_short_rows", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{engineers: engineersView()}, engineers, map[string]any{})
		rows := rowsOf(t, got, "engineers")
		if len(rows) != len(all) || got["total"] != float64(len(all)) {
			t.Fatalf("rows, total = %d, %v; want every one of the table's %d", len(rows), got["total"], len(all))
		}
		names := namesOf(t, got)
		if !slices.IsSortedFunc(names, func(a, b any) int { return cmp.Compare(a.(string), b.(string)) }) {
			t.Errorf("the rows are not in name order: %v", names)
		}
		if got["progress_as_of"] != timestamp(engineersListedAt) {
			t.Errorf("progress_as_of = %v, want %s", got["progress_as_of"], timestamp(engineersListedAt))
		}
		felicity := rowWith(t, rows, "name", "Felicity Farseer")
		want := map[string]any{
			"name": "Felicity Farseer", "status": "unlocked", "status_as_of": timestamp(engineersListedAt),
			"rank": 3.0, "rank_progress_percent": 62.0, "rank_progress_as_of": timestamp(engineersListedAt),
			"system": "Deciat", "on_foot": false,
		}
		if !reflect.DeepEqual(felicity, want) {
			t.Errorf("Felicity Farseer's row = %v, want %v", felicity, want)
		}
		for _, r := range rows {
			for _, f := range append([]string{"offers_max_grade", "offers_unsure"}, fullRowFields...) {
				if _, ok := r[f]; ok {
					t.Errorf("the short row of %v has %s", r["name"], f)
				}
			}
			if r["system"] == nil || r["on_foot"] == nil {
				t.Errorf("the row of %v lacks its system or on_foot", r["name"])
			}
		}
		if nk := notKnownEntries(t, got); len(nk) != 0 {
			t.Errorf("not_known = %v, want none", nk)
		}
		// The one row in doubt is shown, so its warning is given.
		if w := warningsOf(t, got); len(w) != 1 || !strings.Contains(w[0], "Bill Turner") {
			t.Errorf("warnings = %q, want the one of Bill Turner's row", w)
		}
	})

	t.Run("named_engineers_are_full", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{engineers: engineersView()}, engineers,
			map[string]any{"names": []string{"THE DWELLER", "felicity farseer", "Felicity Farseer"}})
		rows := rowsOf(t, got, "engineers")
		if n := namesOf(t, got); !reflect.DeepEqual(n, []any{"Felicity Farseer", "The Dweller"}) || got["total"] != 2.0 {
			t.Fatalf("names, total = %v, %v; want Felicity Farseer and The Dweller, in name order, each once", n, got["total"])
		}
		for i, id := range []commander.EngineerID{felicityFarseer, theDweller} {
			e, _ := gamedata.EngineerByID(id)
			r := rows[i]
			for field, want := range map[string]string{
				"system": e.System, "body": e.Body, "base": e.Base,
				"how_to_find": e.HowFound, "how_to_get_invited": e.HowInvited, "how_to_unlock": e.HowUnlocked,
				"how_to_raise_rank": e.HowRankRaised,
			} {
				if r[field] != want || want == "" {
					t.Errorf("%s's %s = %v, want the table's %q", e.Name, field, r[field], want)
				}
			}
			if offers := offersOf(t, r); !reflect.DeepEqual(offers, wantOffers(id)) || len(offers) == 0 {
				t.Errorf("%s's offers = %v, want the table's %v", e.Name, offers, wantOffers(id))
			}
		}
		if rows[1]["status"] != "known" || rows[1]["rank"] != nil {
			t.Errorf("The Dweller's row = %v, want known with no rank", rows[1])
		}
		if !slices.ContainsFunc(offersOf(t, rows[0]), func(o map[string]any) bool {
			return o["module_group"] == "Frame Shift Drive" && o["max_grade"] == 5.0
		}) {
			t.Errorf("Felicity Farseer's offers lack the frame shift drive at grade 5: %v", rows[0]["offers"])
		}
	})

	t.Run("what_raises_the_rank", func(t *testing.T) {
		// Every engineer of the table, as many at a time as one call names.
		onFoot := 0
		for some := range slices.Chunk(all, commander.MaxNamedEngineers) {
			var names []string
			for _, e := range some {
				names = append(names, e.Name)
			}
			_, got := answerTo(t, &fakeTracker{engineers: engineersView()}, engineers, map[string]any{"names": names})
			rows := rowsOf(t, got, "engineers")
			for _, e := range some {
				want := e.HowRankRaised
				if e.OnFoot {
					onFoot++
					want = "Not known: the source the server's table is read from says nothing of it for an engineer on foot."
				}
				if r := rowWith(t, rows, "name", e.Name); r["how_to_raise_rank"] != want || want == "" {
					t.Errorf("%s's how_to_raise_rank = %v, want %q", e.Name, r["how_to_raise_rank"], want)
				}
			}
		}
		if onFoot == 0 || onFoot == len(all) {
			t.Errorf("%d of %d engineers work on foot; the test needs both kinds", onFoot, len(all))
		}
		// all_short_rows holds that a short row has none. An engineer the table
		// does not hold cannot be named, so has no full row.
		cs, _ := connect(t, &fakeTracker{engineers: engineersView()})
		want := "Full rows only: what raises the player's rank with the engineer, by kind of activity and with no amounts. " +
			"It is the community's reading, not the game's or Frontier's. For an engineer on foot it says that it is not known."
		if text := schemaTextOf(t, listedTool(t, cs, engineers).OutputSchema, "engineers", "[]", "how_to_raise_rank"); text != want {
			t.Errorf("the schema text =\n%q\nwant\n%q", text, want)
		}
	})

	t.Run("status_filter", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{engineers: engineersView()}, engineers, map[string]any{"status": "unlocked"})
		if n := namesOf(t, got); !reflect.DeepEqual(n, tableNames(felicityFarseer, elviraMartuuk, marcoQwent, judeNavarro)) {
			t.Errorf("names = %v, want the four unlocked", n)
		}
		_, got = answerTo(t, &fakeTracker{engineers: engineersView()}, engineers, map[string]any{"status": "known"})
		if n := namesOf(t, got); !reflect.DeepEqual(n, []any{"The Dweller"}) {
			t.Errorf("known: names = %v, want The Dweller", n)
		}
	})

	t.Run("status_not_met", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{engineers: engineersView()}, engineers, map[string]any{"status": "not_met"})
		rows := rowsOf(t, got, "engineers")
		if len(rows) != len(all)-5 {
			t.Errorf("%d rows, want the %d the journal has not named", len(rows), len(all)-5)
		}
		for _, r := range rows {
			if r["status"] != "not_met" || r["status_as_of"] != nil || r["rank"] != nil {
				t.Errorf("row %v, want not_met with no time and no rank", r)
			}
			if slices.Contains(tableNames(felicityFarseer, elviraMartuuk, theDweller, marcoQwent, judeNavarro), r["name"]) {
				t.Errorf("%v is listed as not met", r["name"])
			}
		}
	})

	t.Run("offers_filter", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{engineers: engineersView()}, engineers, map[string]any{"offers": "frame shift drive"})
		offers := gamedata.OffersFor("frame_shift_drive")
		var ids []commander.EngineerID
		for _, o := range offers {
			ids = append(ids, o.EngineerID)
		}
		rows := rowsOf(t, got, "engineers")
		if n := namesOf(t, got); !reflect.DeepEqual(n, tableNames(ids...)) || len(n) == 0 {
			t.Fatalf("names = %v, want those who work on frame shift drives, %v", n, tableNames(ids...))
		}
		for _, o := range offers {
			e, _ := gamedata.EngineerByID(o.EngineerID)
			r := rowWith(t, rows, "name", e.Name)
			if r["offers_max_grade"] != float64(o.MaxGrade) {
				t.Errorf("%s's offers_max_grade = %v, want %d", e.Name, r["offers_max_grade"], o.MaxGrade)
			}
			if _, ok := r["offers"]; ok {
				t.Errorf("%s's short row lists its offers", e.Name)
			}
		}
		if r := rowWith(t, rows, "name", "Felicity Farseer"); r["offers_max_grade"] != 5.0 {
			t.Errorf("Felicity Farseer's offers_max_grade = %v, want 5", r["offers_max_grade"])
		}
	})

	t.Run("filters_together", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{engineers: engineersView()}, engineers,
			map[string]any{"status": "unlocked", "offers": "Frame Shift Drive"})
		var want []commander.EngineerID
		for _, o := range gamedata.OffersFor("frame_shift_drive") {
			if slices.Contains([]commander.EngineerID{felicityFarseer, elviraMartuuk, marcoQwent, judeNavarro}, o.EngineerID) {
				want = append(want, o.EngineerID)
			}
		}
		if n := namesOf(t, got); !reflect.DeepEqual(n, tableNames(want...)) || len(n) == 0 {
			t.Errorf("unlocked and on frame shift drives: names = %v, want %v", n, tableNames(want...))
		}

		_, got = answerTo(t, &fakeTracker{engineers: engineersView()}, engineers,
			map[string]any{"names": []string{"Felicity Farseer", "The Dweller"}, "status": "unlocked", "offers": "frame shift drive"})
		rows := rowsOf(t, got, "engineers")
		if len(rows) != 1 || rows[0]["name"] != "Felicity Farseer" || rows[0]["offers_max_grade"] != 5.0 || rows[0]["offers"] == nil {
			t.Errorf("named and filtered: rows = %v, want Felicity Farseer alone, in full, with the grade she offers", rows)
		}
	})

	t.Run("percentage_not_known", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{engineers: engineersView()}, engineers, map[string]any{"names": []string{"Marco Qwent"}})
		r := rowsOf(t, got, "engineers")[0]
		if r["rank"] != 1.0 || r["status_as_of"] != timestamp(engineerUpdatedAt) {
			t.Errorf("row = %v, want rank 1, unlocked at the line's time", r)
		}
		for _, f := range []string{"rank_progress_percent", "rank_progress_as_of"} {
			if _, ok := r[f]; ok {
				t.Errorf("the row has %s, and the percentage is not known", f)
			}
		}
	})

	t.Run("on_foot_engineer_lists_no_offers", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{engineers: engineersView()}, engineers, map[string]any{"names": []string{"Jude Navarro"}})
		r := rowsOf(t, got, "engineers")[0]
		if r["on_foot"] != true || r["how_to_unlock"] == nil || r["rank"] != 2.0 {
			t.Errorf("row = %v, want an on-foot engineer in full, with the player's rank", r)
		}
		if _, ok := r["offers"]; ok {
			t.Errorf("the on-foot engineer's row lists offers: %v", r["offers"])
		}
		// No kind of module lists an on-foot engineer.
		for _, g := range gamedata.ModuleGroups() {
			for _, o := range gamedata.OffersFor(g) {
				if e, _ := gamedata.EngineerByID(o.EngineerID); e.OnFoot {
					t.Errorf("%s is listed as working on %s", e.Name, g)
				}
			}
		}
	})

	t.Run("row_in_doubt", func(t *testing.T) {
		e, _ := gamedata.EngineerByID(billTurner)
		if e.Unsure == "" {
			t.Fatal("Bill Turner's row is not in doubt; the test needs a row that is")
		}
		_, got := answerTo(t, &fakeTracker{engineers: engineersView()}, engineers, map[string]any{"names": []string{"Bill Turner"}})
		r := rowsOf(t, got, "engineers")[0]
		if r["unsure"] != e.Unsure {
			t.Errorf("unsure = %v, want the table's reason %q", r["unsure"], e.Unsure)
		}
		if w := warningsWith(t, got, "Bill Turner", "in doubt", e.Unsure); len(w) != 1 {
			t.Errorf("warnings = %q, want one that names Bill Turner's row with its reason", warningsOf(t, got))
		}

		// The warning is given only when an answer shows the row.
		_, other := answerTo(t, &fakeTracker{engineers: engineersView()}, engineers, map[string]any{"names": []string{"Felicity Farseer"}})
		if w := warningsOf(t, other); len(w) != 0 {
			t.Errorf("an answer without the row has warnings %q", w)
		}
	})

	t.Run("pair_in_doubt", func(t *testing.T) {
		var pair gamedata.EngineerOffer
		for _, o := range gamedata.OffersOf(loriJameson) {
			if o.Group == "life_support" {
				pair = o
			}
		}
		if pair.Unsure == "" {
			t.Fatal("Lori Jameson's life support is not in doubt; the test needs a pair that is")
		}
		_, got := answerTo(t, &fakeTracker{engineers: engineersView()}, engineers, map[string]any{"offers": "life support"})
		r := rowWith(t, rowsOf(t, got, "engineers"), "name", "Lori Jameson")
		if r["offers_unsure"] != pair.Unsure || r["offers_max_grade"] != float64(pair.MaxGrade) {
			t.Errorf("row = %v, want the grade %d with the reason %q", r, pair.MaxGrade, pair.Unsure)
		}
		if w := warningsWith(t, got, "Lori Jameson", "Life Support", pair.Unsure); len(w) != 1 {
			t.Errorf("warnings = %q, want one of the pair in doubt with its reason", warningsOf(t, got))
		}

		// Named in full and asked by offers, the pair is warned of once; her
		// other pair in doubt is warned of too.
		_, got = answerTo(t, &fakeTracker{engineers: engineersView()}, engineers,
			map[string]any{"names": []string{"Lori Jameson"}, "offers": "life support"})
		if w := warningsWith(t, got, "Lori Jameson", "Life Support"); len(w) != 1 {
			t.Errorf("warnings of the pair = %q, want one", w)
		}
		if w := warningsWith(t, got, "Lori Jameson", "Manifest Scanner"); len(w) != 1 {
			t.Errorf("warnings of the other pair = %q, want one", w)
		}
		offers := offersOf(t, rowsOf(t, got, "engineers")[0])
		if !slices.ContainsFunc(offers, func(o map[string]any) bool { return o["module_group"] == "Life Support" && o["unsure"] == pair.Unsure }) {
			t.Errorf("offers = %v, want life support with its reason", offers)
		}
	})

	t.Run("engineer_in_no_table", func(t *testing.T) {
		v := engineersView()
		v.Warnings = []commander.Warning{{Kind: commander.WarnLoginArriving}}
		madeUp := ranked(standing(399999, commander.StageUnlocked, engineerUpdatedAt), 2, engineerUpdatedAt)
		madeUp.Name = commander.Some("Made Up Engineer")
		odd := standing(theDweller, "mentored", engineersListedAt)
		v.Engineers.Named = append(v.Engineers.Named, madeUp)
		v.Engineers.Named[2] = odd
		_, got := answerTo(t, &fakeTracker{engineers: v}, engineers, map[string]any{})
		rows := rowsOf(t, got, "engineers")
		if len(rows) != len(all)+1 {
			t.Errorf("%d rows, want the table's %d and the one in no table", len(rows), len(all))
		}
		r := rowWith(t, rows, "name", "Made Up Engineer")
		want := map[string]any{"name": "Made Up Engineer", "status": "unlocked", "status_as_of": timestamp(engineerUpdatedAt), "rank": 2.0}
		if !reflect.DeepEqual(r, want) {
			t.Errorf("row = %v, want %v", r, want)
		}
		if d := rowWith(t, rows, "name", "The Dweller"); d["status"] != "mentored" {
			t.Errorf("The Dweller's status = %v, want the game's own word", d["status"])
		}
		w := warningsOf(t, got)
		if len(w) != 4 || !strings.Contains(w[0], "login is still arriving") ||
			!strings.Contains(w[1], "1 engineer has an id") || !strings.Contains(w[2], "1 engineer has a stage") || !strings.Contains(w[3], "Bill Turner") {
			t.Errorf("warnings = %q, want the view's, then the engineer in no table, the stage, and the row in doubt", w)
		}
		if !reflect.DeepEqual(v.Warnings, []commander.Warning{{Kind: commander.WarnLoginArriving}}) {
			t.Errorf("the view's warnings were changed: %v", v.Warnings)
		}

		// A filter on what it offers leaves it out; one on its stage keeps it.
		_, filtered := answerTo(t, &fakeTracker{engineers: v}, engineers, map[string]any{"offers": "frame shift drive"})
		if slices.Contains(namesOf(t, filtered), "Made Up Engineer") {
			t.Error("the engineer in no table is listed as working on frame shift drives")
		}
		_, unlocked := answerTo(t, &fakeTracker{engineers: v}, engineers, map[string]any{"status": "unlocked"})
		if !slices.Contains(namesOf(t, unlocked), "Made Up Engineer") {
			t.Error("the engineer in no table is not listed as unlocked")
		}

		// One the journal gave no name has one made of its id.
		v.Engineers.Named[len(v.Engineers.Named)-1].Name = commander.Opt[string]{}
		_, nameless := answerTo(t, &fakeTracker{engineers: v}, engineers, map[string]any{"status": "unlocked"})
		rowWith(t, rowsOf(t, nameless, "engineers"), "name", "Engineer of id 399999")
	})

	t.Run("no_list_read_yet", func(t *testing.T) {
		v := engineersView()
		v.Engineers = commander.Engineers{Known: commander.NotWrittenYet}
		_, got := answerTo(t, &fakeTracker{engineers: v}, engineers, map[string]any{})
		rows := rowsOf(t, got, "engineers")
		if len(rows) != len(all) {
			t.Errorf("%d rows, want every one of the table's %d", len(rows), len(all))
		}
		for _, r := range rows {
			for _, f := range []string{"status", "status_as_of", "rank", "rank_progress_percent"} {
				if _, ok := r[f]; ok {
					t.Errorf("the row of %v has %s, and the progress is not known", r["name"], f)
				}
			}
			if r["system"] == nil {
				t.Errorf("the row of %v lacks the table's system", r["name"])
			}
		}
		if _, ok := got["progress_as_of"]; ok {
			t.Error("the answer has progress_as_of, and no list was read")
		}
		if e := notKnownEntry(t, got, "progress"); !strings.Contains(e["how_to_get_it"].(string), "login") {
			t.Errorf("the progress's entry = %v, want what makes the game write it", e)
		}

		// No engineer is known to be at a stage.
		_, filtered := answerTo(t, &fakeTracker{engineers: v}, engineers, map[string]any{"status": "unlocked"})
		if rows := rowsOf(t, filtered, "engineers"); len(rows) != 0 || filtered["total"] != 0.0 {
			t.Errorf("rows = %v, want none: no stage is known", rows)
		}
		notKnownEntry(t, filtered, "progress")
	})
}

// TestEngineersUnknownName checks that a name that matches no engineer gets
// the closest names back, in an error result, before the tracker is asked.
func TestEngineersUnknownName(t *testing.T) {
	fake := &fakeTracker{engineers: engineersView()}
	text := errorTextOf(t, fake, engineers, map[string]any{"names": []string{"Felicity Farseer", "Felicty Farsear"}})
	for _, want := range []string{`No engineer is named "Felicty Farsear"`, "closest names", `"Felicity Farseer"`} {
		if !strings.Contains(text, want) {
			t.Errorf("the error lacks %q: %s", want, text)
		}
	}
	if fake.calls != 0 {
		t.Errorf("the tracker was asked %d times, want none", fake.calls)
	}

	t.Run("nothing_close", func(t *testing.T) {
		text := errorTextOf(t, &fakeTracker{engineers: engineersView()}, engineers, map[string]any{"names": []string{"qqqqqqqqqqqqqqqqqqqq"}})
		if !strings.Contains(text, `No engineer is named "qqqqqqqqqqqqqqqqqqqq"`) || !strings.Contains(text, "without it") {
			t.Errorf("the error = %q, want one that names it and says to call without it", text)
		}
	})

	t.Run("nickname_left_out", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{engineers: engineersView()}, engineers, map[string]any{"names": []string{"Tod McQuinn"}})
		if n := namesOf(t, got); !reflect.DeepEqual(n, []any{"Tod 'The Blaster' McQuinn"}) {
			t.Errorf("names = %v, want Tod 'The Blaster' McQuinn", n)
		}
	})
}

// TestEngineersUnknownModuleGroup checks that an offers that matches no
// module group gets the closest names back, in an error result, before the
// tracker is asked.
func TestEngineersUnknownModuleGroup(t *testing.T) {
	fake := &fakeTracker{engineers: engineersView()}
	text := errorTextOf(t, fake, engineers, map[string]any{"offers": "frame shfit drive"})
	for _, want := range []string{`No kind of module is named "frame shfit drive"`, "closest names", `"Frame Shift Drive"`} {
		if !strings.Contains(text, want) {
			t.Errorf("the error lacks %q: %s", want, text)
		}
	}
	if fake.calls != 0 {
		t.Errorf("the tracker was asked %d times, want none", fake.calls)
	}
}

// schemaOfEngineers checks the schema of engineers: the most names and the
// stages from commander, and that the schema refuses what it limits before
// the tracker is asked.
func schemaOfEngineers(t *testing.T) {
	fake := &fakeTracker{engineers: engineersView()}
	cs, _ := connect(t, fake)
	props := viewOf(t, listedTool(t, cs, engineers).InputSchema).Properties

	names := props["names"]
	if names.MaxItems == nil || *names.MaxItems != commander.MaxNamedEngineers || names.Items == nil || names.Items.Type != "string" {
		t.Errorf("names maxItems, items = %v, %+v; want %d strings", names.MaxItems, names.Items, commander.MaxNamedEngineers)
	}
	var stages []any
	for _, s := range commander.AllEngineerStages() {
		stages = append(stages, string(s))
	}
	if !reflect.DeepEqual(props["status"].Enum, stages) {
		t.Errorf("status enum = %v, want %v", props["status"].Enum, stages)
	}
	if props["offers"].Type != "string" {
		t.Errorf("offers type = %v, want string", props["offers"].Type)
	}
	if len(props) != 3 {
		t.Errorf("the schema has %d properties, want names, status and offers", len(props))
	}

	var tooMany []string
	for i := range commander.MaxNamedEngineers + 1 {
		tooMany = append(tooMany, fmt.Sprintf("Engineer %d", i))
	}
	for _, args := range []map[string]any{{"names": tooMany}, {"status": "Unlocked"}, {"status": "friendly"}, {"offers": 5}} {
		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: engineers, Arguments: args})
		if err == nil && !res.IsError {
			t.Errorf("the call %v was accepted", args)
		}
	}
	if fake.calls != 0 {
		t.Errorf("the tracker was asked %d times, want none", fake.calls)
	}
}

// TestEngineersDescriptionSaysWhatItCannotKnow checks that the description
// says what the tool cannot know, and how old or how incomplete what it says
// can be.
func TestEngineersDescriptionSaysWhatItCannotKnow(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{engineers: engineersView()})
	d := strings.ToLower(listedTool(t, cs, engineers).Description)
	for name, wants := range map[string][]string{
		"pinned_blueprints":         {"cannot know which blueprints the player has pinned", "no line for pinning"},
		"percentage_is_as_of_login": {"rank_progress_percent is the figure the game last wrote, normally at the last login", "rank_progress_as_of", "absent after the rank has risen"},
		"invitation_can_lag":        {"may not show an invitation until the next login", "one step behind the game"},
		"on_foot_offers":            {"on-foot engineers are listed with the player's progress and not with what they offer"},
		"what_raises_the_rank": {
			"what unlocks them, what raises the player's rank with them, and the highest grade",
			"what raises the rank is the community's reading, in kinds of activity and with no amounts; for an on-foot engineer it is not known.",
		},
	} {
		t.Run(name, func(t *testing.T) {
			for _, want := range wants {
				if !strings.Contains(d, want) {
					t.Errorf("description does not say %q", want)
				}
			}
		})
	}
}

// largestEngineersView is every engineer of the table unlocked, at the
// highest rank with a percentage, plus extra engineers in no table, each
// with a name of 60 characters, and every warning.
func largestEngineersView(extra int) commander.EngineersView {
	v := engineersView()
	v.Engineers.Named = nil
	for _, e := range gamedata.AllEngineers() {
		v.Engineers.Named = append(v.Engineers.Named,
			withPercent(ranked(standing(e.ID, commander.StageUnlocked, engineersListedAt), 5, engineerUpdatedAt), 100, engineerUpdatedAt))
	}
	for i := range extra {
		s := withPercent(ranked(standing(commander.EngineerID(1<<63)+commander.EngineerID(i), commander.StageAcquainted, engineersListedAt), 5, engineerUpdatedAt), 100, engineerUpdatedAt)
		s.Name = commander.Some(fmt.Sprintf("%s%03d", longText(57), i))
		v.Engineers.Named = append(v.Engineers.Named, s)
	}
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	return v
}

// longestOfferJSON is an offer as an answer gives it, with the longest group
// name and the longest reason in doubt of the table.
func longestOfferJSON(t *testing.T) (offer string, reason string) {
	t.Helper()
	group := ""
	for _, g := range gamedata.ModuleGroups() {
		if len(g.Name()) > len(group) {
			group = g.Name()
		}
	}
	for _, g := range gamedata.ModuleGroups() {
		for _, o := range gamedata.OffersFor(g) {
			if len(o.Unsure) > len(reason) {
				reason = o.Unsure
			}
		}
	}
	b, err := json.Marshal(map[string]any{"module_group": group, "max_grade": 5, "unsure": reason})
	if err != nil {
		t.Fatal(err)
	}
	return string(b) + ",", reason
}

// largestEngineers is every engineer of the table and ten in no table, every
// part of each known, and every warning; every row is also given room for an
// offers_max_grade with the longest reason in doubt of the table, and the
// answer for an offers_read_as of the longest kind's name, so that the answer
// is larger than any offers filter gives.
func largestEngineers(t *testing.T) {
	const extra = 10
	text, got := answerTo(t, &fakeTracker{engineers: largestEngineersView(extra)}, engineers, map[string]any{})
	rows := rowsOf(t, got, "engineers")
	if len(rows) != len(gamedata.AllEngineers())+extra {
		t.Fatalf("the answer lists %d engineers, want the table's %d and %d more", len(rows), len(gamedata.AllEngineers()), extra)
	}
	_, reason := longestOfferJSON(t)
	b, err := json.Marshal(map[string]any{"offers_max_grade": 5, "offers_unsure": reason})
	if err != nil {
		t.Fatal(err)
	}
	longest := ""
	for _, g := range gamedata.ModuleGroups() {
		if len(g.Name()) > len(longest) {
			longest = g.Name()
		}
	}
	readAs := fmt.Sprintf(`"offers_read_as":%q,`, longest)
	fitsBudget(t, text+readAs+strings.Repeat("W", len(rows)*len(b)))
}

// largestEngineersNamed is the most engineers one call may name, in full:
// the ship engineers with the most offers, each given room for the longest
// texts of the table and fifteen offers with the longest group name and
// reason in doubt.
func largestEngineersNamed(t *testing.T) {
	const offersEach = 15
	var ship []gamedata.Engineer
	longest := 0
	for _, e := range gamedata.AllEngineers() {
		for _, s := range []string{e.HowFound, e.HowInvited, e.HowUnlocked, e.HowRankRaised, e.Body, e.Base} {
			longest = max(longest, len(s))
		}
		if !e.OnFoot {
			ship = append(ship, e)
		}
	}
	slices.SortStableFunc(ship, func(a, b gamedata.Engineer) int {
		return cmp.Compare(len(gamedata.OffersOf(b.ID)), len(gamedata.OffersOf(a.ID)))
	})
	var names []string
	room := 0
	offer, _ := longestOfferJSON(t)
	for _, e := range ship[:commander.MaxNamedEngineers] {
		names = append(names, e.Name)
		n := len(gamedata.OffersOf(e.ID))
		if n > offersEach {
			t.Fatalf("%s offers on %d kinds of module, more than the %d this test allows for", e.Name, n, offersEach)
		}
		room += (offersEach - n) * len(offer)
		for _, s := range []string{e.HowFound, e.HowInvited, e.HowUnlocked, e.HowRankRaised, e.Body, e.Base} {
			room += longest - len(s)
		}
	}
	text, got := answerTo(t, &fakeTracker{engineers: largestEngineersView(0)}, engineers, map[string]any{"names": names})
	rows := rowsOf(t, got, "engineers")
	if len(rows) != commander.MaxNamedEngineers {
		t.Fatalf("the answer lists %d engineers, want %d", len(rows), commander.MaxNamedEngineers)
	}
	for _, r := range rows {
		if len(offersOf(t, r)) == 0 || r["how_to_unlock"] == nil || r["how_to_raise_rank"] == nil {
			t.Fatalf("the row of %v is not full: %v", r["name"], r)
		}
	}
	fitsBudget(t, text+strings.Repeat("W", room))
}

// engineersFields are the property paths engineers may answer with.
var engineersFields = append([]string{
	"progress_as_of", "offers_read_as", "total",
	"engineers", "engineers[]", "engineers[].name", "engineers[].status", "engineers[].status_as_of",
	"engineers[].rank", "engineers[].rank_progress_percent", "engineers[].rank_progress_as_of",
	"engineers[].system", "engineers[].on_foot", "engineers[].unsure", "engineers[].offers_max_grade", "engineers[].offers_unsure",
	"engineers[].body", "engineers[].base", "engineers[].how_to_find", "engineers[].how_to_get_invited", "engineers[].how_to_unlock",
	"engineers[].how_to_raise_rank",
	"engineers[].offers", "engineers[].offers[]", "engineers[].offers[].module_group", "engineers[].offers[].max_grade", "engineers[].offers[].unsure",
}, envelopeFields...)

// markedEngineersView is a view of two engineers whose every text is a
// marker: Felicity Farseer, as the table holds her, and one the table does
// not hold, whose table texts no answer may show.
func markedEngineersView() commander.EngineersView {
	v := engineersView()
	felicity := withPercent(ranked(standing(felicityFarseer, "M-stage", engineersListedAt), 3, engineersListedAt), 62, engineersListedAt)
	felicity.Name = commander.Some("M-journalname")
	felicity.Engineer = gamedata.Engineer{
		ID: felicityFarseer, Name: "M-name", System: "M-system", Body: "M-body", Base: "M-base",
		HowFound: "M-howfound", HowInvited: "M-howinvited", HowUnlocked: "M-howunlocked", HowRankRaised: "M-howraised", Unsure: "M-unsure",
	}
	other := ranked(standing(399999, "M-otherstage", engineerUpdatedAt), 1, engineerUpdatedAt)
	other.Name = commander.Some("M-othername")
	other.Engineer = gamedata.Engineer{
		ID: 399999, Name: "M-hiddenname", System: "M-hiddensystem", Body: "M-hiddenbody", Base: "M-hiddenbase",
		HowFound: "M-hiddenfound", HowInvited: "M-hiddeninvited", HowUnlocked: "M-hiddenunlocked", HowRankRaised: "M-hiddenraised", Unsure: "M-hiddenunsure",
	}
	v.Engineers.Named = []commander.EngineerStanding{felicity, other}
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	return v
}

// onlyListedEngineers is onlyListedShipLoadout for engineers, asked twice:
// Felicity Farseer named in full with offers asked for, and every engineer
// in short rows.
func onlyListedEngineers(t *testing.T) {
	v := markedEngineersView()
	requireEveryStringMarked(t, reflect.ValueOf(v), "EngineersView")
	hiddenOfOther := []string{"M-hiddenname", "M-hiddensystem", "M-hiddenbody", "M-hiddenbase", "M-hiddenfound", "M-hiddeninvited", "M-hiddenunlocked", "M-hiddenraised", "M-hiddenunsure"}

	// The row in doubt gives a warning that repeats its reason, so that
	// marker is in the warnings too, and the rest of the answer is checked
	// without them.
	withoutWarnings := func(t *testing.T, got map[string]any) map[string]any {
		t.Helper()
		if ws := warningsOf(t, got); !slices.ContainsFunc(ws, func(w string) bool { return strings.Contains(w, "M-unsure") }) {
			t.Errorf("no warning repeats the reason of the row in doubt: %q", ws)
		}
		rest := maps.Clone(got)
		rest["warnings"] = []any{}
		return rest
	}

	t.Run("full", func(t *testing.T) {
		text, got := answerTo(t, &fakeTracker{engineers: v}, engineers, map[string]any{"names": []string{"Felicity Farseer"}, "offers": "frame shift drive"})
		onlyListed(t, text, withoutWarnings(t, got), engineersFields, map[string]string{
			"M-name": "engineers[].name", "M-stage": "engineers[].status", "M-system": "engineers[].system",
			"M-body": "engineers[].body", "M-base": "engineers[].base", "M-howfound": "engineers[].how_to_find",
			"M-howinvited": "engineers[].how_to_get_invited", "M-howunlocked": "engineers[].how_to_unlock",
			"M-howraised": "engineers[].how_to_raise_rank", "M-unsure": "engineers[].unsure",
		})
		if got["offers_read_as"] != "Frame Shift Drive" {
			t.Errorf("offers_read_as = %v; the test no longer reaches it", got["offers_read_as"])
		}
		if rows := rowsOf(t, got, "engineers"); len(rows) != 1 || rows[0]["offers_max_grade"] == nil || len(offersOf(t, rows[0])) == 0 {
			t.Errorf("rows = %v; the test no longer reaches offers_max_grade and offers", rows)
		}
		for _, hidden := range append([]string{"M-journalname"}, hiddenOfOther...) {
			if strings.Contains(text, hidden) {
				t.Errorf("the answer holds %s, which no field shows", hidden)
			}
		}
	})

	t.Run("short", func(t *testing.T) {
		text, got := answerTo(t, &fakeTracker{engineers: v}, engineers, map[string]any{})
		onlyListed(t, text, withoutWarnings(t, got), engineersFields, map[string]string{
			"M-name": "engineers[].name", "M-othername": "engineers[].name", "M-stage": "engineers[].status", "M-otherstage": "engineers[].status",
			"M-system": "engineers[].system", "M-unsure": "engineers[].unsure",
		})
		for _, hidden := range append([]string{"M-journalname", "M-body", "M-base", "M-howfound", "M-howinvited", "M-howunlocked", "M-howraised"}, hiddenOfOther...) {
			if strings.Contains(text, hidden) {
				t.Errorf("the answer holds %s, which no field shows", hidden)
			}
		}
	})
}

// TestEngineersOffersReadAs checks offers_read_as: the English name of the kind
// of module offers was read as, given whenever the call gives offers, also with
// no engineer listed and with the player's progress not known.
func TestEngineersOffersReadAs(t *testing.T) {
	unknown := engineersView()
	unknown.Engineers = commander.Engineers{Known: commander.NotInJournals}
	for _, c := range []struct {
		name string
		v    commander.EngineersView
		args map[string]any
		want any // nil for none given
		none bool
	}{
		{"generator", engineersView(), map[string]any{"offers": "generator"}, "Shield Generator", false},
		{"weapon_which_no_engineer_offers", engineersView(), map[string]any{"offers": "weapon"}, "Experimental Weapon Stabiliser", true},
		{"a_full_name", engineersView(), map[string]any{"offers": "frame shift drive"}, "Frame Shift Drive", false},
		{"no_offers", engineersView(), map[string]any{}, nil, false},
		{"progress_not_known", unknown, map[string]any{"offers": "generator"}, "Shield Generator", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, got := answerTo(t, &fakeTracker{engineers: c.v}, engineers, c.args)
			if readAs, given := got["offers_read_as"]; readAs != c.want || given != (c.want != nil) {
				t.Errorf("offers_read_as = %v, given %v; want %v", readAs, given, c.want)
			}
			if n := len(rowsOf(t, got, "engineers")); (n == 0) != c.none {
				t.Errorf("%d engineers listed, want none %v", n, c.none)
			}
		})
	}
}
