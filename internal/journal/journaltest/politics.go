package journaltest

// The politics of a system, as the three place lines, Location, FSDJump and
// CarrierJump, write them: the system's allegiance, government, security and
// controlling faction, its Powerplay keys, its factions and its conflicts.
// They follow the rules of the builders in lines.go, but for one: the zero
// value of Politics writes none of its keys, so that a place line given none
// is, byte for byte, the line the builder wrote before the politics were
// read. Every Power, faction and value is made up.

// Politics is what a place line says of the politics of its system.
type Politics struct {
	// The texts of the system, each written only when given; Empty writes an
	// empty text, as the game writes the allegiance of a system with none.
	Allegiance          string // SystemAllegiance
	Government          string // SystemGovernment, a symbol such as "$government_Democracy;"
	GovernmentLocalised string // SystemGovernment_Localised
	Security            string // SystemSecurity, a symbol such as "$SYSTEM_SECURITY_high;"
	SecurityLocalised   string // SystemSecurity_Localised

	// ControllingFaction is the Name of SystemFaction, which is written only
	// when it is given; Empty writes an empty name.
	ControllingFaction string
	// ControllingFactionState is the FactionState of SystemFaction, written
	// only when given.
	ControllingFactionState string

	// Powerplay is the system's Powerplay keys; nil writes none.
	Powerplay *SystemPowerplay
	// Factions is written only when not nil; an empty list writes [ ].
	Factions []Faction
	// Conflicts is written only when not nil; an empty list writes [ ].
	Conflicts []Conflict
}

// SystemPowerplay is the Powerplay keys of a place line.
type SystemPowerplay struct {
	State            string             // PowerplayState; "" means "Exploited"; Empty writes ""
	ControllingPower string             // written only when given; Empty writes an empty name
	Powers           []string           // written only when not nil
	ControlProgress  any                // PowerplayStateControlProgress; written only when not nil
	Reinforcement    any                // PowerplayStateReinforcement; written only when not nil
	Undermining      any                // PowerplayStateUndermining; written only when not nil
	ConflictProgress []ConflictProgress // PowerplayConflictProgress; written only when not nil
}

// ConflictProgress is one entry of PowerplayConflictProgress.
type ConflictProgress struct {
	Power    string  // written as given
	Progress float64 // ConflictProgress, written as given
	Omit     []string
}

// Faction is one entry of Factions.
type Faction struct {
	Name               string  // written as given, an empty name among them
	FactionState       string  // "" means "None"
	Government         string  // "" means "Democracy"
	Influence          float64 // written as given
	Allegiance         string  // "" means "Independent"
	Happiness          string  // "" means "$Faction_HappinessBand2;"; Empty writes ""
	HappinessLocalised string  // "" means "Happy"; Empty writes ""
	MyReputation       float64 // written as given
	ActiveStates       []string
	PendingStates      []string
	RecoveringStates   []string
	Omit               []string
}

// Conflict is one entry of Conflicts.
type Conflict struct {
	WarType  string // "" means "war"
	Status   string // "" means "active"; Empty writes ""
	Faction1 ConflictSide
	Faction2 ConflictSide
	Omit     []string
}

// ConflictSide is one side of a conflict.
type ConflictSide struct {
	Name  string // written as given
	Stake string // written as given, an empty stake among them
	// StakeLocalised is the stake's display text, written after Stake as
	// given; nil writes no key, as the line of before.
	StakeLocalised any
	WonDays        int
	Omit           []string
}

// systemKeys are the keys of the texts of the system, which the game writes
// after StarPos.
func (p Politics) systemKeys() []KeyValue {
	var out []KeyValue
	out = appendText(out, "SystemAllegiance", p.Allegiance)
	out = appendText(out, "SystemGovernment", p.Government)
	out = appendText(out, "SystemGovernment_Localised", p.GovernmentLocalised)
	out = appendText(out, "SystemSecurity", p.Security)
	out = appendText(out, "SystemSecurity_Localised", p.SecurityLocalised)
	return out
}

// powerplayKeys are the Powerplay keys, which the game writes after the
// body.
func (p Politics) powerplayKeys() []KeyValue {
	pp := p.Powerplay
	if pp == nil {
		return nil
	}
	var out []KeyValue
	out = appendText(out, "ControllingPower", pp.ControllingPower)
	if pp.Powers != nil {
		out = append(out, KeyValue{"Powers", pp.Powers})
	}
	out = append(out, KeyValue{"PowerplayState", orText(pp.State, "Exploited")})
	for _, kv := range []KeyValue{
		{"PowerplayStateControlProgress", pp.ControlProgress},
		{"PowerplayStateReinforcement", pp.Reinforcement},
		{"PowerplayStateUndermining", pp.Undermining},
	} {
		if kv.Value != nil {
			out = append(out, kv)
		}
	}
	if pp.ConflictProgress != nil {
		entries := make([]string, 0, len(pp.ConflictProgress))
		for _, c := range pp.ConflictProgress {
			entries = append(entries, object(c.Omit, KeyValue{"Power", c.Power}, KeyValue{"ConflictProgress", c.Progress}))
		}
		out = append(out, KeyValue{"PowerplayConflictProgress", list(entries)})
	}
	return out
}

// listKeys are the factions, the controlling faction and the conflicts,
// which the game writes last.
func (p Politics) listKeys() []KeyValue {
	var out []KeyValue
	if p.Factions != nil {
		entries := make([]string, 0, len(p.Factions))
		for _, f := range p.Factions {
			entries = append(entries, f.object())
		}
		out = append(out, KeyValue{"Factions", list(entries)})
	}
	if p.ControllingFaction != "" {
		faction := []KeyValue{{"Name", orText(p.ControllingFaction, "")}}
		if p.ControllingFactionState != "" {
			faction = append(faction, KeyValue{"FactionState", p.ControllingFactionState})
		}
		out = append(out, KeyValue{"SystemFaction", verbatim(object(nil, faction...))})
	}
	if p.Conflicts != nil {
		entries := make([]string, 0, len(p.Conflicts))
		for _, c := range p.Conflicts {
			entries = append(entries, c.object())
		}
		out = append(out, KeyValue{"Conflicts", list(entries)})
	}
	return out
}

// object returns the faction as the game writes it.
func (f Faction) object() string {
	fields := []KeyValue{
		{"Name", f.Name},
		{"FactionState", or(f.FactionState, "None")},
		{"Government", or(f.Government, "Democracy")},
		{"Influence", f.Influence},
		{"Allegiance", or(f.Allegiance, "Independent")},
		{"Happiness", orText(f.Happiness, "$Faction_HappinessBand2;")},
		{"Happiness_Localised", orText(f.HappinessLocalised, "Happy")},
		{"MyReputation", f.MyReputation},
	}
	for _, states := range []struct {
		key    string
		states []string
		trend  bool
	}{
		{"PendingStates", f.PendingStates, true},
		{"RecoveringStates", f.RecoveringStates, true},
		{"ActiveStates", f.ActiveStates, false},
	} {
		if states.states == nil {
			continue
		}
		entries := make([]string, 0, len(states.states))
		for _, s := range states.states {
			entry := []KeyValue{{"State", s}}
			if states.trend {
				entry = append(entry, KeyValue{"Trend", 0})
			}
			entries = append(entries, object(nil, entry...))
		}
		fields = append(fields, KeyValue{states.key, list(entries)})
	}
	return object(f.Omit, fields...)
}

// object returns the conflict as the game writes it.
func (c Conflict) object() string {
	return object(c.Omit,
		KeyValue{"WarType", or(c.WarType, "war")},
		KeyValue{"Status", orText(c.Status, "active")},
		KeyValue{"Faction1", verbatim(c.Faction1.object())},
		KeyValue{"Faction2", verbatim(c.Faction2.object())},
	)
}

// object returns the side as the game writes it.
func (s ConflictSide) object() string {
	fields := []KeyValue{{"Name", s.Name}, {"Stake", s.Stake}}
	if s.StakeLocalised != nil {
		fields = append(fields, KeyValue{"Stake_Localised", s.StakeLocalised})
	}
	return object(s.Omit, append(fields, KeyValue{"WonDays", s.WonDays})...)
}

// appendText appends a text key when its value is given: Empty writes an
// empty text, and "" writes no key.
func appendText(out []KeyValue, key, value string) []KeyValue {
	if value == "" {
		return out
	}
	return append(out, KeyValue{key, orText(value, "")})
}
