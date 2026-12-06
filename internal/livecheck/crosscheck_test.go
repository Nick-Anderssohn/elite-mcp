package livecheck

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The cross-check of gamedata's tables against sources the project may read
// but not copy. Each subtest of TestCrossCheck fetches its sources into
// memory, compares, and fails on any difference the manifest does not
// accept. Nothing fetched is written anywhere. It reads no journal; it may
// print the game code of a row that is unknown or that differs, and nothing
// else of the source.
//
// The comparisons are functions over the fetched bytes, so
// TestCrossCheckLogic can hand them sources built by hand, without the
// network.

// The sources, read-only.
const (
	fdevidsOutfittingURL = "https://raw.githubusercontent.com/EDCD/FDevIDs/master/outfitting.csv"
	fdevidsMaterialURL   = "https://raw.githubusercontent.com/EDCD/FDevIDs/master/material.csv"
	coriolisPowerURL     = "https://raw.githubusercontent.com/EDCD/coriolis-data/master/modules/standard/power_plant.json"
	edsyURL              = "https://raw.githubusercontent.com/taleden/EDSY/master/eddb.js"
	fdevidsEngineersURL  = "https://raw.githubusercontent.com/EDCD/FDevIDs/master/engineers.csv"
	coriolisOffersURL    = "https://raw.githubusercontent.com/EDCD/coriolis-data/master/modifications/modules.json"
)

// fdevidsNoGroup is what FDevIDs' material.csv writes in its category column
// for a material no trader deals in.
const fdevidsNoGroup = "None"

// maxSourceBytes is the most a fetched source may hold.
const maxSourceBytes = 32 << 20

// coriolisNotAModule is the entry of coriolis-data's power plant list that
// stands for a plant Coriolis does not know. It is not a module, and is
// passed over.
const coriolisNotAModule = "int_missing_powerplant"

// crossCount is what one cross-check found.
type crossCount struct {
	Table       string
	Source      string
	Rows        int // rows compared from: the source's for modules, materials and engineers, the table's for power plants, the source's pairs for engineer offers
	Compared    int // rows compared
	Unknown     int // rows of the source the table does not know
	Differences int // values that differ
	Accepted    int // of those, the ones the manifest accepts
	// EDSYCompared is how many rows were compared with EDSY, for the power
	// plants.
	EDSYCompared int
	// Problems are what fails the check, one on a line: a game code and
	// what is wrong with it.
	Problems []string
	// Stale are differences the manifest accepts that the source no longer
	// shows.
	Stale []string
}

// String is the line the cross-check logs. It holds counts only.
func (c crossCount) String() string {
	s := fmt.Sprintf("cross-check %s: source=%s rows=%d compared=%d unknown=%d differences=%d accepted=%d",
		c.Table, c.Source, c.Rows, c.Compared, c.Unknown, c.Differences, c.Accepted)
	if c.Table == "power_plants" {
		s += fmt.Sprintf(" edsy_compared=%d", c.EDSYCompared)
	}
	return s
}

// differ counts one difference, accepted when the manifest lists it.
func (c *crossCount) differ(accepted []gamedata.AcceptedDifference, used map[int]bool, source, code, field, ours, theirs string) {
	c.Differences++
	for i, a := range accepted {
		if a.Source == source && a.Code == code && a.Field == field && a.Ours == ours && a.Theirs == theirs {
			c.Accepted++
			used[i] = true
			return
		}
	}
	c.Problems = append(c.Problems, fmt.Sprintf("%s: %s is %q here and %q in %s", code, field, ours, theirs, source))
}

// stale notes the accepted differences of the given sources that no
// comparison used.
func (c *crossCount) stale(accepted []gamedata.AcceptedDifference, used map[int]bool, sources ...string) {
	for i, a := range accepted {
		for _, s := range sources {
			if a.Source == s && !used[i] {
				c.Stale = append(c.Stale, fmt.Sprintf("%s: %s, %s", a.Code, a.Field, a.Source))
			}
		}
	}
}

// crossCheckModules compares the module table with FDevIDs' outfitting.csv.
// For every symbol there, the table must know it, and its class, rating and
// mount must agree wherever the rules give one. English names are not
// compared.
func crossCheckModules(outfitting []byte, accepted []gamedata.AcceptedDifference) (crossCount, error) {
	c := crossCount{Table: "modules", Source: "fdevids"}
	r, col, err := readCSV("outfitting.csv", outfitting, "symbol", "class", "rating", "mount")
	if err != nil {
		return c, err
	}
	used := map[int]bool{}
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return c, fmt.Errorf("outfitting.csv: %w", err)
		}
		c.Rows++
		symbol := rec[col["symbol"]]
		code := gamedata.Normalize(symbol)
		m, ok := gamedata.ModuleByCode(symbol)
		if !ok {
			c.Unknown++
			c.Problems = append(c.Problems, code+": not in the table")
			continue
		}
		c.Compared++
		if m.HasClass {
			if ours, theirs := strconv.Itoa(m.Class), strings.TrimSpace(rec[col["class"]]); ours != theirs {
				c.differ(accepted, used, c.Source, code, "class", ours, theirs)
			}
		}
		if m.Rating != "" {
			if theirs := strings.TrimSpace(rec[col["rating"]]); m.Rating != theirs {
				c.differ(accepted, used, c.Source, code, "rating", m.Rating, theirs)
			}
		}
		if m.Mount != "" {
			if theirs := strings.ToLower(strings.TrimSpace(rec[col["mount"]])); string(m.Mount) != theirs {
				c.differ(accepted, used, c.Source, code, "mount", string(m.Mount), theirs)
			}
		}
	}
	c.stale(accepted, used, c.Source)
	return c, nil
}

// readCSV reads a CSV source, a byte-order mark allowed, and returns a
// reader at its first record and the index of each column by name. It fails
// when a column in need is missing.
func readCSV(name string, src []byte, need ...string) (*csv.Reader, map[string]int, error) {
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(src, []byte("\xef\xbb\xbf"))))
	header, err := r.Read()
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", name, err)
	}
	col := map[string]int{}
	for i, h := range header {
		col[strings.TrimSpace(h)] = i
	}
	for _, n := range need {
		if _, ok := col[n]; !ok {
			return nil, nil, fmt.Errorf("%s: no column %q", name, n)
		}
	}
	return r, col, nil
}

// crossCheckMaterials compares the materials table with FDevIDs'
// material.csv. For every symbol there, the table must know it, and its
// grade (FDevIDs' rarity), category (its type) and trader group (its
// category, "None" for none) must agree. English names are not compared.
// The materials FDevIDs lacks are not differences.
func crossCheckMaterials(material []byte, accepted []gamedata.AcceptedDifference) (crossCount, error) {
	c := crossCount{Table: "materials", Source: "fdevids"}
	r, col, err := readCSV("material.csv", material, "symbol", "rarity", "type", "category")
	if err != nil {
		return c, err
	}
	used := map[int]bool{}
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return c, fmt.Errorf("material.csv: %w", err)
		}
		c.Rows++
		code := gamedata.Normalize(strings.TrimSpace(rec[col["symbol"]]))
		m, ok := gamedata.MaterialBySymbol(code)
		if !ok {
			c.Unknown++
			c.Problems = append(c.Problems, code+": not in the table")
			continue
		}
		c.Compared++
		if ours, theirs := strconv.Itoa(m.Grade), strings.TrimSpace(rec[col["rarity"]]); ours != theirs {
			c.differ(accepted, used, c.Source, code, "grade", ours, theirs)
		}
		if ours, theirs := string(m.Category), strings.ToLower(strings.TrimSpace(rec[col["type"]])); ours != theirs {
			c.differ(accepted, used, c.Source, code, "category", ours, theirs)
		}
		theirs := strings.TrimSpace(rec[col["category"]])
		if theirs == fdevidsNoGroup {
			theirs = ""
		}
		if m.TraderGroup != theirs {
			c.differ(accepted, used, c.Source, code, "trader_group", m.TraderGroup, theirs)
		}
	}
	c.stale(accepted, used, c.Source)
	return c, nil
}

// edsyEntry finds a power capacity and a code in one line of eddb.js: an
// entry with fdname:'…' and pwrcap: in it.
var (
	edsyFDName = regexp.MustCompile(`fdname:\s*'([^']+)'`)
	edsyPwrCap = regexp.MustCompile(`pwrcap:\s*([0-9]+(?:\.[0-9]+)?)`)
)

// crossCheckPowerPlants compares the stock power plant table with
// coriolis-data's power_plant.json and with EDSY's eddb.js. Every row of the
// table must be compared with coriolis-data, and with EDSY where a capacity
// can be read from it with a plain pattern; every plant coriolis-data lists
// must be in the table, but for its entry that is not a module.
func crossCheckPowerPlants(coriolis, edsy []byte, accepted []gamedata.AcceptedDifference) (crossCount, error) {
	c := crossCount{Table: "power_plants", Source: "coriolis-data,edsy"}
	var cor struct {
		PP []struct {
			Symbol string   `json:"symbol"`
			PGen   *float64 `json:"pgen"`
		} `json:"pp"`
	}
	if err := json.Unmarshal(coriolis, &cor); err != nil {
		return c, fmt.Errorf("power_plant.json: %w", err)
	}
	corCap := map[string]float64{}
	for _, p := range cor.PP {
		code := gamedata.Normalize(p.Symbol)
		if code == coriolisNotAModule {
			continue
		}
		if p.PGen == nil {
			return c, fmt.Errorf("power_plant.json: %s has no pgen", code)
		}
		corCap[code] = *p.PGen
		if _, ok := gamedata.StockPowerCapacity(code); !ok {
			c.Unknown++
			c.Problems = append(c.Problems, code+": in coriolis-data, not in the table")
		}
	}
	edsyCap := map[string]float64{}
	sc := bufio.NewScanner(bytes.NewReader(edsy))
	sc.Buffer(make([]byte, 0, 1<<16), 1<<22)
	for sc.Scan() {
		f, p := edsyFDName.FindSubmatch(sc.Bytes()), edsyPwrCap.FindSubmatch(sc.Bytes())
		if f == nil || p == nil {
			continue
		}
		mw, err := strconv.ParseFloat(string(p[1]), 64)
		if err != nil {
			continue
		}
		edsyCap[gamedata.Normalize(string(f[1]))] = mw
	}
	if err := sc.Err(); err != nil {
		return c, fmt.Errorf("eddb.js: %w", err)
	}

	used := map[int]bool{}
	format := func(mw float64) string { return strconv.FormatFloat(mw, 'f', -1, 64) }
	for _, code := range gamedata.StockPowerPlantCodes() {
		c.Rows++
		ours, _ := gamedata.StockPowerCapacity(code)
		theirs, ok := corCap[code]
		if !ok {
			c.Problems = append(c.Problems, code+": not in coriolis-data, so not compared")
		} else {
			c.Compared++
			if math.Abs(ours-theirs) > 1e-9 {
				c.differ(accepted, used, "coriolis-data", code, "capacity_mw", format(ours), format(theirs))
			}
		}
		if e, ok := edsyCap[code]; ok {
			c.EDSYCompared++
			if math.Abs(ours-e) > 1e-9 {
				c.differ(accepted, used, "edsy", code, "capacity_mw", format(ours), format(e))
			}
		}
	}
	c.stale(accepted, used, "coriolis-data", "edsy")
	return c, nil
}

// crossCheckEngineers compares the engineers table with FDevIDs'
// engineers.csv. For every id there, the table must know it and the name
// must agree; and every row of the table must be compared, so a row FDevIDs
// lacks is a problem too.
func crossCheckEngineers(engineersCSV []byte, accepted []gamedata.AcceptedDifference) (crossCount, error) {
	c := crossCount{Table: "engineers", Source: "fdevids"}
	r, col, err := readCSV("engineers.csv", engineersCSV, "id", "name")
	if err != nil {
		return c, err
	}
	used := map[int]bool{}
	listed := map[gamedata.EngineerID]bool{}
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return c, fmt.Errorf("engineers.csv: %w", err)
		}
		c.Rows++
		code := strings.TrimSpace(rec[col["id"]])
		n, err := strconv.ParseUint(code, 10, 64)
		if err != nil {
			return c, fmt.Errorf("engineers.csv: id %q is not a whole number", code)
		}
		id := gamedata.EngineerID(n)
		listed[id] = true
		e, ok := gamedata.EngineerByID(id)
		if !ok {
			c.Unknown++
			c.Problems = append(c.Problems, code+": not in the table")
			continue
		}
		c.Compared++
		if theirs := strings.TrimSpace(rec[col["name"]]); e.Name != theirs {
			c.differ(accepted, used, c.Source, code, "name", e.Name, theirs)
		}
	}
	for _, e := range gamedata.AllEngineers() {
		if !listed[e.ID] {
			c.Problems = append(c.Problems, strconv.FormatUint(uint64(e.ID), 10)+": not in fdevids, so not compared")
		}
	}
	c.stale(accepted, used, c.Source)
	return c, nil
}

// coriolisOfferGroups says, by hand, which module group each key of
// coriolis-data's modifications/modules.json is, for every key whose
// blueprints name an engineer. Three kinds of shield generator are one group,
// as are the Advanced Multi-Cannon and the Anti-Xeno Multi-Cannon, and the
// Advanced Missile Rack and the Anti-Xeno Missile Rack, as in the module
// table. A key that names an engineer and is not here is a problem.
var coriolisOfferGroups = map[string]gamedata.ModuleGroup{
	"am":    "auto_field_maintenance_unit",
	"bh":    "armour",
	"bl":    "beam_laser",
	"bsg":   "shield_generator",
	"c":     "cannon",
	"cc":    "collector_limpet_controller",
	"ch":    "chaff_launcher",
	"cs":    "manifest_scanner",
	"csl":   "caustic_sink_launcher",
	"ec":    "electronic_countermeasure",
	"fc":    "fragment_cannon",
	"fi":    "frame_shift_drive_interdictor",
	"fs":    "fuel_scoop",
	"fsd":   "frame_shift_drive",
	"fx":    "fuel_transfer_limpet_controller",
	"hb":    "hatch_breaker_limpet_controller",
	"hr":    "hull_reinforcement_package",
	"hs":    "heat_sink_launcher",
	"kw":    "kill_warrant_scanner",
	"ls":    "life_support",
	"mc":    "multi_cannon",
	"advmc": "ax_multi_cannon",
	"mr":    "missile_rack",
	"amr":   "ax_missile_rack",
	"nl":    "mine_launcher",
	"pa":    "plasma_accelerator",
	"pc":    "prospector_limpet_controller",
	"pd":    "power_distributor",
	"pl":    "pulse_laser",
	"po":    "point_defence",
	"pp":    "power_plant",
	"psg":   "shield_generator",
	"rf":    "refinery",
	"rg":    "rail_gun",
	"s":     "sensors",
	"sb":    "shield_booster",
	"scb":   "shield_cell_bank",
	"sg":    "shield_generator",
	"ss":    "detailed_surface_scanner",
	"t":     "thrusters",
	"tp":    "torpedo_pylon",
	"ul":    "burst_laser",
	"ws":    "frame_shift_wake_scanner",
}

// coriolisEngineerNames are the two engineers coriolis-data spells its own
// way, each with the name the engineers table gives: one misspelt once, and
// one written with the nickname in double quotes.
var coriolisEngineerNames = map[string]string{
	"Felicty Farseer":           "Felicity Farseer",
	`Tod "The Blaster" McQuinn`: "Tod 'The Blaster' McQuinn",
}

// crossCheckEngineerOffers compares the table of who works on what with
// coriolis-data's modifications/modules.json. For every pair there of an
// engineer and a kind of module, the highest grade must equal the table's;
// and every pair of the table must be in it. A key whose blueprints name no
// engineer has no pair and is not compared. A difference is named by the
// pair's key in the table, as gamedata.OfferKey gives it.
func crossCheckEngineerOffers(modules []byte, accepted []gamedata.AcceptedDifference) (crossCount, error) {
	c := crossCount{Table: "engineer_offers", Source: "coriolis-data"}
	var src map[string]struct {
		Blueprints map[string]struct {
			Grades map[string]struct {
				Engineers []string `json:"engineers"`
			} `json:"grades"`
		} `json:"blueprints"`
	}
	if err := json.Unmarshal(modules, &src); err != nil {
		return c, fmt.Errorf("modules.json: %w", err)
	}
	if len(src) == 0 {
		return c, errors.New("modules.json: no kind of module")
	}
	byName := map[string]gamedata.EngineerID{}
	for _, e := range gamedata.AllEngineers() {
		byName[e.Name] = e.ID
	}
	type pair struct {
		id    gamedata.EngineerID
		group gamedata.ModuleGroup
	}
	ours := map[pair]int{}
	for _, e := range gamedata.AllEngineers() {
		for _, o := range gamedata.OffersOf(e.ID) {
			ours[pair{o.EngineerID, o.Group}] = o.MaxGrade
		}
	}
	seen := map[pair]bool{}
	used := map[int]bool{}
	keys := slices.Sorted(maps.Keys(src))
	for _, key := range keys {
		highest := map[string]int{}
		for _, bp := range src[key].Blueprints {
			for g, grade := range bp.Grades {
				n, err := strconv.Atoi(g)
				if err != nil || n < gamedata.MinOfferGrade || n > gamedata.MaxOfferGrade {
					return c, fmt.Errorf("modules.json: %s has grade %q", key, g)
				}
				for _, name := range grade.Engineers {
					highest[name] = max(highest[name], n)
				}
			}
		}
		if len(highest) == 0 {
			continue
		}
		group, ok := coriolisOfferGroups[key]
		if !ok {
			c.Unknown += len(highest)
			c.Problems = append(c.Problems, key+": a kind of module the check does not map to a module group")
			continue
		}
		for _, written := range slices.Sorted(maps.Keys(highest)) {
			c.Rows++
			name := written
			if n, ok := coriolisEngineerNames[written]; ok {
				name = n
			}
			id, ok := byName[name]
			if !ok {
				c.Unknown++
				c.Problems = append(c.Problems, fmt.Sprintf("%s: engineer %q is not in the engineers table", key, name))
				continue
			}
			c.Compared++
			p := pair{id, group}
			seen[p] = true
			mine := ""
			if g, ok := ours[p]; ok {
				mine = strconv.Itoa(g)
			}
			if theirs := strconv.Itoa(highest[written]); mine != theirs {
				c.differ(accepted, used, c.Source, gamedata.OfferKey(id, group), "max_grade", mine, theirs)
			}
		}
	}
	for _, e := range gamedata.AllEngineers() {
		for _, o := range gamedata.OffersOf(e.ID) {
			if !seen[pair{o.EngineerID, o.Group}] {
				c.differ(accepted, used, c.Source, gamedata.OfferKey(o.EngineerID, o.Group), "max_grade", strconv.Itoa(o.MaxGrade), "")
			}
		}
	}
	c.stale(accepted, used, c.Source)
	return c, nil
}

// fetch downloads url into memory, read-only. A source that cannot be
// reached stops the test: its check could not run.
func fetch(t *testing.T, url string) []byte {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("User-Agent", "elite-mcp-livecheck")
	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("could not reach %s: %v", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%s answered %s", url, resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSourceBytes+1))
	if err != nil {
		t.Fatalf("reading %s: %v", url, err)
	}
	if len(body) > maxSourceBytes {
		t.Fatalf("%s is larger than %d bytes", url, maxSourceBytes)
	}
	return body
}

// report logs the count line, notes stale accepted differences, and fails
// the test on each problem, by game code.
func report(t *testing.T, c crossCount) {
	t.Helper()
	t.Log(c)
	for _, s := range c.Stale {
		t.Logf("accepted difference no longer seen: %s", s)
	}
	for _, p := range c.Problems {
		t.Error(p)
	}
}

// TestCrossCheck compares each table that has an outside source with it.
// It runs only with -network.
func TestCrossCheck(t *testing.T) {
	needNetwork(t)
	t.Run("modules", func(t *testing.T) {
		c, err := crossCheckModules(fetch(t, fdevidsOutfittingURL), gamedata.AcceptedDifferences("modules"))
		if err != nil {
			t.Fatal(err)
		}
		report(t, c)
		if c.Rows == 0 || c.Compared == 0 {
			t.Error("nothing was compared")
		}
	})
	t.Run("power_plants", func(t *testing.T) {
		c, err := crossCheckPowerPlants(fetch(t, coriolisPowerURL), fetch(t, edsyURL), gamedata.AcceptedDifferences("power_plants"))
		if err != nil {
			t.Fatal(err)
		}
		report(t, c)
		if c.Compared != c.Rows || c.Rows == 0 {
			t.Errorf("compared %d of %d rows with coriolis-data, want every row", c.Compared, c.Rows)
		}
	})
	t.Run("materials", func(t *testing.T) {
		c, err := crossCheckMaterials(fetch(t, fdevidsMaterialURL), gamedata.AcceptedDifferences("materials"))
		if err != nil {
			t.Fatal(err)
		}
		report(t, c)
		if c.Rows == 0 || c.Compared == 0 {
			t.Error("nothing was compared")
		}
	})
	t.Run("engineers", func(t *testing.T) {
		c, err := crossCheckEngineers(fetch(t, fdevidsEngineersURL), gamedata.AcceptedDifferences("engineers"))
		if err != nil {
			t.Fatal(err)
		}
		report(t, c)
		if n := len(gamedata.AllEngineers()); c.Compared != n {
			t.Errorf("compared %d of the table's %d rows with FDevIDs, want every row", c.Compared, n)
		}
	})
	t.Run("engineer_offers", func(t *testing.T) {
		c, err := crossCheckEngineerOffers(fetch(t, coriolisOffersURL), gamedata.AcceptedDifferences("engineer_offers"))
		if err != nil {
			t.Fatal(err)
		}
		report(t, c)
		if c.Rows == 0 || c.Compared == 0 {
			t.Error("nothing was compared")
		}
	})
}
