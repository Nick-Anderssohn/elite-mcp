package livecheck

import (
	"bufio"
	"bytes"
	"cmp"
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
	// coriolisBlueprintsURL and coriolisBlueprintsDevelopURL are the
	// recipes of the blueprints, on master and on the develop branch, which
	// alone holds the blueprints of 2026.
	coriolisBlueprintsURL        = "https://raw.githubusercontent.com/EDCD/coriolis-data/master/modifications/blueprints.json"
	coriolisBlueprintsDevelopURL = "https://raw.githubusercontent.com/EDCD/coriolis-data/develop/modifications/blueprints.json"
	coriolisSpecialsURL          = "https://raw.githubusercontent.com/EDCD/coriolis-data/master/modifications/specials.json"
	// fdevidsBaseURL is the folder of FDevIDs' files, the rank files among
	// them.
	fdevidsBaseURL = "https://raw.githubusercontent.com/EDCD/FDevIDs/master/"
)

// fdevidsRankFiles names, for each ladder FDevIDs has a file of rank names
// for, the file. It has none for the mercenary and exobiologist ladders,
// which are not compared.
var fdevidsRankFiles = []struct{ ladder, file string }{
	{"combat", "combatrank.csv"},
	{"trade", "TradeRank.csv"},
	{"exploration", "ExplorationRank.csv"},
	{"cqc", "CQCRank.csv"},
	{"federation", "FederationRank.csv"},
	{"empire", "EmpireRank.csv"},
}

// The sources the manifest names for the blueprints' differences.
const (
	sourceCoriolis        = "coriolis-data"
	sourceCoriolisDevelop = "coriolis-data-develop"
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
	Rows        int // rows compared from: the source's for modules, materials and engineers, the table's for power plants, the source's pairs for engineer offers, the source's blueprints for blueprints, the source's effects for experimental effects
	Compared    int // rows compared; for blueprints, grades compared
	Unknown     int // rows of the source the table does not know
	Differences int // values that differ
	Accepted    int // of those, the ones the manifest accepts
	// EDSYCompared is how many rows were compared with EDSY, for the power
	// plants.
	EDSYCompared int
	// Ladders is how many ladders were compared, for the ranks.
	Ladders int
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
	switch c.Table {
	case "power_plants":
		s += fmt.Sprintf(" edsy_compared=%d", c.EDSYCompared)
	case "ranks":
		s += fmt.Sprintf(" ladders=%d", c.Ladders)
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

// coriolisMercCoin is the name coriolis-data gives Merc Coin among a grade's
// components. It is a cost of the grade, never a material.
const coriolisMercCoin = "Merc Coin"

// coriolisMaterialNames are the materials coriolis-data names its own way,
// each with the name the materials table gives it: one misspelt, and one
// with an s too many.
var coriolisMaterialNames = map[string]string{
	"Adaptive Encyptors Capture":      "Adaptive Encryptors Capture",
	"Abnormal Compact Emissions Data": "Abnormal Compact Emission Data",
}

// coriolisBlueprintNames are the two blueprint names of coriolis-data that
// EDDI holds under neither a family's name nor a per-module name, each with
// the journal name of the family they are.
var coriolisBlueprintNames = map[string]string{
	"Scanner_LongRange": "Sensor_LongRange",
	"Scanner_WideAngle": "Sensor_WideAngle",
}

// coriolis2026 says, by hand, which entry of the develop branch's
// blueprints.json each blueprint of 2026 is: the two sources name them
// differently.
var coriolis2026 = map[string]string{
	"cargorackextended":              "CargoRack_Extended",
	"cargorackincreasedcapacity":     "CargoRack_IncreasedCapacity",
	"fragmentcannondoublescreaming":  "Weapon_DoubleScreaming",
	"fuelscoopefficiency":            "FuelScoop_ScoopRateEnhanced",
	"laserthermalplasmaconversion":   "Weapon_PlasmaConversion",
	"modulereinforcementheavyduty":   "MRP_HeavyDuty",
	"multicannonrapid":               "Weapon_RapidPhase",
	"powerdistributorbalanced":       "PowerDistributor_Balanced",
	"powerdistributorsupportfocused": "PowerDistributor_SupportFocused",
	"railgunlongshot":                "Weapon_EnduringFeedback",
	"seekermissilerackdrag":          "Weapon_DragSeeker",
}

// coriolisRecipe is a recipe as coriolis-data writes it: materials by
// English name, with a count, and Merc Coin among them.
type coriolisRecipe map[string]int

// text returns the recipe in the form recipeText gives, its materials read
// through the materials table. It fails on a material the table cannot
// name.
func (r coriolisRecipe) text() (string, error) {
	var in []gamedata.Ingredient
	merc := 0
	for name, n := range r {
		name = strings.TrimSpace(name)
		if name == coriolisMercCoin {
			merc = n
			continue
		}
		if fixed, ok := coriolisMaterialNames[name]; ok {
			name = fixed
		}
		m, ok, _ := gamedata.FindMaterial(name)
		if !ok {
			return "", fmt.Errorf("material %q is not in the materials table", name)
		}
		in = append(in, gamedata.Ingredient{Material: m.Symbol, Count: n})
	}
	return recipeText(in, merc), nil
}

// recipeText is the form in which two recipes are compared and a difference
// is named: each material's symbol and count, as "symbol:count", in the
// order of the symbols, with a space between two, then the Merc Coin cost,
// as ", 10 Merc Coin", when there is one. No recipe gives "".
func recipeText(in []gamedata.Ingredient, mercCoin int) string {
	parts := make([]string, len(in))
	for i, x := range in {
		parts[i] = x.Material + ":" + strconv.Itoa(x.Count)
	}
	slices.Sort(parts)
	s := strings.Join(parts, " ")
	if mercCoin > 0 {
		s += ", " + strconv.Itoa(mercCoin) + " " + coriolisMercCoin
	}
	return s
}

// coriolisBlueprints is coriolis-data's modifications/blueprints.json: each
// blueprint's name and, under grades, a grade's components.
type coriolisBlueprints map[string]struct {
	FDName string `json:"fdname"`
	Grades map[string]struct {
		Components coriolisRecipe `json:"components"`
	} `json:"grades"`
}

// compareGrades compares one blueprint's grades as coriolis-data writes them
// with the table's, naming a difference by the family's key and the grade's
// column.
func (c *crossCount) compareGrades(b gamedata.Blueprint, grades map[string]struct {
	Components coriolisRecipe `json:"components"`
}, accepted []gamedata.AcceptedDifference, used map[int]bool, source string) error {
	for _, g := range slices.Sorted(maps.Keys(grades)) {
		n, err := strconv.Atoi(g)
		if err != nil || n < gamedata.MinBlueprintGrade || n > gamedata.MaxBlueprintGrade {
			return fmt.Errorf("blueprints.json: %s has grade %q", b.Key, g)
		}
		theirs, err := grades[g].Components.text()
		if err != nil {
			c.Problems = append(c.Problems, fmt.Sprintf("%s: grade %d: %v", b.Key, n, err))
			continue
		}
		c.Compared++
		ours := ""
		if r, ok := b.Recipe(n); ok {
			ours = recipeText(r.Ingredients, r.MercCoin)
		}
		if ours != theirs {
			c.differ(accepted, used, source, b.Key, "grade_"+g, ours, theirs)
		}
	}
	return nil
}

// crossCheckBlueprints compares the blueprints table with coriolis-data's
// modifications/blueprints.json: every blueprint of master, found by its
// fdname as the journal's name, and the blueprints of 2026 against the
// develop branch, found through coriolis2026. For every grade there, the
// recipe and its Merc Coin cost must equal the table's, a grade with no
// components equalling a grade with no agreed recipe. A name the table does
// not find is unknown.
func crossCheckBlueprints(master, develop []byte, accepted []gamedata.AcceptedDifference) (crossCount, error) {
	c := crossCount{Table: "blueprints", Source: sourceCoriolis + "," + sourceCoriolisDevelop}
	var m, d coriolisBlueprints
	if err := json.Unmarshal(master, &m); err != nil {
		return c, fmt.Errorf("blueprints.json: %w", err)
	}
	if err := json.Unmarshal(develop, &d); err != nil {
		return c, fmt.Errorf("blueprints.json of develop: %w", err)
	}
	if len(m) == 0 || len(d) == 0 {
		return c, errors.New("blueprints.json: no blueprint")
	}
	used := map[int]bool{}
	for _, key := range slices.Sorted(maps.Keys(m)) {
		c.Rows++
		name := strings.TrimSpace(m[key].FDName)
		if fixed, ok := coriolisBlueprintNames[name]; ok {
			name = fixed
		}
		b, ok := gamedata.BlueprintByJournal(0, name)
		if !ok {
			c.Unknown++
			c.Problems = append(c.Problems, gamedata.Normalize(name)+": not in the table")
			continue
		}
		if err := c.compareGrades(b, m[key].Grades, accepted, used, sourceCoriolis); err != nil {
			return c, err
		}
	}
	for _, family := range slices.Sorted(maps.Keys(coriolis2026)) {
		c.Rows++
		b, ok := gamedata.BlueprintByJournal(0, family)
		entry, there := d[coriolis2026[family]]
		if !ok || !there {
			c.Unknown++
			c.Problems = append(c.Problems, family+": a blueprint of 2026 not in the table or not in the develop branch")
			continue
		}
		if err := c.compareGrades(b, entry.Grades, accepted, used, sourceCoriolisDevelop); err != nil {
			return c, err
		}
	}
	c.stale(accepted, used, sourceCoriolis, sourceCoriolisDevelop)
	return c, nil
}

// coriolisSpecials is coriolis-data's modifications/specials.json: each
// effect's symbol and recipe.
type coriolisSpecials map[string]struct {
	EDName     string         `json:"edname"`
	Components coriolisRecipe `json:"components"`
}

// effectPair names a pair of an effect and a module group that takes it, as
// the manifest names a difference in which groups take an effect.
func effectPair(symbol string, g gamedata.ModuleGroup) string {
	return symbol + "/" + string(g)
}

// crossCheckEffects compares the experimental effects table with
// coriolis-data's modifications/specials.json, for the recipes, and with the
// specials lists of modifications/modules.json, for which module group takes
// which effect. Every effect of specials.json must be a row of the table,
// with the same recipe, none equalling none; and for every module group
// coriolis-data gives a list for, the table's effects of the group must be
// the list's. A symbol the table lacks is a difference of its row, and its
// pairs are not compared again; a list of a kind of module the check does
// not map to a module group is unknown.
func crossCheckEffects(specials, modules []byte, accepted []gamedata.AcceptedDifference) (crossCount, error) {
	c := crossCount{Table: "experimental_effects", Source: sourceCoriolis}
	var sp coriolisSpecials
	if err := json.Unmarshal(specials, &sp); err != nil {
		return c, fmt.Errorf("specials.json: %w", err)
	}
	var mods map[string]struct {
		Specials []string `json:"specials"`
	}
	if err := json.Unmarshal(modules, &mods); err != nil {
		return c, fmt.Errorf("modules.json: %w", err)
	}
	if len(sp) == 0 || len(mods) == 0 {
		return c, errors.New("specials.json or modules.json: nothing to compare")
	}
	used := map[int]bool{}
	absent := map[string]bool{}
	for _, key := range slices.Sorted(maps.Keys(sp)) {
		c.Rows++
		symbol := gamedata.Normalize(cmp.Or(strings.TrimSpace(sp[key].EDName), key))
		e, ok := gamedata.EffectBySymbol(symbol)
		if !ok {
			absent[symbol] = true
			c.differ(accepted, used, c.Source, symbol, "row", "no", "yes")
			continue
		}
		c.Compared++
		theirs, err := sp[key].Components.text()
		if err != nil {
			c.Problems = append(c.Problems, fmt.Sprintf("%s: %v", symbol, err))
			continue
		}
		if ours := recipeText(e.Ingredients, 0); ours != theirs {
			c.differ(accepted, used, c.Source, symbol, "recipe", ours, theirs)
		}
	}
	theirs := map[gamedata.ModuleGroup]map[string]bool{}
	for _, key := range slices.Sorted(maps.Keys(mods)) {
		list := mods[key].Specials
		if len(list) == 0 {
			continue
		}
		g, ok := coriolisOfferGroups[key]
		if !ok {
			c.Unknown += len(list)
			c.Problems = append(c.Problems, key+": a kind of module the check does not map to a module group")
			continue
		}
		if theirs[g] == nil {
			theirs[g] = map[string]bool{}
		}
		for _, s := range list {
			theirs[g][gamedata.Normalize(s)] = true
		}
	}
	for _, g := range slices.Sorted(maps.Keys(theirs)) {
		ours := map[string]bool{}
		for _, e := range gamedata.EffectsFor(g) {
			ours[e.Symbol] = true
			if !theirs[g][e.Symbol] {
				c.differ(accepted, used, c.Source, effectPair(e.Symbol, g), "takes", "yes", "no")
			}
		}
		for _, s := range slices.Sorted(maps.Keys(theirs[g])) {
			if ours[s] {
				continue
			}
			if _, known := gamedata.EffectBySymbol(s); !known {
				if !absent[s] {
					c.differ(accepted, used, c.Source, s, "row", "no", "yes")
					absent[s] = true
				}
				continue
			}
			c.differ(accepted, used, c.Source, effectPair(s, g), "takes", "no", "yes")
		}
	}
	c.stale(accepted, used, c.Source)
	return c, nil
}

// crossCheckRanks compares the rank names table with FDevIDs' rank files,
// one for each ladder of fdevidsRankFiles, given by ladder. For every number
// in a file, the table must hold it, and the names must agree when both are
// compared without spaces, hyphens and capitals: FDevIDs writes
// MostlyHarmless and Semi Professional. A difference is named by the rank's
// key in the table, the ladder, a slash and the number. A ladder of
// fdevidsRankFiles with no file given is a problem.
func crossCheckRanks(files map[string][]byte, accepted []gamedata.AcceptedDifference) (crossCount, error) {
	c := crossCount{Table: "ranks", Source: "fdevids"}
	used := map[int]bool{}
	for _, f := range fdevidsRankFiles {
		src, ok := files[f.ladder]
		if !ok {
			c.Problems = append(c.Problems, f.ladder+": no file of FDevIDs given")
			continue
		}
		r, col, err := readCSV(f.file, src, "number", "name")
		if err != nil {
			return c, err
		}
		c.Ladders++
		for {
			rec, err := r.Read()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				return c, fmt.Errorf("%s: %w", f.file, err)
			}
			c.Rows++
			n, err := strconv.Atoi(strings.TrimSpace(rec[col["number"]]))
			if err != nil {
				return c, fmt.Errorf("%s: number %q is not a whole number", f.file, rec[col["number"]])
			}
			code := fmt.Sprintf("%s/%d", f.ladder, n)
			ours, ok := gamedata.RankName(f.ladder, n)
			if !ok {
				c.Unknown++
				c.Problems = append(c.Problems, code+": not in the table")
				continue
			}
			c.Compared++
			if theirs := strings.TrimSpace(rec[col["name"]]); rankNameKey(ours) != rankNameKey(theirs) {
				c.differ(accepted, used, c.Source, code, "name", ours, theirs)
			}
		}
	}
	c.stale(accepted, used, c.Source)
	return c, nil
}

// rankNameKey is a rank's name as the cross-check compares it: in lower
// case, without spaces and hyphens.
func rankNameKey(name string) string {
	return strings.NewReplacer(" ", "", "-", "").Replace(strings.ToLower(name))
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
	t.Run("blueprints", func(t *testing.T) {
		c, err := crossCheckBlueprints(fetch(t, coriolisBlueprintsURL), fetch(t, coriolisBlueprintsDevelopURL), gamedata.AcceptedDifferences("blueprints"))
		if err != nil {
			t.Fatal(err)
		}
		report(t, c)
		if c.Rows == 0 || c.Compared == 0 {
			t.Error("nothing was compared")
		}
	})
	t.Run("experimental_effects", func(t *testing.T) {
		c, err := crossCheckEffects(fetch(t, coriolisSpecialsURL), fetch(t, coriolisOffersURL), gamedata.AcceptedDifferences("experimental_effects"))
		if err != nil {
			t.Fatal(err)
		}
		report(t, c)
		if c.Rows == 0 || c.Compared == 0 {
			t.Error("nothing was compared")
		}
	})
	t.Run("ranks", func(t *testing.T) {
		files := map[string][]byte{}
		for _, f := range fdevidsRankFiles {
			files[f.ladder] = fetch(t, fdevidsBaseURL+f.file)
		}
		c, err := crossCheckRanks(files, gamedata.AcceptedDifferences("ranks"))
		if err != nil {
			t.Fatal(err)
		}
		report(t, c)
		if c.Ladders != len(fdevidsRankFiles) || c.Compared == 0 {
			t.Errorf("compared %d ranks of %d ladders, want every ladder FDevIDs has", c.Compared, c.Ladders)
		}
	})
}
