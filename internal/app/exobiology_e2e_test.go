package app

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// exobiologyTool is the tool these tests ask.
const exobiologyTool = "exobiology_log"

// The symbols and display texts of the folder's genera and species: the
// game's own symbols, each display text the genus table's name or the
// species' English name.
const (
	bacteriumGenus   = "$Codex_Ent_Bacterial_Genus_Name;"
	fungoidaGenus    = "$Codex_Ent_Fungoids_Genus_Name;"
	stratumGenus     = "$Codex_Ent_Stratum_Genus_Name;"
	aurasusSpecies   = "$Codex_Ent_Bacterial_01_Name;"
	aurasusVariant   = "$Codex_Ent_Bacterial_01_X_Name;"
	tectonicaSpecies = "$Codex_Ent_Stratum_07_Name;"
	tectonicaVariant = "$Codex_Ent_Stratum_07_X_Name;"
)

// TestExobiologyLogThroughTheReader checks exobiology_log end to end, through
// the real reader and commander on a fixed clock and on both protocol paths:
// an analysis in an older file is found by the walk; a body's and a system's
// names are matched ignoring case and runs of spaces, and the name of
// another body finds nothing; the genera of a mapping that no analysed
// species has are given; a body no line named shows its id and its system;
// the answer does not depend on what was asked before; and no value of the
// folder, nor a name typed, reaches the log, which holds counts only.
func TestExobiologyLogThroughTheReader(t *testing.T) {
	older := time.Date(2026, 12, 8, 18, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC)
	asked := newer.Add(time.Hour)
	const (
		centauri = journaltest.DefaultSystemAddress + 1
		marsID   = 4
		a1ID     = 5
		unnamed  = 8 // the id of a body no line names
	)

	// header returns the first lines of a file that starts at base: its
	// header and a commander's login, before the place line.
	header := func(base time.Time) []string {
		return []string{
			journaltest.Fileheader{At: base}.Line(),
			journaltest.Commander{At: base.Add(5 * time.Second)}.Line(),
			journaltest.LoadGame{At: base.Add(5 * time.Second)}.Line(),
		}
	}
	// samples returns the lines of a species sampled on a body from at: a
	// Log, two Samples and, when analysed, an Analyse.
	samples := func(at time.Time, address uint64, body int, genus, genusText, species, speciesText, variant, variantText string, analysed bool) []string {
		kinds := []string{"Log", "Sample", "Sample"}
		if analysed {
			kinds = append(kinds, "Analyse")
		}
		var lines []string
		for i, kind := range kinds {
			lines = append(lines, journaltest.ScanOrganic{
				At: at.Add(time.Duration(i) * time.Minute), ScanType: kind,
				Genus: genus, GenusLocalised: genusText, Species: species, SpeciesLocalised: speciesText,
				Variant: variant, VariantLocalised: variantText, SystemAddress: address, Body: body,
			}.Line())
		}
		return lines
	}
	// olderFile returns the lines of the older file: a login in Sol, Mars
	// approached and mapped with Bacterium and Fungoida, and Bacterium
	// Aurasus analysed there.
	olderFile := func() []string {
		lines := append(header(older),
			journaltest.Location{At: older.Add(10 * time.Second), StarSystem: "Sol", Body: "Sol", BodyType: "Star"}.Line(),
			journaltest.Missions{At: older.Add(15 * time.Second)}.Line(),
			journaltest.ApproachBody{At: older.Add(2 * time.Minute), StarSystem: "Sol", Body: "Mars", BodyID: marsID}.Line(),
			journaltest.SAASignalsFound{
				At: older.Add(3 * time.Minute), BodyID: marsID, BodyName: "Mars",
				Genuses: []journaltest.SAAGenus{
					{Genus: bacteriumGenus, GenusLocalised: "Bacterium"},
					{Genus: fungoidaGenus, GenusLocalised: "Fungoida"},
				},
			}.Line(),
		)
		lines = append(lines, samples(older.Add(5*time.Minute), journaltest.DefaultSystemAddress, marsID,
			bacteriumGenus, "Bacterium", aurasusSpecies, "Bacterium Aurasus", aurasusVariant, "Bacterium Aurasus - Grey", true)...)
		return append(lines, journaltest.Shutdown{At: older.Add(20 * time.Minute)}.Line())
	}
	// newerFile returns the lines of the newer file: a login in Alpha
	// Centauri, Alpha Centauri A 1 approached, not mapped, with Stratum
	// Tectonicas analysed there, and a body no line names with
	// Bacterium Aurasus logged on it.
	newerFile := func() []string {
		lines := append(header(newer),
			journaltest.Location{
				At: newer.Add(10 * time.Second), StarSystem: "Alpha Centauri", SystemAddress: centauri, Body: "Alpha Centauri", BodyType: "Star",
			}.Line(),
			journaltest.Missions{At: newer.Add(15 * time.Second)}.Line(),
			journaltest.ApproachBody{
				At: newer.Add(2 * time.Minute), StarSystem: "Alpha Centauri", SystemAddress: centauri, Body: "Alpha Centauri A 1", BodyID: a1ID,
			}.Line(),
		)
		lines = append(lines, samples(newer.Add(3*time.Minute), centauri, a1ID,
			stratumGenus, "Stratum", tectonicaSpecies, "Stratum Tectonicas", tectonicaVariant, "Stratum Tectonicas - Grey", true)...)
		return append(lines, journaltest.ScanOrganic{
			At: newer.Add(10 * time.Minute), ScanType: "Log",
			Genus: bacteriumGenus, GenusLocalised: "Bacterium", Species: aurasusSpecies, SpeciesLocalised: "Bacterium Aurasus",
			Variant: aurasusVariant, VariantLocalised: "Bacterium Aurasus - Grey", SystemAddress: centauri, Body: unnamed,
		}.Line())
	}
	folder := func(t *testing.T) string {
		f := journaltest.New(t)
		f.Journal(journaltest.Name(older, 1), olderFile()...)
		f.Journal(journaltest.Name(newer, 1), newerFile()...)
		return f.Dir()
	}
	ask := func(t *testing.T, dir string, p mcptest.Path, args map[string]any) (string, map[string]any) {
		cs, _ := connectToJournals(t, dir, asked, p)
		return mcptest.Answer(t, callTool(t, cs, exobiologyTool, args))
	}
	// recordOf returns the record of body_records whose body is name.
	recordOf := func(t *testing.T, records []map[string]any, name, text string) map[string]any {
		t.Helper()
		for _, r := range records {
			if r["body"] == name {
				return r
			}
		}
		t.Fatalf("no record of %s: %s", name, text)
		return nil
	}
	// texts returns a list of texts of a record, sorted.
	texts := func(t *testing.T, r map[string]any, key, text string) []string {
		t.Helper()
		list, ok := r[key].([]any)
		if !ok {
			t.Fatalf("%s is %T, want a list: %s", key, r[key], text)
		}
		out := make([]string, len(list))
		for i, v := range list {
			out[i], _ = v.(string)
		}
		slices.Sort(out)
		return out
	}
	// bodiesOf returns the names of the records, or each one's id when it
	// has no name, in their order.
	bodiesOf := func(records []map[string]any) []any {
		out := make([]any, len(records))
		for i, r := range records {
			out[i] = r["body"]
			if out[i] == nil {
				out[i] = r["body_id"]
			}
		}
		return out
	}

	t.Run("an_analysis_in_an_older_file", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			text, got := ask(t, folder(t), p, map[string]any{})
			records := crimeList(t, got, "body_records", text)
			if want := []any{float64(unnamed), "Alpha Centauri A 1", "Mars"}; !reflect.DeepEqual(bodiesOf(records), want) {
				t.Fatalf("the bodies are %v, want %v, newest first: %s", bodiesOf(records), want, text)
			}
			mars := recordOf(t, records, "Mars", text)
			fieldsAre(t, "Mars", mars, text, map[string]any{"system": "Sol", "mapped": true, "body_id": nil})
			species := crimeList(t, mars, "species", text)
			if len(species) != 1 {
				t.Fatalf("Mars has %d species, want Bacterium Aurasus: %s", len(species), text)
			}
			fieldsAre(t, "Bacterium Aurasus on Mars", species[0], text, map[string]any{
				"genus": "Bacterium", "species": "Bacterium Aurasus", "variant": "Bacterium Aurasus - Grey",
				"progress": "analysed", "base_value_cr": 1000000.0, "sold": false, "value_unsure": nil, "sold_at": nil,
			})
			fieldsAre(t, "the answer", got, text, map[string]any{
				"total": 3.0, "page": 0.0, "next_page": nil, "no_record": nil, "unmatched_sales": nil,
				"counts_from": older.Format(time.RFC3339), "counts_from_reason": "oldest_journal",
			})
			unsold, _ := got["unsold"].(map[string]any)
			fieldsAre(t, "unsold", unsold, text, map[string]any{
				"species": 2.0, "base_value_cr": 20010800.0, "values_not_known": 0.0, "values_unsure": 0.0,
			})
			if why := notKnownWhy(got, "body_records"); why != nil {
				t.Errorf("body_records is listed in not_known: %s", text)
			}
		})
	})

	t.Run("names_matched_ignoring_case_and_spaces", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			dir := folder(t)
			text, got := ask(t, dir, p, map[string]any{"bodies": []any{"mars", "Alpha  Centauri A 1", "Alpha Centauri A"}})
			records := crimeList(t, got, "body_records", text)
			if want := []any{"Alpha Centauri A 1", "Mars"}; !reflect.DeepEqual(bodiesOf(records), want) {
				t.Errorf("the bodies named are %v, want %v: %s", bodiesOf(records), want, text)
			}
			if want := []any{"Alpha Centauri A"}; !reflect.DeepEqual(got["no_record"], want) {
				t.Errorf("no_record is %v, want the name of another body alone, %v: %s", got["no_record"], want, text)
			}
			text, got = ask(t, dir, p, map[string]any{"system": " alpha   CENTAURI "})
			records = crimeList(t, got, "body_records", text)
			if want := []any{float64(unnamed), "Alpha Centauri A 1"}; !reflect.DeepEqual(bodiesOf(records), want) {
				t.Errorf("the bodies of the system are %v, want %v: %s", bodiesOf(records), want, text)
			}
			if _, given := got["no_record"]; given {
				t.Errorf("no_record is given without bodies: %s", text)
			}
		})
	})

	t.Run("genera_with_no_species_analysed", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			text, got := ask(t, folder(t), p, map[string]any{})
			records := crimeList(t, got, "body_records", text)
			mars := recordOf(t, records, "Mars", text)
			if got, want := texts(t, mars, "genera", text), []string{"Bacterium", "Fungoida"}; !slices.Equal(got, want) {
				t.Errorf("Mars's genera are %v, want %v: %s", got, want, text)
			}
			if got, want := texts(t, mars, "genera_not_analysed", text), []string{"Fungoida"}; !slices.Equal(got, want) {
				t.Errorf("Mars's genera not analysed are %v, want %v: %s", got, want, text)
			}
			a1 := recordOf(t, records, "Alpha Centauri A 1", text)
			fieldsAre(t, "Alpha Centauri A 1", a1, text, map[string]any{"system": "Alpha Centauri", "mapped": false, "genera_not_analysed": nil})
			if got := texts(t, a1, "genera", text); len(got) != 0 {
				t.Errorf("a body not mapped has the genera %v, want none: %s", got, text)
			}
			species := crimeList(t, a1, "species", text)
			if len(species) != 1 {
				t.Fatalf("Alpha Centauri A 1 has %d species, want Stratum Tectonicas: %s", len(species), text)
			}
			fieldsAre(t, "Stratum Tectonicas", species[0], text, map[string]any{
				"genus": "Stratum", "species": "Stratum Tectonicas", "progress": "analysed", "base_value_cr": 19010800.0, "sold": false,
			})
		})
	})

	t.Run("a_body_never_named", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			text, got := ask(t, folder(t), p, map[string]any{})
			records := crimeList(t, got, "body_records", text)
			if len(records) == 0 {
				t.Fatalf("no body: %s", text)
			}
			fieldsAre(t, "the body no line named", records[0], text, map[string]any{
				"body": nil, "body_id": float64(unnamed), "system": "Alpha Centauri", "mapped": false,
			})
			species := crimeList(t, records[0], "species", text)
			if len(species) != 1 {
				t.Fatalf("the body no line named has %d species, want Bacterium Aurasus: %s", len(species), text)
			}
			fieldsAre(t, "Bacterium Aurasus logged", species[0], text, map[string]any{"species": "Bacterium Aurasus", "progress": "logged", "sold": nil})
		})
	})

	t.Run("the_same_whatever_was_asked_before", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			dir := folder(t)
			// One server is asked the log first; another is asked
			// commander_status, which the newer file answers, and then the
			// log.
			text, alone := ask(t, dir, p, map[string]any{})
			after, _ := connectToJournals(t, dir, asked, p)
			mcptest.Answer(t, callTool(t, after, "commander_status", map[string]any{}))
			afterText, afterStatus := mcptest.Answer(t, callTool(t, after, exobiologyTool, map[string]any{}))
			if !reflect.DeepEqual(alone, afterStatus) {
				t.Errorf("the answers differ:\n asked first: %s\n asked after commander_status: %s", text, afterText)
			}
			if n := len(crimeList(t, alone, "body_records", text)); n != 3 {
				t.Errorf("%d bodies, want both files': %s", n, text)
			}
		})
	})

	t.Run("no_journal_value_in_the_log", func(t *testing.T) {
		const marker = "MARKER"
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			f := journaltest.New(t)
			lines := append(header(newer),
				journaltest.Location{At: newer.Add(10 * time.Second), StarSystem: marker + " System", Body: marker + " Star", BodyType: "Star"}.Line(),
				journaltest.Missions{At: newer.Add(15 * time.Second)}.Line(),
				journaltest.ApproachBody{At: newer.Add(2 * time.Minute), StarSystem: marker + " System", Body: marker + " Body", BodyID: marsID}.Line(),
				journaltest.SAASignalsFound{
					At: newer.Add(3 * time.Minute), BodyID: marsID, BodyName: marker + " Body",
					Genuses: []journaltest.SAAGenus{{Genus: "$Codex_Ent_Marker_Genus_Name;", GenusLocalised: marker + " Genus"}},
				}.Line(),
			)
			lines = append(lines, samples(newer.Add(5*time.Minute), journaltest.DefaultSystemAddress, marsID,
				"$Codex_Ent_Marker_Genus_Name;", marker+" Genus", "$Codex_Ent_Marker_01_Name;", marker+" Species",
				"$Codex_Ent_Marker_01_X_Name;", marker+" Variant", true)...)
			lines = append(lines, journaltest.SellOrganicData{
				At: newer.Add(20 * time.Minute),
				Items: []journaltest.OrganicItem{{
					Genus: "$Codex_Ent_Marker_Genus_Name;", GenusLocalised: marker + " Genus",
					Species: "$Codex_Ent_Marker_02_Name;", SpeciesLocalised: marker + " Sold",
					Variant: "$Codex_Ent_Marker_02_X_Name;", VariantLocalised: marker + " Sold Variant", Value: 123456, Bonus: 0,
				}},
			}.Line())
			f.Journal(journaltest.Name(newer, 1), lines...)
			cs, logs := connectToJournals(t, f.Dir(), asked, p)
			text, got := mcptest.Answer(t, callTool(t, cs, exobiologyTool, map[string]any{
				"bodies": []any{marker + " Body", marker + " Typed Name"},
			}))
			records := crimeList(t, got, "body_records", text)
			if len(records) != 1 {
				t.Fatalf("%d bodies, want the marked one: %s", len(records), text)
			}
			fieldsAre(t, "the marked body", records[0], text, map[string]any{"body": marker + " Body", "system": marker + " System", "mapped": true})
			species := crimeList(t, records[0], "species", text)
			if len(species) != 1 {
				t.Fatalf("%d species, want the marked one: %s", len(species), text)
			}
			fieldsAre(t, "the marked species", species[0], text, map[string]any{
				"genus": marker + " Genus", "species": marker + " Species", "variant": marker + " Variant", "progress": "analysed",
			})
			if want := []any{marker + " Typed Name"}; !reflect.DeepEqual(got["no_record"], want) {
				t.Errorf("no_record is %v, want %v: %s", got["no_record"], want, text)
			}
			sales, _ := got["unmatched_sales"].(map[string]any)
			fieldsAre(t, "unmatched_sales", sales, text, map[string]any{"items": 1.0, "value_cr": 123456.0, "bonus_cr": 0.0})
			counts := countsOf(t, oneToolCall(t, logs))
			for _, name := range stateCounts {
				if _, ok := counts[name].(float64); !ok {
					t.Errorf("the log line's count %s is %v, want a number", name, counts[name])
				}
			}
			if strings.Contains(strings.ToUpper(logs.String()), marker) {
				t.Errorf("the log holds a value of the journal or a name typed:\n%s", logs.String())
			}
		})
	})
}
