package statetools_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// missions is the tool's name, as a client calls it.
const missions = "missions"

// The made-up times of a missions view.
var (
	missionsListedAt = fixedNow.Add(-3 * time.Hour)
	acceptedAt       = fixedNow.Add(-2 * time.Hour)
)

// deliveryMission is a mission whose details are known: a delivery of 20
// units of Gold from Abraham Lincoln to Miller Depot, which expires in two
// days. Every value is made up.
func deliveryMission() commander.Mission {
	return commander.Mission{
		ID: 101, Name: commander.Some("Mission_Delivery"), Title: commander.Some("Deliver 20 units of Gold"),
		Status: commander.MissionIsActive, Details: commander.KnownYes,
		AcceptedAt: commander.Some(acceptedAt), Expires: commander.Some(fixedNow.Add(48 * time.Hour)),
		Faction:      commander.Some("Made Up Faction"),
		OriginSystem: commander.Some("Sol"), OriginStation: commander.Some("Abraham Lincoln"),
		DestinationSystem: commander.Some("Barnard's Star"), DestinationStation: commander.Some("Miller Depot"),
		Reward: commander.Some(int64(50000)), Commodity: commander.Some("$Gold_Name;"), CommodityName: commander.Some("Gold"),
		Count: commander.Some(20), Wing: commander.Some(false),
	}
}

// missionsView is a view of the rows given, every part known.
func missionsView(rows ...commander.Mission) commander.MissionsView {
	return commander.MissionsView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 30, FilesWalked: 2}},
		Missions: commander.Missions{
			Known: commander.KnownYes, ListedAt: missionsListedAt, Rows: rows, Total: len(rows),
		},
	}
}

// missionWith returns m changed by change.
func missionWith(m commander.Mission, change func(*commander.Mission)) commander.Mission {
	change(&m)
	return m
}

func TestMissionsBuildsOutput(t *testing.T) {
	t.Run("active", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{missions: missionsView(deliveryMission())}, missions, map[string]any{})
		rows := rowsOf(t, got, "missions")
		if len(rows) != 1 {
			t.Fatalf("missions = %v, want one row", rows)
		}
		want := map[string]any{
			"name": "Deliver 20 units of Gold", "status": "active", "faction": "Made Up Faction",
			"accepted_at": timestamp(acceptedAt), "expires_at": timestamp(fixedNow.Add(48 * time.Hour)),
			"origin_system": "Sol", "origin_station": "Abraham Lincoln",
			"destination_system": "Barnard's Star", "destination_station": "Miller Depot",
			"reward_cr": 50000.0, "commodity": "Gold", "count": 20.0, "wing": false, "details_known": true,
		}
		if !reflect.DeepEqual(rows[0], want) {
			t.Errorf("row = %v\nwant %v", rows[0], want)
		}
		if got["list_as_of"] != timestamp(missionsListedAt) || got["total"] != 1.0 {
			t.Errorf("list_as_of %v, total %v; want the list's time and 1", got["list_as_of"], got["total"])
		}
		if _, ok := got["left_out"]; ok {
			t.Errorf("left_out is given with nothing left out: %v", got["left_out"])
		}
		if len(notKnownParts(t, got)) != 0 || len(warningsOf(t, got)) != 0 {
			t.Errorf("not_known %v, warnings %v; want neither", got["not_known"], got["warnings"])
		}
	})

	t.Run("ready_to_hand_in", func(t *testing.T) {
		m := missionWith(deliveryMission(), func(m *commander.Mission) {
			m.Status = commander.MissionIsReadyToHandIn
			m.DestinationSystem, m.DestinationStation = m.OriginSystem, m.OriginStation
		})
		_, got := answerTo(t, &fakeTracker{missions: missionsView(m)}, missions, map[string]any{})
		row := rowsOf(t, got, "missions")[0]
		if row["status"] != "ready_to_hand_in" || row["destination_station"] != "Abraham Lincoln" {
			t.Errorf("row = %v, want ready to hand in at its origin", row)
		}
	})

	t.Run("expired", func(t *testing.T) {
		m := missionWith(deliveryMission(), func(m *commander.Mission) {
			m.Status = commander.MissionIsExpired
			m.Expires = commander.Some(fixedNow.Add(-time.Hour))
		})
		_, got := answerTo(t, &fakeTracker{missions: missionsView(m)}, missions, map[string]any{})
		row := rowsOf(t, got, "missions")[0]
		if row["status"] != "expired" || row["expires_at"] != timestamp(fixedNow.Add(-time.Hour)) || row["details_known"] != true {
			t.Errorf("row = %v, want expired an hour ago, with its details", row)
		}
	})

	t.Run("failed", func(t *testing.T) {
		m := missionWith(deliveryMission(), func(m *commander.Mission) { m.Status = commander.MissionIsFailed })
		_, got := answerTo(t, &fakeTracker{missions: missionsView(m)}, missions, map[string]any{})
		if row := rowsOf(t, got, "missions")[0]; row["status"] != "failed" {
			t.Errorf("row = %v, want failed", row)
		}
	})

	t.Run("stub_with_a_title", func(t *testing.T) {
		stub := commander.Mission{
			ID: 103, Name: commander.Some("Mission_Courier"), Title: commander.Some("Made Up Courier Title"),
			Status: commander.MissionIsActive, Details: commander.NotInJournals,
		}
		_, got := answerTo(t, &fakeTracker{missions: missionsView(stub)}, missions, map[string]any{})
		row := rowsOf(t, got, "missions")[0]
		if row["name"] != "Made Up Courier Title" || row["details_known"] != false {
			t.Errorf("stub with a title = %v, want the title as its name and details_known false", row)
		}
	})

	t.Run("stub_without_details", func(t *testing.T) {
		expires := fixedNow.Add(24 * time.Hour)
		for _, k := range []commander.Known{commander.NotInJournals, commander.BeyondLookBack} {
			stub := commander.Mission{
				ID: 102, Name: commander.Some("Mission_Courier"), Status: commander.MissionIsActive,
				Details: k, Expires: commander.Some(expires),
			}
			v := missionsView(stub)
			v.Warnings = []commander.Warning{{Kind: commander.WarnMissionWithoutDetails, Count: 1}}
			_, got := answerTo(t, &fakeTracker{missions: v}, missions, map[string]any{})
			row := rowsOf(t, got, "missions")[0]
			if len(row) != 5 || row["name"] != "Mission_Courier" || row["status"] != "active" ||
				row["expires_at"] != timestamp(expires) || row["details_known"] != false {
				t.Errorf("%v: stub = %v, want its code as its name, its status and expiry, details_known false and why, and nothing else", k, row)
			}
			if why, _ := row["details_missing_because"].(string); why == "" {
				t.Errorf("%v: stub = %v, want why its details are missing", k, row)
			}
			if ws := warningsOf(t, got); len(ws) != 1 || !strings.Contains(ws[0], "expiry alone") {
				t.Errorf("%v: warnings = %q, want the one for a mission without details", k, ws)
			}
		}
		// The reason a stub gives is the walk's.
		_, got := answerTo(t, &fakeTracker{missions: missionsView(commander.Mission{ID: 103, Status: commander.MissionIsActive, Details: commander.BeyondLookBack})}, missions, map[string]any{})
		if why := rowsOf(t, got, "missions")[0]["details_missing_because"].(string); !strings.Contains(why, "older files are not read") {
			t.Errorf("details_missing_because = %q, want the look-back's reason", why)
		}
		// A failed stub whose acceptance was not looked for says so, and not
		// that its acceptance is in no file.
		failed := commander.Mission{ID: 104, Status: commander.MissionIsFailed, Details: commander.NotLookedFor}
		_, got = answerTo(t, &fakeTracker{missions: missionsView(failed)}, missions, map[string]any{})
		row := rowsOf(t, got, "missions")[0]
		why, _ := row["details_missing_because"].(string)
		if row["details_known"] != false || !strings.Contains(why, "listed the mission as failed") || !strings.Contains(why, "not searched") {
			t.Errorf("failed stub = %v, want details_known false and that its acceptance was not searched for", row)
		}
	})

	t.Run("delivery_progress", func(t *testing.T) {
		m := missionWith(deliveryMission(), func(m *commander.Mission) {
			m.Collected, m.Delivered, m.TotalToDeliver = commander.Some(20), commander.Some(5), commander.Some(20)
		})
		_, got := answerTo(t, &fakeTracker{missions: missionsView(m)}, missions, map[string]any{})
		row := rowsOf(t, got, "missions")[0]
		if row["collected"] != 20.0 || row["delivered"] != 5.0 || row["count"] != 20.0 {
			t.Errorf("row = %v, want 20 collected and 5 delivered of 20", row)
		}

		// A kill mission: its kills and target, its code when no name.
		kill := commander.Mission{
			ID: 104, Name: commander.Some("Mission_Massacre"), Status: commander.MissionIsActive, Details: commander.KnownYes,
			AcceptedAt: commander.Some(acceptedAt), KillCount: commander.Some(12),
			TargetType: commander.Some("$MissionUtil_FactionTag_Pirate;"), TargetFaction: commander.Some("Made Up Pirates"),
			DestinationSystem: commander.Some("Alpha Centauri"), DestinationSettlement: commander.Some("Made Up Settlement"),
			Wing: commander.Some(true),
		}
		_, got = answerTo(t, &fakeTracker{missions: missionsView(kill)}, missions, map[string]any{})
		row = rowsOf(t, got, "missions")[0]
		if row["name"] != "Mission_Massacre" || row["kill_count"] != 12.0 || row["target_type"] != "$MissionUtil_FactionTag_Pirate;" ||
			row["target_faction"] != "Made Up Pirates" || row["destination_settlement"] != "Made Up Settlement" || row["wing"] != true {
			t.Errorf("kill mission = %v, want its code, kills, target and settlement", row)
		}
		for _, absent := range []string{"expires_at", "commodity", "count", "collected", "delivered", "reward_cr"} {
			if _, ok := row[absent]; ok {
				t.Errorf("kill mission has a %s it was not given: %v", absent, row)
			}
		}
	})

	t.Run("no_missions", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{missions: missionsView()}, missions, map[string]any{})
		if rows := rowsOf(t, got, "missions"); len(rows) != 0 {
			t.Errorf("missions = %v, want an empty list", rows)
		}
		if got["total"] != 0.0 || got["list_as_of"] != timestamp(missionsListedAt) || len(notKnownParts(t, got)) != 0 {
			t.Errorf("total %v, list_as_of %v, not_known %v; want 0, the list's time and nothing missing: no mission is an answer",
				got["total"], got["list_as_of"], got["not_known"])
		}
	})

	t.Run("list_not_read_yet", func(t *testing.T) {
		for _, k := range []commander.Known{commander.NotInJournals, commander.BeyondLookBack, commander.NotWrittenYet} {
			v := commander.MissionsView{Meta: commander.Meta{TakenAt: fixedNow, Game: commander.GameIsStarting}, Missions: commander.Missions{Known: k}}
			_, got := answerTo(t, &fakeTracker{missions: v}, missions, map[string]any{})
			if rows := rowsOf(t, got, "missions"); len(rows) != 0 {
				t.Errorf("%v: missions = %v, want an empty list", k, rows)
			}
			for _, absent := range []string{"list_as_of", "total", "left_out"} {
				if _, ok := got[absent]; ok {
					t.Errorf("%v: %s is given", k, absent)
				}
			}
			if e := notKnownEntry(t, got, "missions"); e["why"] == "" || e["how_to_get_it"] == "" {
				t.Errorf("%v: not_known = %v, want why and how to get the missions", k, e)
			}
		}
	})

	t.Run("more_than_the_row_limit", func(t *testing.T) {
		rows := make([]commander.Mission, commander.MaxMissionRows)
		for i := range rows {
			rows[i] = missionWith(deliveryMission(), func(m *commander.Mission) { m.ID = commander.MissionID(200 + i) })
		}
		v := missionsView(rows...)
		v.Missions.Total, v.Missions.LeftOut = commander.MaxMissionRows+7, 7
		_, got := answerTo(t, &fakeTracker{missions: v}, missions, map[string]any{})
		if n := len(rowsOf(t, got, "missions")); n != commander.MaxMissionRows {
			t.Errorf("the answer lists %d missions, want %d", n, commander.MaxMissionRows)
		}
		if got["total"] != float64(commander.MaxMissionRows+7) || got["left_out"] != 7.0 {
			t.Errorf("total %v, left_out %v; want %d and 7", got["total"], got["left_out"], commander.MaxMissionRows+7)
		}
	})
}

// TestMissionsDescriptionSaysWhatItsStatusesMean checks that the
// description names every status of commander's closed list, says what each
// means, and that expired is the server reading the clock.
func TestMissionsDescriptionSaysWhatItsStatusesMean(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{missions: missionsView(deliveryMission())})
	d := strings.ToLower(listedTool(t, cs, missions).Description)
	meanings := map[commander.MissionStatus]string{
		commander.MissionIsActive:        "active, still to be done",
		commander.MissionIsReadyToHandIn: "ready_to_hand_in, done, because the mission now sends the player back to where it was taken",
		commander.MissionIsFailed:        "failed, as the game listed it",
		commander.MissionIsExpired:       "expired, past its expires_at by the server's reading of the clock, which the game may not have said yet",
	}
	for _, s := range commander.AllMissionStatuses() {
		want, ok := meanings[s]
		if !ok {
			t.Errorf("status %q has no meaning in this test: say what it means in the description, then here", s)
			continue
		}
		if !strings.Contains(d, want) {
			t.Errorf("description does not say what %s means: want %q", s, want)
		}
	}
}

// largestMissions is the most missions an answer lists, every name long and
// every part given, with every warning.
func largestMissions(t *testing.T) {
	rows := make([]commander.Mission, commander.MaxMissionRows)
	long := commander.Some(longText(60))
	for i := range rows {
		rows[i] = commander.Mission{
			ID: commander.MissionID(1<<63 + uint64(i)), Name: long, Title: commander.Some(longText(100)),
			Status: commander.MissionIsReadyToHandIn, Details: commander.KnownYes,
			AcceptedAt: commander.Some(acceptedAt), Expires: commander.Some(fixedNow),
			Faction: long, OriginSystem: long, OriginStation: long,
			DestinationSystem: long, DestinationStation: long, DestinationSettlement: long,
			Reward: commander.Some(int64(1<<63 - 1)), Commodity: long, CommodityName: long, Count: commander.Some(999999999),
			Collected: commander.Some(999999999), Delivered: commander.Some(999999999), TotalToDeliver: commander.Some(999999999),
			KillCount: commander.Some(999999999), TargetType: long, TargetTypeName: long, TargetFaction: long,
			Wing: commander.Some(false),
		}
	}
	v := missionsView(rows...)
	v.Missions.Total, v.Missions.LeftOut = 999999999, 999999999-commander.MaxMissionRows
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	text, got := answerTo(t, &fakeTracker{missions: v}, missions, map[string]any{})
	if n := len(rowsOf(t, got, "missions")); n != commander.MaxMissionRows {
		t.Fatalf("the answer lists %d missions, want %d", n, commander.MaxMissionRows)
	}
	fitsBudget(t, text)
}

// missionsFields are the property paths missions may answer with.
var missionsFields = append([]string{
	"list_as_of", "missions", "missions[]", "total", "left_out",
	"missions[].name", "missions[].status", "missions[].faction", "missions[].accepted_at", "missions[].expires_at",
	"missions[].origin_system", "missions[].origin_station",
	"missions[].destination_system", "missions[].destination_station", "missions[].destination_settlement",
	"missions[].reward_cr", "missions[].commodity", "missions[].count", "missions[].collected", "missions[].delivered",
	"missions[].kill_count", "missions[].target_type", "missions[].target_faction", "missions[].wing",
	"missions[].details_known", "missions[].details_missing_because",
}, envelopeFields...)

// onlyListedMissions fills a missions view with a marker in every text it
// can hold, and checks that the answer holds only missions' fields, each
// marker only where its field goes. A mission's code and the codes of its
// commodity and target are shown only when the game gave no name, so a
// second row, with no names, carries them.
func onlyListedMissions(t *testing.T) {
	m := func(f string) commander.Opt[string] { return commander.Some("M-" + f) }
	named := commander.Mission{
		ID: 9101, Name: m("code"), Title: m("title"), Status: "M-status", Details: commander.KnownYes,
		AcceptedAt: commander.Some(acceptedAt), Expires: commander.Some(fixedNow), Faction: m("faction"),
		OriginSystem: m("originsystem"), OriginStation: m("originstation"),
		DestinationSystem: m("destsystem"), DestinationStation: m("deststation"), DestinationSettlement: m("destsettlement"),
		Reward: commander.Some(int64(9102)), Commodity: m("commoditycode"), CommodityName: m("commodityname"), Count: commander.Some(9103),
		Collected: commander.Some(9104), Delivered: commander.Some(9105), TotalToDeliver: commander.Some(9106),
		KillCount: commander.Some(9107), TargetType: m("targetcode"), TargetTypeName: m("targetname"), TargetFaction: m("targetfaction"),
		Wing: commander.Some(true),
	}
	unnamed := named
	unnamed.ID, unnamed.Title, unnamed.CommodityName, unnamed.TargetTypeName = 9108, commander.Some(""), commander.Some(""), commander.Some("")
	unnamed.Name, unnamed.Commodity, unnamed.TargetType = m("othercode"), m("othercommoditycode"), m("othertargetcode")
	v := missionsView(named, unnamed)
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	requireEveryStringMarked(t, reflect.ValueOf(named), "Mission")

	text, got := answerTo(t, &fakeTracker{missions: v}, missions, map[string]any{})
	onlyListed(t, text, got, missionsFields, map[string]string{
		"M-status": "missions[].status", "M-title": "missions[].name", "M-othercode": "missions[].name",
		"M-faction": "missions[].faction", "M-originsystem": "missions[].origin_system", "M-originstation": "missions[].origin_station",
		"M-destsystem": "missions[].destination_system", "M-deststation": "missions[].destination_station",
		"M-destsettlement": "missions[].destination_settlement",
		"M-commodityname":  "missions[].commodity", "M-othercommoditycode": "missions[].commodity",
		"M-targetname": "missions[].target_type", "M-othertargetcode": "missions[].target_type",
		"M-targetfaction": "missions[].target_faction",
	})
	for _, n := range []int{9101, 9106, 9108} {
		if strings.Contains(text, fmt.Sprint(n)) {
			t.Errorf("the answer holds %d, the mission's id or the total to deliver, which no field shows", n)
		}
	}
}

// missionsDescriptionRules checks what missions' description must say.
func missionsDescriptionRules(t *testing.T) {
	descriptionRules(t, &fakeTracker{missions: missionsView(deliveryMission())}, missions,
		"Lists the missions the player has taken in Elite Dangerous",
		"its status", "where it sends the player", "when it expires", // what it answers
		"journal files on this pc", "changes nothing", "calls no outside service", // what it reads
		"the line the game wrote when it was accepted", "accepted longer ago than the journal files reach", // where the details come from
		"details_known false", "details_missing_because",
		"active", "ready_to_hand_in", "failed", "expired", "the server's reading of the clock", // the statuses
		"back to where it was taken",
		"passengers are not described",
		fmt.Sprintf("at most %d missions", commander.MaxMissionRows), // the limit, from commander
		"as_of is the time of the newest journal line",
	)
}
