package searchtools_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// This file holds the tests of what find_stations takes, shows and says of a
// station's government, type, prohibited goods and record time.

// The refusals of the searches' own rules of updated_after, for a value v.
func updatedAfterNotATime(v string) string {
	return `The argument updated_after has the value "` + v + `", which is not a time this tool reads. ` +
		"Give a time with its zone, for example 2026-12-09T07:00:00Z, or a date, for example 2026-12-09, and call again."
}

func updatedAfterLater(v string) string {
	return `The argument updated_after has the value "` + v + `", which is later than now, so no record can have been updated since. ` +
		"Give an earlier time, or leave updated_after out, and call again."
}

func TestFindStationsUpdatedAfter(t *testing.T) {
	refusals := []struct {
		name, value, want string
	}{
		{"not_a_time", "yesterday", updatedAfterNotATime("yesterday")},
		// A time must carry its zone: one without it is no time this tool
		// reads, rather than one read in a zone the caller did not mean.
		{"no_zone", "2026-12-09T07:00:00", updatedAfterNotATime("2026-12-09T07:00:00")},
		{"in_the_future", "3311-03-14T12:00:01Z", updatedAfterLater("3311-03-14T12:00:01Z")},
	}
	for _, c := range refusals {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeSearcher{page: solPage()}
			cs, logs := connect(t, fake, fixedNow)
			res := call(t, cs, map[string]any{"reference_system": "Sol", "updated_after": c.value})
			if got := errorResultText(t, res); got != c.want {
				t.Errorf("refusal = %q\nwant      %q", got, c.want)
			}
			if got := fake.startsOf(); len(got) != 0 {
				t.Errorf("the searcher was asked %v, want nothing", got)
			}
			if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["level"] != "INFO" {
				t.Errorf("log lines = %v, want one at info level", recs)
			}
		})
	}

	t.Run("refused_before_anything_is_read", func(t *testing.T) {
		for _, c := range refusals {
			f, player := answering(playerHome), atHome()
			cs, _ := connectWithPlayer(t, f, fixedNow, player.system)
			res := call(t, cs, map[string]any{"updated_after": c.value})
			if got := errorResultText(t, res); got != c.want {
				t.Errorf("refusal = %q\nwant      %q", got, c.want)
			}
			if n := player.callCount(); n != 0 {
				t.Errorf("with %q the player's system was asked for %d times, want never", c.value, n)
			}
			if got := f.startsOf(); len(got) != 0 {
				t.Errorf("with %q the searcher was asked %v, want nothing", c.value, got)
			}
		}
	})

	t.Run("now_is_not_later_than_now", func(t *testing.T) {
		fake := &fakeSearcher{page: solPage()}
		cs, _ := connect(t, fake, fixedNow)
		mcptest.Answer(t, call(t, cs, map[string]any{"reference_system": "Sol", "updated_after": "3311-03-14T12:00:00Z"}))
		if got := fake.lastQuery(t).UpdatedAfter; !got.Equal(fixedNow) {
			t.Errorf("UpdatedAfter = %v, want %v", got, fixedNow)
		}
	})

	t.Run("blank_is_none", func(t *testing.T) {
		fake := &fakeSearcher{page: solPage()}
		cs, _ := connect(t, fake, fixedNow)
		mcptest.Answer(t, call(t, cs, map[string]any{"reference_system": "Sol", "updated_after": "  "}))
		if got := fake.lastQuery(t).UpdatedAfter; !got.IsZero() {
			t.Errorf("UpdatedAfter = %v, want none", got)
		}
	})

	t.Run("padded_date", func(t *testing.T) {
		fake := &fakeSearcher{page: solPage()}
		cs, _ := connect(t, fake, fixedNow)
		mcptest.Answer(t, call(t, cs, map[string]any{"reference_system": "Sol", "updated_after": " 2026-12-09 "}))
		want := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
		if got := fake.lastQuery(t).UpdatedAfter; !got.Equal(want) {
			t.Errorf("UpdatedAfter = %v, want %v", got, want)
		}
	})
}

func TestFindStationsRowFacts(t *testing.T) {
	cases := []struct {
		name    string
		station func(*search.Station)
		want    map[string]any // the row's value of each key; nil for absent
	}{
		{"government_and_allegiance", func(s *search.Station) {
			s.Government, s.Allegiance = search.GovernmentCriminal, search.AllegianceFederation
		}, map[string]any{"government": "criminal", "allegiance": "federation", "body": nil}},
		{"absent_when_not_given", func(*search.Station) {},
			map[string]any{"government": nil, "allegiance": nil, "body": nil}},
		{"body_on_a_surface", func(s *search.Station) {
			s.Planetary, s.Body, s.Type = true, "Example Body 1 a", "Planetary Port"
		}, map[string]any{"body": "Example Body 1 a"}},
		// A body the source gives for a station in space is not shown: the
		// text promises a body only with planetary true.
		{"no_body_in_space", func(s *search.Station) {
			s.Planetary, s.Body = false, "Example Body 1"
		}, map[string]any{"body": nil}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := solPage()
			c.station(&p.Stations[0])
			cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
			_, got := mcptest.Answer(t, call(t, cs, map[string]any{"reference_system": "Sol"}))
			row := got["stations"].([]any)[0].(map[string]any)
			for key, want := range c.want {
				v, present := row[key]
				switch {
				case want == nil && present:
					t.Errorf("%s = %v, want it absent", key, v)
				case want != nil && v != want:
					t.Errorf("%s = %v, want %v", key, v, want)
				}
			}
		})
	}
}

func TestFindStationsWidensNewFilters(t *testing.T) {
	cases := []struct {
		name     string
		args     map[string]any
		wantHint []string
		notHint  []string
	}{
		{
			name:     "government",
			args:     map[string]any{"government": []string{"criminal"}, "technology_broker": []string{"guardian"}},
			wantHint: []string{"allow more kinds of technology_broker; allow more governments or leave government out"},
			notHint:  []string{"station_types", "prohibited_commodity", "updated_after"},
		},
		{
			name:     "station_types",
			args:     map[string]any{"station_types": []string{"planetary_port"}},
			wantHint: []string{"allow more station_types or leave them out"},
			notHint:  []string{"government", "prohibited_commodity", "updated_after"},
		},
		{
			name:     "prohibited_commodity",
			args:     map[string]any{"prohibited_commodity": "Narcotics"},
			wantHint: []string{"leave prohibited_commodity out"},
			notHint:  []string{"government", "station_types", "updated_after"},
		},
		{
			name:     "updated_after",
			args:     map[string]any{"updated_after": "2026-12-09"},
			wantHint: []string{"give an earlier updated_after or leave it out"},
			notHint:  []string{"government", "station_types", "prohibited_commodity"},
		},
		{
			// A list that names every value, or a blank commodity, narrows
			// nothing, so there is nothing in it to widen.
			name: "all_governments_do_not_narrow",
			args: map[string]any{
				"government":             strs(search.AllGovernments()),
				"station_types":          strs(search.AllStationTypes()),
				"include_fleet_carriers": true, "include_settlements": true,
				"prohibited_commodity": "  ",
			},
			wantHint: []string{"no filter left to widen"},
			notHint:  []string{"government", "station_types", "prohibited_commodity"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			empty := search.StationPage{Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit}
			cs, _ := connect(t, &fakeSearcher{page: empty}, fixedNow)
			args := map[string]any{"reference_system": "Sol"}
			for k, v := range c.args {
				args[k] = v
			}
			_, got := mcptest.Answer(t, call(t, cs, args))
			hint, _ := got["hint"].(string)
			for _, w := range c.wantHint {
				if !strings.Contains(hint, w) {
					t.Errorf("hint %q does not say %q", hint, w)
				}
			}
			for _, w := range c.notHint {
				if strings.Contains(hint, w) {
					t.Errorf("hint %q mentions %q, which the search did not narrow", hint, w)
				}
			}
		})
	}
}

// The texts of find_stations' new arguments and row properties, word for
// word.
const (
	governmentText = "Governments of what controls the station, most often a minor faction; it must have one of them. " +
		"Each is Spansh's name for the government in lower case with _ for a space, but criminal, " +
		"which Spansh and the game's symbol still call Anarchy and the game has shown as Criminal since its update 4.5.0.0. " +
		"anarchy is no government here: in find_systems it is the security level of a system with no police. " +
		"find_systems and system_factions show Spansh's own word for a government, such as Anarchy."
	stationTypesText = "Types of station; the station must be of one of them. " +
		"Each is Spansh's name for the type, as a row's type gives it, in lower case with _ for a space, for example planetary_port for Planetary Port. " +
		"Fleet carriers and on-foot settlements are no types here: include_fleet_carriers adds carriers to the types given, " +
		"and include_settlements, in the tools that have it, adds settlements."
	prohibitedCommodityText = "A commodity the station must prohibit, by its name, for example Narcotics. " +
		"It is matched against Spansh's list of prohibited goods, ignoring case, spaces and punctuation; " +
		"a name the list lacks is refused, and the refusal gives the names to choose from. " +
		"Spansh lists prohibited goods for only some stations, so a station it leaves out may prohibit the commodity too. " +
		"A row does not list the goods a station prohibits."
	updatedAfterText = "Only stations whose record Spansh last updated at or after this time and no later than now, " +
		"so a record dated in the future is left out. " +
		"It is the time of the station's whole record, which a row of find_stations gives as updated_at; " +
		"the age of its market, shipyard or outfitting data is max_age_days', in the tools that have it. " +
		"Give a time with its zone, for example 2026-12-09T07:00:00Z, " +
		"or a date, for example 2026-12-09, read as the start of that day in UTC. A time later than now is refused."
	rowGovernmentText = "The government of what controls the station, most often a minor faction, in the words of the input's government: " +
		"criminal for what Spansh calls Anarchy. Absent when Spansh gives none, or gives one this server does not know."
	rowAllegianceText = "The allegiance of what controls the station, most often a minor faction, in the words of find_systems' allegiance. " +
		"Absent when Spansh gives none, as it does for nearly every station of an independent faction, " +
		"so an absent allegiance does not mean there is none; absent too when Spansh gives one this server does not know."
	rowBodyText = "The body a station on a planet's surface is on, by Spansh's name for it. " +
		"Present only when planetary is true and Spansh names the body; Spansh has been seen to name no body for a station in space."
)

func TestFindStationsNewTexts(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{page: solPage()}, fixedNow)
	tool := listedTool(t, cs)

	t.Run("description", func(t *testing.T) {
		d := tool.Description
		first := "Finds Elite Dangerous stations near a reference system that offer given services, " +
			"a material trader or technology broker of a given kind, a large landing pad, a given location, type or government, " +
			"or that prohibit a commodity, nearest first or in another order, such as by the visits Spansh counts, a station by its name, or the stations on a given body's surface. "
		if !strings.HasPrefix(d, first) {
			t.Errorf("the description does not start %q: %q", first, d)
		}
		// The four sentences come directly after the one on black markets.
		after := "so a station whose record Spansh last updated before that day can be listed with black_market though it no longer has one. " +
			"criminal is the government the game has shown as Criminal since its update 4.5.0.0, which Spansh and the game's symbol still call Anarchy. " +
			"Spansh lists prohibited goods for only some stations. " +
			"updated_after keeps stations whose record Spansh updated since a given time. " +
			"Each row gives the station's government and allegiance, each when Spansh gives one this server knows, " +
			"and, on a planet's surface, the body Spansh names. "
		if strings.Count(d, after) != 1 {
			t.Errorf("the description does not hold, once, %q: %q", after, d)
		}
		if len(d) >= 4000 {
			t.Errorf("the description is %d bytes, want under 4000", len(d))
		}
		for _, r := range d {
			if r > 127 {
				t.Errorf("the description holds %q, which is not ASCII", r)
			}
		}
	})

	t.Run("argument_texts", func(t *testing.T) {
		for prop, want := range map[string]string{
			"government":           governmentText,
			"station_types":        stationTypesText,
			"prohibited_commodity": prohibitedCommodityText,
			"updated_after":        updatedAfterText,
		} {
			if got, _ := propertyDescription(t, tool, prop); got != want {
				t.Errorf("the text of %s is\n%q\nwant\n%q", prop, got, want)
			}
		}
	})

	t.Run("row_texts", func(t *testing.T) {
		texts := schemaTexts(t, tool.OutputSchema)
		for prop, want := range map[string]string{
			"stations.government": rowGovernmentText,
			"stations.allegiance": rowAllegianceText,
			"stations.body":       rowBodyText,
		} {
			if texts[prop] != want {
				t.Errorf("the text of %s is\n%q\nwant\n%q", prop, texts[prop], want)
			}
		}
		// The rows of the two other searches never show a body, and show the
		// government and the allegiance only when the call filters on them
		// (TestMatchedOnTexts).
		for _, name := range []string{findCommodityMarkets, findShipsAndModules} {
			other := schemaTexts(t, listedToolNamed(t, cs, name).OutputSchema)
			if _, ok := other["stations.body"]; ok {
				t.Errorf("%s's rows have a body", name)
			}
			for _, prop := range []string{"government", "allegiance"} {
				if want := "Given only when the call gives " + prop + ". " + texts["stations."+prop]; other["stations."+prop] != want {
					t.Errorf("the text of %s's %s is\n%q\nwant\n%q", name, prop, other["stations."+prop], want)
				}
			}
		}
	})

	t.Run("enums_come_from_search", func(t *testing.T) {
		props := viewOf(t, tool.InputSchema).Properties
		for name, want := range map[string][]any{
			"government":    anyStrings(search.AllGovernments()),
			"station_types": anyStrings(search.AllStationTypes()),
		} {
			p := props[name]
			if p.Items == nil || !slices.Equal(p.Items.Enum, want) {
				t.Errorf("%s items = %+v, want enum %v", name, p.Items, want)
			}
		}
	})

	t.Run("no_anarchy", func(t *testing.T) {
		// No value of find_stations is anarchy, and the government Spansh
		// calls Anarchy is criminal; anarchy stays find_systems' security
		// level of no police. Neither carriers' nor settlements' types are
		// station types.
		props := viewOf(t, tool.InputSchema).Properties
		for name, p := range props {
			enum := p.Enum
			if p.Items != nil {
				enum = append(enum, p.Items.Enum...)
			}
			for _, v := range enum {
				if s, _ := v.(string); strings.EqualFold(s, "anarchy") {
					t.Errorf("find_stations' %s offers %q", name, s)
				}
			}
		}
		if !slices.Contains(props["government"].Items.Enum, any(string(search.GovernmentCriminal))) {
			t.Errorf("government does not offer criminal: %v", props["government"].Items.Enum)
		}
		for _, v := range props["station_types"].Items.Enum {
			if s, _ := v.(string); strings.Contains(s, "carrier") || s == "settlement" {
				t.Errorf("station_types offers %q, which a switch adds", s)
			}
		}
		security := viewOf(t, listedToolNamed(t, cs, findSystems).InputSchema).Properties["security"]
		if security.Items == nil || !slices.Contains(security.Items.Enum, any(string(search.SecurityAnarchy))) {
			t.Errorf("find_systems' security no longer offers anarchy: %+v", security.Items)
		}
	})
}
