package gamedata

import "strings"

// ModuleGroup is the family a module belongs to: the modules of one group
// take the same engineering blueprints, as every frame shift drive does,
// whatever its model. A group is named by its key, such as
// "frame_shift_drive"; Name gives its English name.
//
// The groups are a closed list, written by hand: moduleGroups. Every row of
// the module table names one of them, and later tables that tie blueprints
// to modules name them too.
type ModuleGroup string

// moduleGroups is every group with its English name, in a fixed order: the
// core internals, the optional internals, the weapons and utilities, and the
// rest. Each key is in normal form and each name is used once.
var moduleGroups = []struct {
	group ModuleGroup
	name  string
}{
	{"armour", "Armour"},
	{"power_plant", "Power Plant"},
	{"thrusters", "Thrusters"},
	{"frame_shift_drive", "Frame Shift Drive"},
	{"life_support", "Life Support"},
	{"power_distributor", "Power Distributor"},
	{"sensors", "Sensors"},
	{"fuel_tank", "Fuel Tank"},

	{"shield_generator", "Shield Generator"},
	{"shield_cell_bank", "Shield Cell Bank"},
	{"hull_reinforcement_package", "Hull Reinforcement Package"},
	{"module_reinforcement_package", "Module Reinforcement Package"},
	{"meta_alloy_hull_reinforcement", "Meta Alloy Hull Reinforcement"},
	{"guardian_hull_reinforcement", "Guardian Hull Reinforcement"},
	{"guardian_module_reinforcement", "Guardian Module Reinforcement"},
	{"guardian_shield_reinforcement", "Guardian Shield Reinforcement"},
	{"guardian_fsd_booster", "Guardian FSD Booster"},
	{"cargo_rack", "Cargo Rack"},
	{"fuel_scoop", "Fuel Scoop"},
	{"refinery", "Refinery"},
	{"frame_shift_drive_interdictor", "Frame Shift Drive Interdictor"},
	{"auto_field_maintenance_unit", "Auto Field-Maintenance Unit"},
	{"detailed_surface_scanner", "Detailed Surface Scanner"},
	{"discovery_scanner", "Discovery Scanner"},
	{"docking_computer", "Docking Computer"},
	{"supercruise_assist", "Supercruise Assist"},
	{"planetary_approach_suite", "Planetary Approach Suite"},
	{"planetary_vehicle_hangar", "Planetary Vehicle Hangar"},
	{"vessel_hangar", "Vessel Hangar"},
	{"passenger_cabin", "Passenger Cabin"},
	{"experimental_weapon_stabiliser", "Experimental Weapon Stabiliser"},
	{"colonisation_suite", "Colonisation Suite"},
	{"emissions_sink_stabiliser", "Emissions Sink Stabiliser"},
	{"collector_limpet_controller", "Collector Limpet Controller"},
	{"fuel_transfer_limpet_controller", "Fuel Transfer Limpet Controller"},
	{"hatch_breaker_limpet_controller", "Hatch Breaker Limpet Controller"},
	{"prospector_limpet_controller", "Prospector Limpet Controller"},
	{"repair_limpet_controller", "Repair Limpet Controller"},
	{"decontamination_limpet_controller", "Decontamination Limpet Controller"},
	{"recon_limpet_controller", "Recon Limpet Controller"},
	{"research_limpet_controller", "Research Limpet Controller"},
	{"multi_limpet_controller", "Multi Limpet Controller"},

	{"pulse_laser", "Pulse Laser"},
	{"burst_laser", "Burst Laser"},
	{"beam_laser", "Beam Laser"},
	{"cannon", "Cannon"},
	{"fragment_cannon", "Fragment Cannon"},
	{"multi_cannon", "Multi-Cannon"},
	{"plasma_accelerator", "Plasma Accelerator"},
	{"rail_gun", "Rail Gun"},
	{"missile_rack", "Missile Rack"},
	{"mine_launcher", "Mine Launcher"},
	{"fsd_destabiliser_mine_launcher", "FSD Destabiliser Mine Launcher"},
	{"torpedo_pylon", "Torpedo Pylon"},
	{"remote_release_flak_launcher", "Remote Release Flak Launcher"},
	{"flechette_launcher", "Flechette Launcher"},
	{"shock_cannon", "Shock Cannon"},
	{"plasma_shock_accelerator", "Plasma Shock Accelerator"},
	{"plasma_repeater", "Plasma Repeater"},
	{"enzyme_missile_rack", "Enzyme Missile Rack"},
	{"extraction_missile", "Extraction Missile"},
	{"ax_missile_rack", "Anti-Xeno Missile Rack"},
	{"ax_multi_cannon", "Anti-Xeno Multi-Cannon"},
	{"guardian_gauss_cannon", "Guardian Gauss Cannon"},
	{"guardian_plasma_charger", "Guardian Plasma Charger"},
	{"guardian_shard_cannon", "Guardian Shard Cannon"},
	{"guardian_nanite_torpedo_pylon", "Guardian Nanite Torpedo Pylon"},
	{"mining_laser", "Mining Laser"},
	{"abrasion_blaster", "Abrasion Blaster"},
	{"seismic_charge_launcher", "Seismic Charge Launcher"},
	{"sub_surface_displacement_missile", "Sub-Surface Displacement Missile"},
	{"mining_volley_repeater", "Mining Volley Repeater"},

	{"chaff_launcher", "Chaff Launcher"},
	{"electronic_countermeasure", "Electronic Countermeasure"},
	{"heat_sink_launcher", "Heat Sink Launcher"},
	{"caustic_sink_launcher", "Caustic Sink Launcher"},
	{"point_defence", "Point Defence"},
	{"shield_booster", "Shield Booster"},
	{"manifest_scanner", "Manifest Scanner"},
	{"frame_shift_wake_scanner", "Frame Shift Wake Scanner"},
	{"kill_warrant_scanner", "Kill Warrant Scanner"},
	{"pulse_wave_analyser", "Pulse Wave Analyser"},
	{"xeno_scanner", "Xeno Scanner"},
	{"shutdown_field_neutraliser", "Shutdown Field Neutraliser"},
	{"data_link_scanner", "Data Link Scanner"},
	{"composition_scanner", "Composition Scanner"},
	{"biological_scanner", "Biological Scanner"},
	{"scanner_scrambler", "Scanner Scrambler"},
	{"manifest_scan_neutraliser", "Manifest Scan Neutraliser"},

	{"cargo_hatch", "Cargo Hatch"},
	{"cockpit", "Cockpit"},
	{"string_lights", "String Lights"},
}

// groupAbbreviations are the short names players type for a kind, each with
// the kind it means. It is the one table of abbreviations: FindModuleGroups
// and WriteOutAbbreviations both read it. One is listed only when the
// word-fit step would otherwise read it as other kinds: "FSD" is a word of
// "Guardian FSD Booster" and of "FSD Destabiliser Mine Launcher", and
// without this row it would name those kinds, not Frame Shift Drive. Each
// is written as abbreviationKey gives it,
// and is no kind's name.
var groupAbbreviations = []struct {
	abbreviation string
	group        ModuleGroup
}{
	{"fsd", "frame_shift_drive"},
}

// abbreviationKey is a typed name as groupAbbreviations is written: its
// words in lower case, a final "s" dropped from each, run together. So "FSD"
// and "FSDs" both give "fsd".
func abbreviationKey(name string) string {
	return strings.Join(droppingS(wordsOf(name)), "")
}

// abbreviated returns the kind a typed word abbreviates, read as
// abbreviationKey reads it, or false when it is no abbreviation of the
// table.
func abbreviated(word string) (ModuleGroup, bool) {
	key := abbreviationKey(word)
	if key == "" {
		return "", false
	}
	for _, a := range groupAbbreviations {
		if a.abbreviation == key {
			return a.group, true
		}
	}
	return "", false
}

// WriteOutAbbreviations returns name with each word that is an abbreviation
// of groupAbbreviations replaced by the English name of its kind, and
// whether any word was. A word is a run of letters and digits, as wordsOf
// reads one, and is read as abbreviationKey reads a name: in any case, with
// a final "s" dropped. So "FSD", "fsd" and "FSDs" give "Frame Shift Drive",
// and "FSD (SCO)" gives "Frame Shift Drive (SCO)". What stands between the
// words is kept as typed. A name with no abbreviation in it comes back as
// typed, with changed false.
//
// It writes out every word that is an abbreviation, even in a name a list
// holds as typed, such as "Guardian FSD Booster": a caller tries the name
// as typed first.
func WriteOutAbbreviations(name string) (written string, changed bool) {
	var b strings.Builder
	rest := name
	for rest != "" {
		start := strings.IndexFunc(rest, isWordRune)
		if start < 0 {
			b.WriteString(rest)
			break
		}
		b.WriteString(rest[:start])
		rest = rest[start:]
		end := strings.IndexFunc(rest, func(r rune) bool { return !isWordRune(r) })
		if end < 0 {
			end = len(rest)
		}
		word := rest[:end]
		rest = rest[end:]
		if g, ok := abbreviated(word); ok {
			b.WriteString(g.Name())
			changed = true
			continue
		}
		b.WriteString(word)
	}
	if !changed {
		return name, false
	}
	return b.String(), true
}

// ModuleGroups returns every group, in a fixed order. Each call returns a new
// slice.
func ModuleGroups() []ModuleGroup {
	out := make([]ModuleGroup, len(moduleGroups))
	for i, g := range moduleGroups {
		out[i] = g.group
	}
	return out
}

// Name returns the group's English name, or "" for a key that is not a
// group.
func (g ModuleGroup) Name() string {
	for _, e := range moduleGroups {
		if e.group == g {
			return e.name
		}
	}
	return ""
}

// Valid reports whether g is one of the groups.
func (g ModuleGroup) Valid() bool {
	return g.Name() != ""
}

// FindModuleGroup finds the one group a typed name means, as
// FindModuleGroups reads it. When the name names exactly one group it finds
// that group. When it names several it finds none, and its suggestions are
// the English names of every group it names, in the groups' order, so that
// a caller that needs one kind can offer them all. When it names none it
// returns the closest names instead.
func FindModuleGroup(name string) (g ModuleGroup, ok bool, suggestions []string) {
	groups, suggestions := FindModuleGroups(name)
	switch len(groups) {
	case 0:
		return "", false, suggestions
	case 1:
		return groups[0], true, nil
	}
	names := make([]string, len(groups))
	for i, g := range groups {
		names[i] = g.Name()
	}
	return "", false, names
}

// ModuleGroupNamed finds the one group whose own English name a typed name
// is: matched loosely, so case, spaces and punctuation are ignored
// (findLoose), or else once a final "s" is dropped from each word of both
// (findDroppingS). It reads no abbreviation and fits no name by its words:
// "FSD" and "limpet controller" are no kind's own name. These are the first
// two steps of FindModuleGroups.
func ModuleGroupNamed(name string) (ModuleGroup, bool) {
	g, ok, _ := moduleGroupNamed(name)
	return g, ok
}

// moduleGroupNamed is ModuleGroupNamed, with the closest names of its first
// step when it finds none, which FindModuleGroups offers when no step finds
// a group.
func moduleGroupNamed(name string) (g ModuleGroup, ok bool, suggestions []string) {
	all := ModuleGroups()
	if g, ok, suggestions = findLoose(name, all, ModuleGroup.Name); ok {
		return g, true, nil
	}
	if g, ok, _ := findDroppingS(name, all, ModuleGroup.Name, nil); ok {
		return g, true, nil
	}
	return "", false, suggestions
}

// FindModuleGroups finds every group a typed name names, in the groups'
// fixed order. It tries, in this order, and stops at the first that finds
// any:
//
//   - the one group whose own name the name is (ModuleGroupNamed): matched
//     loosely, or once a final "s" is dropped from each word of both;
//   - the one group whose own name the name is once its abbreviations are
//     written out (WriteOutAbbreviations, then ModuleGroupNamed), so "FSD"
//     names Frame Shift Drive and "FSD interdictor" Frame Shift Drive
//     Interdictor;
//   - every group whose name the name fits by its words, a final "s"
//     dropped from each word of both (fitsWordsDroppingS): the name is some
//     of the group name's words, kept in their order. So "limpet
//     controllers" names every limpet controller, and "laser" the four
//     kinds of laser.
//
// A group's own name always wins: "cannon" names Cannon alone, though other
// groups' names hold the word. An abbreviation is read before the word-fit
// step, so "FSD" never names Guardian FSD Booster or FSD Destabiliser Mine
// Launcher, which hold the word; "fsd booster" still names the first, by
// its words, since "Frame Shift Drive booster" is no kind's name. When
// nothing is found it returns the closest names instead.
func FindModuleGroups(name string) (groups []ModuleGroup, suggestions []string) {
	g, ok, suggestions := moduleGroupNamed(name)
	if ok {
		return []ModuleGroup{g}, nil
	}
	if written, changed := WriteOutAbbreviations(name); changed {
		if g, ok := ModuleGroupNamed(written); ok {
			return []ModuleGroup{g}, nil
		}
	}
	for _, g := range ModuleGroups() {
		if fitsWordsDroppingS(name, g.Name()) {
			groups = append(groups, g)
		}
	}
	if len(groups) > 0 {
		return groups, nil
	}
	return nil, suggestions
}
