package journal

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// materialsOf decodes a line that must give exactly one MaterialsChanged
// among its events, and returns it.
func materialsOf(t *testing.T, line string) commander.MaterialsChanged {
	t.Helper()
	events, known, ok := decodeLine([]byte(line))
	if !known || !ok {
		t.Fatalf("decodeLine: known=%v ok=%v, want true true, for %s", known, ok, line)
	}
	var out []commander.MaterialsChanged
	for _, e := range events {
		if m, isMaterials := e.(commander.MaterialsChanged); isMaterials {
			out = append(out, m)
		}
	}
	if len(out) != 1 {
		t.Fatalf("decodeLine gave %d MaterialsChanged among %d events, want 1, for %s", len(out), len(events), line)
	}
	return out[0]
}

// TestMissionsLineEndsTheLoginWhateverItsLists checks that a Missions line
// is always decoded, so that it always ends the login, and that its lists
// are given only when it holds all three and each mission has its id: a
// line whose lists cannot be read changes no mission.
func TestMissionsLineEndsTheLoginWhateverItsLists(t *testing.T) {
	for name, line := range map[string]string{
		"no_active_list":         journaltest.Missions{Omit: []string{"Active"}}.Line(),
		"no_failed_list":         journaltest.Missions{Omit: []string{"Failed"}}.Line(),
		"no_complete_list":       journaltest.Missions{Omit: []string{"Complete"}}.Line(),
		"a_mission_with_no_id":   journaltest.Missions{Active: []journaltest.ListedMission{{MissionID: 1}, {Omit: []string{"MissionID"}}}}.Line(),
		"a_null_mission":         `{ "timestamp":"2026-12-01T18:00:00Z", "event":"Missions", "Active":[ null ], "Failed":[], "Complete":[] }`,
		"a_list_that_is_no_list": `{ "timestamp":"2026-12-01T18:00:00Z", "event":"Missions", "Active":{}, "Failed":[], "Complete":[] }`,
		"an_id_as_text":          `{ "timestamp":"2026-12-01T18:00:00Z", "event":"Missions", "Active":[ { "MissionID":"7" } ], "Failed":[], "Complete":[] }`,
		"seconds_with_a_fraction": `{ "timestamp":"2026-12-01T18:00:00Z", "event":"Missions", "Active":[ { "MissionID":7, "Expires":1.5 } ], ` +
			`"Failed":[], "Complete":[] }`,
		"a_null_list": `{ "timestamp":"2026-12-01T18:00:00Z", "event":"Missions", "Active":null, "Failed":[], "Complete":[] }`,
	} {
		t.Run(name, func(t *testing.T) {
			got, ok := decodeOne(t, line).(commander.LoginListsArrived)
			if !ok || got.Missions.Given || !reflect.DeepEqual(got.Missions, commander.Opt[commander.MissionLists]{}) {
				t.Errorf("decoded %+v, want the login's end with no lists", got)
			}
		})
	}
	if _, _, ok := decodeLine([]byte(journaltest.Missions{Omit: []string{"timestamp"}}.Line())); ok {
		t.Error("a Missions line with no time was kept")
	}
	// Each entry keeps its id; a name or seconds left it lacks is not given.
	got := decodeOne(t, journaltest.Missions{Complete: []journaltest.ListedMission{{MissionID: 9, Omit: []string{"Name", "Expires"}}}}.Line()).(commander.LoginListsArrived)
	if want := (commander.MissionLists{Active: []commander.ListedMission{}, Failed: []commander.ListedMission{},
		Complete: []commander.ListedMission{{ID: 9}}}); !got.Missions.Given || !reflect.DeepEqual(got.Missions.Value, want) {
		t.Errorf("an entry with only its id = %+v, want %+v", got.Missions, want)
	}
}

// TestMissionCompletedGivesItsMaterialsWithOrWithoutAnID checks the two
// events of a MissionCompleted line: the materials alone when the line has
// no id, the end alone when it rewards none, and both otherwise, the
// materials first.
func TestMissionCompletedGivesItsMaterialsWithOrWithoutAnID(t *testing.T) {
	stamp := commander.Stamp{At: journaltest.DefaultTime}
	reward := commander.MaterialsChanged{Stamp: stamp, Changes: []commander.MaterialAmount{{Name: "dataminedwake", Count: 3}}}
	ended := commander.MissionEnded{Stamp: stamp, ID: journaltest.DefaultMissionID, How: commander.MissionWasCompleted}
	for name, tc := range map[string]struct {
		line string
		want []commander.Event
	}{
		"both":              {journaltest.MissionCompleted{}.Line(), []commander.Event{reward, ended}},
		"no_id":             {journaltest.MissionCompleted{Omit: []string{"MissionID"}}.Line(), []commander.Event{reward}},
		"no_materials":      {journaltest.MissionCompleted{Omit: []string{"MaterialsReward"}}.Line(), []commander.Event{ended}},
		"an_empty_reward":   {journaltest.MissionCompleted{MaterialsReward: []journaltest.Material{}}.Line(), []commander.Event{ended}},
		"neither_id_nor_it": {journaltest.MissionCompleted{Omit: []string{"MissionID", "MaterialsReward"}}.Line(), nil},
	} {
		t.Run(name, func(t *testing.T) {
			got, known, ok := decodeLine([]byte(tc.line))
			if !known || !ok || !reflect.DeepEqual(got, tc.want) {
				t.Errorf("known=%v ok=%v\n%+v\nwant\n%+v", known, ok, got, tc.want)
			}
		})
	}
	for name, line := range map[string]string{
		"an_id_as_text":         `{ "timestamp":"2026-12-01T18:00:00Z", "event":"MissionCompleted", "MissionID":"7" }`,
		"a_reward_with_no_name": journaltest.MissionCompleted{MaterialsReward: []journaltest.Material{{Count: 2, Omit: []string{"Name"}}}}.Line(),
	} {
		if events, _, ok := decodeLine([]byte(line)); ok || events != nil {
			t.Errorf("%s: kept, want the line dropped", name)
		}
	}
}

// TestMissionAcceptedShapes checks what an acceptance keeps of the shapes the
// game writes: a delivery with no kill keys, and an expiry in another zone,
// kept in UTC.
func TestMissionAcceptedShapes(t *testing.T) {
	got := decodeOne(t, journaltest.MissionAccepted{}.Line()).(commander.MissionAccepted)
	if got.KillCount.Given || got.TargetType.Given || got.TargetFaction.Given || got.DestinationSettlement.Given {
		t.Errorf("a delivery = %+v, want no kill keys and no settlement", got)
	}
	if want := journaltest.DefaultTime.Add(journaltest.DefaultMissionLength); got.Expiry != commander.Some(want) {
		t.Errorf("expiry = %v, want %v", got.Expiry, want)
	}
	line := `{ "timestamp":"2026-12-01T18:00:00Z", "event":"MissionAccepted", "MissionID":7, "Expiry":"2026-12-03T14:00:00+02:00" }`
	if e := decodeOne(t, line).(commander.MissionAccepted).Expiry; e.Value != time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC) || e.Value.Location() != time.UTC {
		t.Errorf("an expiry with a zone = %v, want it in UTC", e)
	}
	none := decodeOne(t, journaltest.MissionAccepted{Omit: []string{"Expiry", "Reward", "Wing"}}.Line()).(commander.MissionAccepted)
	if none.Expiry.Given || none.Reward.Given || none.Wing.Given || !none.Expiry.Value.IsZero() {
		t.Errorf("an acceptance with no expiry, reward or wing = %+v", none)
	}
}

// TestNamesOfPilotsAreNeverDecoded checks that no field that can hold a
// pilot's name reaches an event: a marker written into each such field of a
// line the reader decodes is found in no event it gives.
func TestNamesOfPilotsAreNeverDecoded(t *testing.T) {
	const marker = "MARKERPILOTNAME"
	for _, tc := range []struct {
		name string
		line string
	}{
		{"mission_target", journaltest.MissionAccepted{Target: marker, TargetFaction: "Made Up Pirates", KillCount: 1}.Line()},
		{"killer_name", strings.Replace(journaltest.Died{}.Line(), "Made Up Killer", marker, 1)},
		{"bounty_target", journaltest.Bounty{Target: marker}.Line()},
		{"bounty_pilot_name", journaltest.Bounty{PilotName: marker}.Line()},
		{"bounty_target_of_its_other_shape", journaltest.FactionBounty{Target: marker}.Line()},
		{"commit_crime_victim", journaltest.CommitCrime{Victim: marker, VictimLocalised: marker, Bounty: 200,
			Faction: journaltest.DefaultCrimeFaction, Jurisdictions: []journaltest.Jurisdiction{{Bounty: 200}}}.Line()},
		{"a_jurisdiction_of_another_type", journaltest.CommitCrime{Jurisdictions: []journaltest.Jurisdiction{
			{Type: "MadeUpType", Name: marker, NameLocalised: marker, Bounty: 200},
			{Type: journaltest.Empty, Name: marker, Fine: 100},
			{Name: "$faction_" + marker + ";", Omit: []string{"Type"}},
		}}.Line()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(tc.line, marker) {
				t.Fatalf("the line does not hold the marker: %s", tc.line)
			}
			events, known, ok := decodeLine([]byte(tc.line))
			if !known || !ok || len(events) == 0 {
				t.Fatalf("known=%v ok=%v and %d events, want the line decoded", known, ok, len(events))
			}
			for _, e := range events {
				if text := strings.Join(stringsOf(reflect.ValueOf(e)), "\x00"); strings.Contains(text, marker) {
					t.Errorf("%T holds the pilot's name", e)
				}
			}
		})
	}
}

// stringsOf returns every string a value holds, however deep.
func stringsOf(v reflect.Value) []string {
	switch v.Kind() {
	case reflect.String:
		return []string{v.String()}
	case reflect.Struct:
		var out []string
		for i := range v.NumField() {
			out = append(out, stringsOf(v.Field(i))...)
		}
		return out
	case reflect.Slice, reflect.Array:
		var out []string
		for i := range v.Len() {
			out = append(out, stringsOf(v.Index(i))...)
		}
		return out
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return nil
		}
		return stringsOf(v.Elem())
	case reflect.Map:
		var out []string
		iter := v.MapRange()
		for iter.Next() {
			out = append(out, stringsOf(iter.Key())...)
			out = append(out, stringsOf(iter.Value())...)
		}
		return out
	}
	return nil
}

// TestTrackerMissionsOnAFolder runs the missions question on folders written
// as the game writes them: the acceptance in an older file, a login whose
// list names it and a mission no file holds, then a redirect home.
func TestTrackerMissionsOnAFolder(t *testing.T) {
	day1 := clock(2026, 12, 1, 12, 0)
	day2 := clock(2026, 12, 2, 12, 0)
	now := day2.Add(time.Hour)
	f := journaltest.New(t)
	f.Journal(journaltest.Name(day1, 1), append(append([]string{header(day1)}, loginBlock(day1, "Sol")...),
		journaltest.MissionAccepted{At: day1.Add(time.Minute), MissionID: 1, Expiry: day2.Add(48 * time.Hour)}.Line(),
		journaltest.Shutdown{At: day1.Add(time.Hour)}.Line())...)
	f.Journal(journaltest.Name(day2, 1), header(day2),
		journaltest.Commander{At: day2}.Line(),
		journaltest.LoadGame{At: day2}.Line(),
		journaltest.Location{At: day2, StarSystem: "Wolf 359", Docked: true, StationName: "Made Up Port"}.Line(),
		journaltest.Missions{At: day2, Active: []journaltest.ListedMission{{MissionID: 1, Expires: 3600}, {MissionID: 2, Expires: 7200}}}.Line(),
		journaltest.MissionRedirected{At: day2.Add(time.Minute), MissionID: 1}.Line(),
	)
	v, err := trackerOn(f, now).Missions(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	m := v.Missions
	if m.Known != commander.KnownYes || m.Total != 2 || !m.ListedAt.Equal(day2) || v.Counts.FilesWalked != 2 {
		t.Fatalf("missions = %+v after %d files, want two, as of the newest list, after both files", m, v.Counts.FilesWalked)
	}
	if ids := []commander.MissionID{m.Rows[0].ID, m.Rows[1].ID}; !slices.Equal(ids, []commander.MissionID{2, 1}) {
		t.Errorf("order = %v, want the stub 2, expiring first, then 1", ids)
	}
	stub, held := m.Rows[0], m.Rows[1]
	if stub.Details != commander.NotInJournals || stub.Status != commander.MissionIsActive || stub.Expires != commander.Some(day2.Add(2*time.Hour)) {
		t.Errorf("stub = %+v, want active, expiring two hours after the list, with no details", stub)
	}
	if held.Details != commander.KnownYes || held.Status != commander.MissionIsReadyToHandIn ||
		held.OriginSystem != commander.Some("Sol") || held.OriginStation != commander.Some(journaltest.DefaultStation) ||
		held.Title != commander.Some(journaltest.DefaultMissionTitle) || held.Expires != commander.Some(day2.Add(48*time.Hour)) {
		t.Errorf("mission = %+v, want the older file's details, redirected home", held)
	}
	if !slices.Contains(v.Warnings, commander.Warning{Kind: commander.WarnMissionWithoutDetails, Count: 1}) {
		t.Errorf("warnings = %+v, want one for the stub", v.Warnings)
	}
}
