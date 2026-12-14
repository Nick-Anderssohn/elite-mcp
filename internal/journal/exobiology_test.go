package journal

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestDecodeExobiology checks that the three exobiology lines decode by the
// plan of cycle 42, contract 2.1, 2.2 and 2.4: what each requires, what it
// reads apart, and that one bad item drops a whole sale while no value of a
// mapping's Genuses drops the mapping. Every symbol is the game's own or the
// manual's example, and every text and id is made up.
func TestDecodeExobiology(t *testing.T) {
	str := commander.Some[string]
	sol := commander.SystemAddress(journaltest.DefaultSystemAddress)
	body := commander.BodyID(journaltest.DefaultBodyID)

	scan := func(t *testing.T, s journaltest.ScanOrganic) commander.OrganicScanned {
		t.Helper()
		got, ok := decodeOne(t, s.Line()).(commander.OrganicScanned)
		if !ok {
			t.Fatalf("a ScanOrganic line did not give an OrganicScanned")
		}
		return got
	}
	sale := func(t *testing.T, line string) commander.OrganicDataSold {
		t.Helper()
		got, ok := decodeOne(t, line).(commander.OrganicDataSold)
		if !ok {
			t.Fatalf("a SellOrganicData line did not give an OrganicDataSold")
		}
		return got
	}
	mapping := func(t *testing.T, line string) commander.SurfaceSignalsFound {
		t.Helper()
		got, ok := decodeOne(t, line).(commander.SurfaceSignalsFound)
		if !ok {
			t.Fatalf("an SAASignalsFound line did not give a SurfaceSignalsFound")
		}
		return got
	}
	dropped := func(t *testing.T, line string) {
		t.Helper()
		if events, known, ok := decodeLine([]byte(line)); !known || ok || events != nil {
			t.Errorf("known=%v ok=%v and %d events, want the line dropped: %s", known, ok, len(events), line)
		}
	}
	// item is the default item of a sale, as decoded.
	item := commander.OrganicItem{
		Species: journaltest.DefaultSpecies, SpeciesText: str(journaltest.DefaultSpeciesLocalised),
		Genus: str(journaltest.DefaultGenus), GenusText: str(journaltest.DefaultGenusLocalised),
		Variant: str(journaltest.DefaultVariant), VariantText: str(journaltest.DefaultVariantLocalised),
		Value: journaltest.DefaultOrganicValue, Bonus: journaltest.DefaultOrganicBonus,
	}

	t.Run("a_scan", func(t *testing.T) {
		got := scan(t, journaltest.ScanOrganic{ScanType: "Analyse", SystemAddress: uint64(math.MaxUint64), Body: 17})
		want := commander.OrganicScanned{
			Stamp:    commander.Stamp{At: journaltest.DefaultTime},
			ScanType: "Analyse", Address: math.MaxUint64, Body: 17,
			Species: journaltest.DefaultSpecies, SpeciesText: str(journaltest.DefaultSpeciesLocalised),
			Genus: str(journaltest.DefaultGenus), GenusText: str(journaltest.DefaultGenusLocalised),
			Variant: str(journaltest.DefaultVariant), VariantText: str(journaltest.DefaultVariantLocalised),
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("decoded\n%+v\nwant\n%+v", got, want)
		}
	})

	t.Run("scan_type_as_written", func(t *testing.T) {
		for _, word := range []string{"Log", "Sample", "Analyse", "sample", "ANALYSE", "Made Up", " Log ", journaltest.Empty} {
			want := word
			if word == journaltest.Empty {
				want = ""
			}
			if got := scan(t, journaltest.ScanOrganic{ScanType: word}); got.ScanType != want {
				t.Errorf("ScanType %q decoded as %q, want it as written", want, got.ScanType)
			}
		}
		dropped(t, journaltest.ScanOrganic{ScanType: "x", Omit: []string{"ScanType"}}.Line())
		dropped(t, strings.Replace(journaltest.ScanOrganic{}.Line(), `"ScanType":"Log"`, `"ScanType":1`, 1))
	})

	t.Run("a_scan_without_genus_or_variant", func(t *testing.T) {
		got := scan(t, journaltest.ScanOrganic{Omit: []string{"Genus", "Genus_Localised", "Variant", "Variant_Localised"}})
		if got.Genus.Given || got.GenusText.Given || got.Variant.Given || got.VariantText.Given {
			t.Errorf("a scan without genus or variant gave one: %+v", got)
		}
		if got.Species != journaltest.DefaultSpecies || got.Body != body || got.Address != sol {
			t.Errorf("a scan without genus or variant lost what it holds: %+v", got)
		}
		// Empty or only spaces is not given; null is not given.
		got = scan(t, journaltest.ScanOrganic{Genus: journaltest.Empty, Variant: "   "})
		if got.Genus.Given || got.Variant.Given {
			t.Errorf("a blank genus or variant was given: %+v", got)
		}
		line := strings.Replace(journaltest.ScanOrganic{}.Line(), `"Genus":"`+journaltest.DefaultGenus+`"`, `"Genus":null`, 1)
		if got := decodeOne(t, line).(commander.OrganicScanned); got.Genus.Given {
			t.Errorf("a null genus was given: %+v", got)
		}
	})

	t.Run("display_texts_beside_their_symbols", func(t *testing.T) {
		got := scan(t, journaltest.ScanOrganic{GenusLocalised: "Made Up Genus", SpeciesLocalised: "Made Up Species", VariantLocalised: "Made Up Variant"})
		if got.Genus != str(journaltest.DefaultGenus) || got.GenusText != str("Made Up Genus") ||
			got.Species != journaltest.DefaultSpecies || got.SpeciesText != str("Made Up Species") ||
			got.Variant != str(journaltest.DefaultVariant) || got.VariantText != str("Made Up Variant") {
			t.Errorf("a scan's display texts = %+v, want each beside its symbol", got)
		}
		// A display text without its symbol is no symbol.
		got = scan(t, journaltest.ScanOrganic{Omit: []string{"Genus", "Variant"}})
		if got.Genus.Given || got.GenusText != str(journaltest.DefaultGenusLocalised) ||
			got.Variant.Given || got.VariantText != str(journaltest.DefaultVariantLocalised) {
			t.Errorf("a display text took its symbol's place: %+v", got)
		}
		s := sale(t, journaltest.SellOrganicData{Items: []journaltest.OrganicItem{
			{GenusLocalised: "Made Up Genus", SpeciesLocalised: "Made Up Species", VariantLocalised: "Made Up Variant"},
		}}.Line())
		if it := s.Items[0]; it.GenusText != str("Made Up Genus") || it.SpeciesText != str("Made Up Species") ||
			it.VariantText != str("Made Up Variant") || it.Species != journaltest.DefaultSpecies {
			t.Errorf("a sale item's display texts = %+v, want each beside its symbol", it)
		}
		m := mapping(t, journaltest.SAASignalsFound{Genuses: []journaltest.SAAGenus{{GenusLocalised: "Made Up Genus"}}}.Line())
		if want := []commander.SurfaceGenus{{Genus: journaltest.DefaultGenus, Text: str("Made Up Genus")}}; !reflect.DeepEqual(m.Genera.Value, want) {
			t.Errorf("a mapping's genus = %+v, want %+v", m.Genera.Value, want)
		}
	})

	t.Run("a_blank_display_text", func(t *testing.T) {
		for _, blank := range []string{journaltest.Empty, "  "} {
			got := scan(t, journaltest.ScanOrganic{GenusLocalised: blank, SpeciesLocalised: blank, VariantLocalised: blank})
			if got.GenusText.Given || got.SpeciesText.Given || got.VariantText.Given || got.Species != journaltest.DefaultSpecies {
				t.Errorf("a scan with blank display texts = %+v, want none given and the symbols kept", got)
			}
			s := sale(t, journaltest.SellOrganicData{Items: []journaltest.OrganicItem{{GenusLocalised: blank, SpeciesLocalised: blank, VariantLocalised: blank}}}.Line())
			if it := s.Items[0]; it.GenusText.Given || it.SpeciesText.Given || it.VariantText.Given {
				t.Errorf("a sale item with blank display texts = %+v", it)
			}
			m := mapping(t, journaltest.SAASignalsFound{Genuses: []journaltest.SAAGenus{{GenusLocalised: blank}}}.Line())
			if len(m.Genera.Value) != 1 || m.Genera.Value[0].Text.Given {
				t.Errorf("a mapping's genus with a blank display text = %+v", m.Genera)
			}
		}
		// A display text of another JSON type gives none and drops nothing.
		line := strings.Replace(journaltest.ScanOrganic{}.Line(), `"Species_Localised":"`+journaltest.DefaultSpeciesLocalised+`"`, `"Species_Localised":7`, 1)
		if got := decodeOne(t, line).(commander.OrganicScanned); got.SpeciesText.Given {
			t.Errorf("a display text that is a number was given: %+v", got)
		}
	})

	t.Run("each_required_key_of_a_scan", func(t *testing.T) {
		for _, key := range []string{"timestamp", "ScanType", "Species", "SystemAddress", "Body"} {
			dropped(t, journaltest.ScanOrganic{Omit: []string{key}}.Line())
		}
		for _, key := range []string{"Genus", "Genus_Localised", "Species_Localised", "Variant", "Variant_Localised", "WasLogged"} {
			decodeOne(t, journaltest.ScanOrganic{Omit: []string{key}}.Line())
		}
		dropped(t, journaltest.ScanOrganic{SystemAddress: "10000000001"}.Line())
		dropped(t, journaltest.ScanOrganic{SystemAddress: -1}.Line())
	})

	t.Run("a_blank_species_drops_the_scan", func(t *testing.T) {
		dropped(t, journaltest.ScanOrganic{Species: journaltest.Empty}.Line())
		dropped(t, journaltest.ScanOrganic{Species: "   "}.Line())
		dropped(t, strings.Replace(journaltest.ScanOrganic{}.Line(), `"Species":"`+journaltest.DefaultSpecies+`"`, `"Species":null`, 1))
		dropped(t, strings.Replace(journaltest.ScanOrganic{}.Line(), `"Species":"`+journaltest.DefaultSpecies+`"`, `"Species":5`, 1))
	})

	t.Run("a_body_of_the_wrong_type_drops_the_scan", func(t *testing.T) {
		for _, value := range []any{"3", 3.5, -1, true, []int{3}, journaltest.DefaultBody} {
			dropped(t, journaltest.ScanOrganic{Body: value}.Line())
		}
		if got := scan(t, journaltest.ScanOrganic{Body: 0}); got.Body != 0 {
			t.Errorf("a scan of body 0 gave body %d", got.Body)
		}
	})

	t.Run("was_logged_is_not_read", func(t *testing.T) {
		want := scan(t, journaltest.ScanOrganic{})
		for _, value := range []any{true, false, "yes", 1, []int{1}} {
			if got := scan(t, journaltest.ScanOrganic{WasLogged: value}); !reflect.DeepEqual(got, want) {
				t.Errorf("WasLogged %v changed the scan: %+v, want %+v", value, got, want)
			}
		}
		if got := scan(t, journaltest.ScanOrganic{Omit: []string{"WasLogged"}}); !reflect.DeepEqual(got, want) {
			t.Errorf("a scan without WasLogged = %+v, want %+v", got, want)
		}
	})

	t.Run("a_sale_of_three_items", func(t *testing.T) {
		got := sale(t, journaltest.SellOrganicData{Items: []journaltest.OrganicItem{
			{},
			{Species: "$Codex_Ent_Tubus_02_Name;", SpeciesLocalised: "Made Up Species", Value: int64(math.MaxInt64), Bonus: 0,
				Omit: []string{"Genus", "Genus_Localised", "Variant", "Variant_Localised"}},
			{Species: "$Codex_Ent_Tubus_03_Name;", Genus: "  ", Variant: journaltest.Empty, Value: -5, Bonus: int64(math.MinInt64)},
		}}.Line())
		want := []commander.OrganicItem{
			item,
			{Species: "$Codex_Ent_Tubus_02_Name;", SpeciesText: str("Made Up Species"), Value: math.MaxInt64},
			{Species: "$Codex_Ent_Tubus_03_Name;", SpeciesText: str(journaltest.DefaultSpeciesLocalised),
				GenusText: str(journaltest.DefaultGenusLocalised), VariantText: str(journaltest.DefaultVariantLocalised),
				Value: -5, Bonus: math.MinInt64},
		}
		if !reflect.DeepEqual(got.Items, want) {
			t.Errorf("a sale of three items =\n%+v\nwant, in the line's order,\n%+v", got.Items, want)
		}
	})

	t.Run("a_sale_of_no_items", func(t *testing.T) {
		got := sale(t, journaltest.SellOrganicData{Items: []journaltest.OrganicItem{}}.Line())
		if len(got.Items) != 0 || got.When() != journaltest.DefaultTime {
			t.Errorf("a sale of no items = %+v, want one event with no item", got)
		}
	})

	t.Run("an_item_without_a_required_key_drops_the_sale", func(t *testing.T) {
		for _, key := range []string{"Species", "Value", "Bonus"} {
			dropped(t, journaltest.SellOrganicData{Items: []journaltest.OrganicItem{{}, {Omit: []string{key}}}}.Line())
		}
		for _, species := range []string{journaltest.Empty, "  "} {
			dropped(t, journaltest.SellOrganicData{Items: []journaltest.OrganicItem{{}, {Species: species}}}.Line())
		}
		// An item that is not an object.
		for _, entry := range []string{"null", "5", `"x"`, "[]"} {
			line := strings.Replace(journaltest.SellOrganicData{}.Line(), `"BioData":[ `, `"BioData":[ `+entry+`, `, 1)
			dropped(t, line)
		}
		for _, key := range []string{"Genus", "Genus_Localised", "Species_Localised", "Variant", "Variant_Localised"} {
			if got := sale(t, journaltest.SellOrganicData{Items: []journaltest.OrganicItem{{Omit: []string{key}}}}.Line()); len(got.Items) != 1 {
				t.Errorf("an item without %s gave %d items, want 1", key, len(got.Items))
			}
		}
	})

	t.Run("an_item_of_the_wrong_type_drops_the_sale", func(t *testing.T) {
		for _, it := range []journaltest.OrganicItem{
			{Value: 1.5}, {Value: "2415500"}, {Value: 1e30}, {Bonus: 0.5}, {Bonus: true}, {Bonus: []int{1}},
		} {
			dropped(t, journaltest.SellOrganicData{Items: []journaltest.OrganicItem{{}, it}}.Line())
		}
		line := strings.Replace(journaltest.SellOrganicData{}.Line(), `"Species":"`+journaltest.DefaultSpecies+`"`, `"Species":7`, 1)
		dropped(t, line)
	})

	t.Run("biodata_not_a_list_drops_the_sale", func(t *testing.T) {
		for _, value := range []string{"null", "{}", `"x"`, "5"} {
			line := `{ "timestamp":"2026-12-01T18:00:00Z", "event":"SellOrganicData", "MarketID":3000000001, "BioData":` + value + ` }`
			dropped(t, line)
		}
		dropped(t, journaltest.SellOrganicData{Omit: []string{"BioData"}}.Line())
	})

	t.Run("market_id_is_not_read", func(t *testing.T) {
		want := sale(t, journaltest.SellOrganicData{}.Line())
		for _, value := range []any{"3000000001", -1, 1.5, nil} {
			s := journaltest.SellOrganicData{MarketID: value}
			if value == nil {
				s.Omit = []string{"MarketID"}
			}
			if got := sale(t, s.Line()); !reflect.DeepEqual(got, want) {
				t.Errorf("MarketID %v changed the sale: %+v, want %+v", value, got, want)
			}
		}
	})

	t.Run("a_mapping_with_genera", func(t *testing.T) {
		got := mapping(t, journaltest.SAASignalsFound{SystemAddress: uint64(math.MaxUint64), BodyID: 0, BodyName: "Made Up Body 1",
			Genuses: []journaltest.SAAGenus{
				{}, {Genus: "$Codex_Ent_Bacterial_Genus_Name;", GenusLocalised: "Made Up Genus"},
				{Genus: "$Codex_Ent_Tube_Name;", Omit: []string{"Genus_Localised"}},
			}}.Line())
		want := commander.SurfaceSignalsFound{
			Stamp: commander.Stamp{At: journaltest.DefaultTime}, Address: math.MaxUint64, Body: 0, BodyName: str("Made Up Body 1"),
			Genera: commander.Some([]commander.SurfaceGenus{
				{Genus: journaltest.DefaultGenus, Text: str(journaltest.DefaultGenusLocalised)},
				{Genus: "$Codex_Ent_Bacterial_Genus_Name;", Text: str("Made Up Genus")},
				{Genus: "$Codex_Ent_Tube_Name;"},
			}),
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("decoded\n%+v\nwant, in the line's order,\n%+v", got, want)
		}
	})

	t.Run("a_mapping_with_an_empty_list", func(t *testing.T) {
		got := mapping(t, journaltest.SAASignalsFound{Genuses: []journaltest.SAAGenus{}, Signals: []journaltest.SAASignal{}}.Line())
		if !got.Genera.Given || len(got.Genera.Value) != 0 || got.Body != body {
			t.Errorf("a mapping with an empty list = %+v, want an empty list given", got)
		}
	})

	t.Run("a_mapping_without_genuses", func(t *testing.T) {
		got := mapping(t, journaltest.SAASignalsFound{Omit: []string{"Genuses"}}.Line())
		if got.Genera.Given || got.Address != sol || got.Body != body || got.BodyName != str(journaltest.DefaultBody) {
			t.Errorf("a mapping without Genuses = %+v, want no list given and the rest kept", got)
		}
	})

	t.Run("genuses_not_a_list_is_not_given", func(t *testing.T) {
		for _, value := range []string{"null", "{}", `"x"`, "5", "true", `{"Genus":"$Codex_Ent_Tubus_Genus_Name;"}`} {
			line := `{ "timestamp":"2026-12-01T18:00:00Z", "event":"SAASignalsFound", "SystemAddress":1, "BodyID":2, "Genuses":` + value + ` }`
			got := mapping(t, line)
			if got.Genera.Given || got.Address != 1 || got.Body != 2 {
				t.Errorf("Genuses %s = %+v, want no list given and the line kept", value, got)
			}
		}
	})

	t.Run("an_entry_without_a_genus_gives_none", func(t *testing.T) {
		line := `{ "timestamp":"2026-12-01T18:00:00Z", "event":"SAASignalsFound", "SystemAddress":1, "BodyID":2, "Genuses":[ ` +
			`null, 5, "x", [], {}, { "Genus_Localised":"Made Up" }, { "Genus":"" }, { "Genus":"  " }, { "Genus":7 }, { "Genus":null }, ` +
			`{ "Genus":"$Codex_Ent_Tubus_Genus_Name;", "Genus_Localised":[1] } ] }`
		got := mapping(t, line)
		want := commander.Some([]commander.SurfaceGenus{{Genus: "$Codex_Ent_Tubus_Genus_Name;"}})
		if !reflect.DeepEqual(got.Genera, want) {
			t.Errorf("Genuses with entries without a genus = %+v, want %+v", got.Genera, want)
		}
		empty := mapping(t, journaltest.SAASignalsFound{Genuses: []journaltest.SAAGenus{{Omit: []string{"Genus"}}}}.Line())
		if !empty.Genera.Given || len(empty.Genera.Value) != 0 {
			t.Errorf("Genuses whose one entry has no genus = %+v, want an empty list given", empty.Genera)
		}
	})

	t.Run("each_required_key_of_a_mapping", func(t *testing.T) {
		for _, key := range []string{"timestamp", "SystemAddress", "BodyID"} {
			dropped(t, journaltest.SAASignalsFound{Omit: []string{key}}.Line())
		}
		for _, key := range []string{"BodyName", "Signals", "Genuses"} {
			decodeOne(t, journaltest.SAASignalsFound{Omit: []string{key}}.Line())
		}
		for _, value := range []any{"2", 2.5, -2, true} {
			dropped(t, journaltest.SAASignalsFound{BodyID: value}.Line())
			dropped(t, journaltest.SAASignalsFound{SystemAddress: value}.Line())
		}
		// Signals is not read, whatever it holds.
		want := mapping(t, journaltest.SAASignalsFound{}.Line())
		for _, signals := range [][]journaltest.SAASignal{{}, {{Count: "many"}, {Type: journaltest.Empty, Count: -1}}} {
			if got := mapping(t, journaltest.SAASignalsFound{Signals: signals}.Line()); !reflect.DeepEqual(got, want) {
				t.Errorf("Signals %+v changed the mapping: %+v, want %+v", signals, got, want)
			}
		}
	})

	t.Run("a_blank_body_name", func(t *testing.T) {
		for _, name := range []string{journaltest.Empty, "   "} {
			if got := mapping(t, journaltest.SAASignalsFound{BodyName: name}.Line()); got.BodyName.Given {
				t.Errorf("body name %q was given: %+v", name, got)
			}
		}
		if got := mapping(t, journaltest.SAASignalsFound{Omit: []string{"BodyName"}}.Line()); got.BodyName.Given {
			t.Errorf("a mapping without a body name gave one: %+v", got)
		}
		line := strings.Replace(journaltest.SAASignalsFound{}.Line(), `"BodyName":"`+journaltest.DefaultBody+`"`, `"BodyName":5`, 1)
		dropped(t, line)
	})
}

// TestDecodeApproachBodyID checks that ApproachBody reads its BodyID by the
// plan of cycle 42, contract 2.3: optional, as every decoder reads an id,
// with 0 an id like any other.
func TestDecodeApproachBodyID(t *testing.T) {
	approach := func(t *testing.T, a journaltest.ApproachBody) commander.BodyApproached {
		t.Helper()
		got, ok := decodeOne(t, a.Line()).(commander.BodyApproached)
		if !ok {
			t.Fatalf("an ApproachBody line did not give a BodyApproached")
		}
		return got
	}

	t.Run("given", func(t *testing.T) {
		got := approach(t, journaltest.ApproachBody{BodyID: 17, Body: "Made Up Body 1"})
		if got.BodyID != commander.Some(commander.BodyID(17)) || got.Body != "Made Up Body 1" {
			t.Errorf("an approach of body 17 = %+v", got)
		}
		if got := approach(t, journaltest.ApproachBody{BodyID: uint64(math.MaxUint64)}); got.BodyID != commander.Some(commander.BodyID(math.MaxUint64)) {
			t.Errorf("the largest body id = %+v", got.BodyID)
		}
	})

	t.Run("zero_is_an_id", func(t *testing.T) {
		if got := approach(t, journaltest.ApproachBody{BodyID: 0}); got.BodyID != commander.Some(commander.BodyID(0)) {
			t.Errorf("body id 0 = %+v, want 0 given", got.BodyID)
		}
	})

	t.Run("absent", func(t *testing.T) {
		got := approach(t, journaltest.ApproachBody{Omit: []string{"BodyID"}})
		if got.BodyID.Given || got.Body != journaltest.DefaultBody || got.System != commander.Some(journaltest.DefaultSystem) {
			t.Errorf("an approach without a body id = %+v, want none given and the rest kept", got)
		}
		line := strings.Replace(journaltest.ApproachBody{}.Line(), `"BodyID":3`, `"BodyID":null`, 1)
		if got := decodeOne(t, line).(commander.BodyApproached); got.BodyID.Given {
			t.Errorf("a null body id was given: %+v", got)
		}
	})

	t.Run("of_the_wrong_type_drops_the_line", func(t *testing.T) {
		for _, value := range []any{"3", 3.5, -1, true, []int{3}, map[string]int{"a": 1}} {
			line := journaltest.ApproachBody{BodyID: value}.Line()
			if events, known, ok := decodeLine([]byte(line)); !known || ok || events != nil {
				t.Errorf("BodyID %v: known=%v ok=%v and %d events, want the line dropped", value, known, ok, len(events))
			}
		}
		// The body id of a LeaveBody line is not read.
		if _, _, ok := decodeLine([]byte(journaltest.LeaveBody{BodyID: "x"}.Line())); !ok {
			t.Errorf("a LeaveBody with a body id of the wrong type was dropped")
		}
	})
}
