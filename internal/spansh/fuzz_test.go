package spansh

import (
	"encoding/json"
	"errors"
	"os"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
)

// seed is one recorded answer used as a fuzz seed.
type seed struct {
	name string // the file's path within the set
	data []byte
}

// seeds lists every recorded answer of a kind: each .json file in the set's
// responses/<kind> folder. The folder is listed, not named file by file, so
// a fixture added later becomes a seed with no change here.
func seeds(t testing.TB, set, kind string) []seed {
	t.Helper()
	dir := path.Join("responses", kind)
	entries, err := os.ReadDir(path.Join(set, dir))
	if err != nil {
		t.Fatal(err)
	}
	var out []seed
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		name := path.Join(dir, e.Name())
		data, err := os.ReadFile(path.Join(set, name))
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, seed{name: name, data: data})
	}
	return out
}

// FuzzDecodeStations checks that no input makes the station decoder panic,
// that a failure is always a contract error, and that a decoded row only
// ever holds values of the domain's closed sets and, at most, the offer for
// the commodity asked for.
func FuzzDecodeStations(f *testing.F) {
	for _, s := range seeds(f, replayDir, kindStations) {
		for _, commodity := range seedCommodities {
			f.Add(s.data, commodity)
		}
	}
	f.Fuzz(func(t *testing.T, data []byte, commodity string) {
		page, err := decodeStations(data, commodity)
		if err != nil {
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("error %v (%T) is not a contract error", err, err)
			}
			return
		}
		if page.TotalIsCapped != (page.Total >= countCap) {
			t.Errorf("total %d, capped %t", page.Total, page.TotalIsCapped)
		}
		for _, s := range page.Stations {
			if !slices.Contains(search.AllStationClasses(), s.Class) {
				t.Errorf("class %q", s.Class)
			}
			if !slices.Contains(search.AllPadSizes(), s.LargestPad) {
				t.Errorf("pad %q", s.LargestPad)
			}
			if s.MaterialTrader != "" && !slices.Contains(search.AllMaterialTraders(), s.MaterialTrader) {
				t.Errorf("trader %q", s.MaterialTrader)
			}
			if s.TechBroker != "" && !slices.Contains(search.AllTechBrokers(), s.TechBroker) {
				t.Errorf("broker %q", s.TechBroker)
			}
			for i, svc := range s.Services {
				if !slices.Contains(search.AllStationServices(), svc) || slices.Contains(s.Services[:i], svc) {
					t.Errorf("services %q", s.Services)
				}
			}
			if s.Market != nil && (commodity == "" || s.Market.Commodity != commodity) {
				t.Errorf("offer for %q, when %q was asked for", s.Market.Commodity, commodity)
			}
		}
	})
}

// seedCommodities are the commodities each recorded answer is fuzzed with:
// none, as for a search with no market part, and each commodity the
// recorded market answers were searched for.
var seedCommodities = []string{"", "Tritium", "Gold"}

// FuzzDecodeValueList checks that no input makes the value-list decoder
// panic, in either shape, and that a failure is always a contract error.
func FuzzDecodeValueList(f *testing.F) {
	for _, s := range seeds(f, replayDir, kindFieldValues) {
		f.Add(s.data, true)
		f.Add(s.data, false)
	}
	f.Fuzz(func(t *testing.T, data []byte, named bool) {
		if _, err := decodeValueList(data, named); err != nil {
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("error %v (%T) is not a contract error", err, err)
			}
		}
	})
}

// TestFuzzSeedsComeFromFixtures checks that the fuzz targets' seeds are the
// recorded answers: every answer the manifest serves is in the folder of its
// kind, so it is a seed, and a file added to a folder becomes a seed with no
// change to the code.
func TestFuzzSeedsComeFromFixtures(t *testing.T) {
	t.Run("ManifestAnswersAreSeeds", func(t *testing.T) {
		var m struct {
			Routes []spanshtest.Route `json:"routes"`
		}
		if err := json.Unmarshal(readFile(t, spanshtest.ManifestName), &m); err != nil {
			t.Fatal(err)
		}
		byKind := map[string][]string{}
		for _, kind := range []string{kindStations, kindFieldValues, kindSystems, kindErrors} {
			for _, s := range seeds(t, replayDir, kind) {
				byKind[kind] = append(byKind[kind], s.name)
			}
		}
		for _, kind := range []string{kindStations, kindFieldValues} {
			if len(byKind[kind]) == 0 {
				t.Errorf("no %s seeds", kind)
			}
		}
		for _, r := range m.Routes {
			for _, a := range r.Answers {
				if a.File == "" {
					continue
				}
				kind := answerKind(r, a)
				if !slices.Contains(byKind[kind], a.File) {
					t.Errorf("%s %s answers with %s, which is not in responses/%s", r.Method, r.Path, a.File, kind)
				}
			}
		}
	})
	t.Run("HandEditedAnswersAreSeeds", func(t *testing.T) {
		var names []string
		for _, s := range seeds(t, replayDir, kindStations) {
			names = append(names, s.name)
		}
		for _, f := range []string{"large_market_id.json", "no_results_key.json", "services_filter_ignored.json", "unknown_sort_unordered.json", "no_pad_counts.json", "market_window_ignored.json"} {
			if !slices.Contains(names, "responses/stations/"+f) {
				t.Errorf("%s is not a seed", f)
			}
		}
	})
	t.Run("AddedFileBecomesSeed", func(t *testing.T) {
		set := t.TempDir()
		dir := path.Join(set, "responses", kindStations)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"added_later.json", "notes.txt"} {
			if err := os.WriteFile(path.Join(dir, name), []byte(`{"count":0}`), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		got := seeds(t, set, kindStations)
		if len(got) != 1 || got[0].name != "responses/stations/added_later.json" {
			t.Errorf("seeds = %v, want only the added .json file", got)
		}
	})
}

// answerKind is the folder an answer belongs in: an error status in errors;
// otherwise the kind of request it answers.
func answerKind(r spanshtest.Route, a spanshtest.Answer) string {
	switch {
	case a.Status >= 300:
		return kindErrors
	case r.Path == stationSearchPath:
		return kindStations
	case strings.HasPrefix(r.Path, fieldValuesPath):
		return kindFieldValues
	case r.Path == systemsPath:
		return kindSystems
	default:
		return "unknown"
	}
}
