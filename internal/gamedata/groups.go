package gamedata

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

	{"cargo_hatch", "Cargo Hatch"},
	{"cockpit", "Cockpit"},
	{"string_lights", "String Lights"},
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

// FindModuleGroup finds the group a typed name means, matched loosely
// against the groups' English names: case, spaces and punctuation are
// ignored. A name that matches none is then tried with a final "s" dropped
// from each word of both (findDroppingS). When neither finds one it returns
// the closest names instead.
func FindModuleGroup(name string) (g ModuleGroup, ok bool, suggestions []string) {
	groups := ModuleGroups()
	if g, ok, suggestions = findLoose(name, groups, ModuleGroup.Name); ok {
		return g, true, nil
	}
	return findDroppingS(name, groups, ModuleGroup.Name, suggestions)
}
