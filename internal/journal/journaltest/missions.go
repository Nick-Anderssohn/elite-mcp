package journaltest

import "time"

// The builders of the mission lines: the acceptance, the ends, the redirect
// and the cargo depot line, and the entries of the login's Missions line.
// They follow the rules of the builders in lines.go: the game's key names in
// the game's order, a zero value means the made-up default, Omit leaves keys
// out, and the Unread keys come last. Each also writes keys of the game's own
// that the reader does not read. Every mission, id and amount is made up; the
// systems and stations are well-known public ones.

// The made-up defaults of the mission lines. DefaultMissionID, the id of
// every mission line given none, is with the material lines' defaults.
const (
	DefaultMissionName    = "Mission_Delivery"
	DefaultMissionTitle   = "Deliver 20 units of Gold"
	DefaultMissionFaction = "Made Up Faction"
	// DefaultMissionSystem and DefaultMissionStation are where an
	// acceptance sends the player when it is given no destination.
	DefaultMissionSystem    = "Barnard's Star"
	DefaultMissionStation   = "Miller Depot"
	DefaultMissionReward    = 50000
	DefaultMissionCommodity = "$Gold_Name;"
	DefaultMissionGoods     = "Gold"
	DefaultMissionCount     = 20
	// DefaultMissionLength is how long after its acceptance a mission given
	// no expiry expires.
	DefaultMissionLength = 48 * time.Hour
)

// ListedMission is one mission of a list of the Missions line.
type ListedMission struct {
	MissionID uint64 // 0 means DefaultMissionID
	Name      string // "" means DefaultMissionName
	// NameLocalised is the mission's title, written after Name as given; nil
	// writes no key, as the line of before.
	NameLocalised any
	Passenger     bool
	Expires       int64 // the seconds left; written as given
	Omit          []string
}

// listedMissions writes a list of the Missions line: empty, as the game
// writes it, when there is none.
func listedMissions(ms []ListedMission) any {
	if len(ms) == 0 {
		return []any{}
	}
	items := make([]string, len(ms))
	for i, m := range ms {
		fields := []KeyValue{
			{"MissionID", or(m.MissionID, DefaultMissionID)},
			{"Name", or(m.Name, DefaultMissionName)},
		}
		if m.NameLocalised != nil {
			fields = append(fields, KeyValue{"Name_Localised", m.NameLocalised})
		}
		fields = append(fields,
			KeyValue{"PassengerMission", m.Passenger},
			KeyValue{"Expires", m.Expires},
		)
		items[i] = object(m.Omit, fields...)
	}
	return list(items)
}

// everyMissions is the Missions line Every writes: one mission in each list.
func everyMissions(omit []string) Missions {
	return Missions{
		Active:   []ListedMission{{MissionID: 1, NameLocalised: "Made Up Title", Expires: 86400}},
		Failed:   []ListedMission{{MissionID: 2, NameLocalised: "Made Up Failed Title"}},
		Complete: []ListedMission{{MissionID: 3, NameLocalised: "Made Up Complete Title"}},
		Omit:     omit,
	}
}

// MissionAccepted is the line the game writes when the player takes a
// mission: the one line with its details. The keys of a kill mission, of a
// settlement and of a target are written only when given, as the game does;
// so is Target, the name of a pilot to kill, which the reader never reads.
type MissionAccepted struct {
	At                    time.Time
	MissionID             uint64 // 0 means DefaultMissionID
	Name                  string // "" means DefaultMissionName
	LocalisedName         string // "" means DefaultMissionTitle
	Faction               string // "" means DefaultMissionFaction
	Commodity             string // "" means DefaultMissionCommodity
	CommodityLocalised    string // "" means DefaultMissionGoods
	Count                 int    // 0 means DefaultMissionCount
	TargetType            string
	TargetTypeLocalised   string
	TargetFaction         string
	KillCount             int
	Target                string
	DestinationSystem     string    // "" means DefaultMissionSystem
	DestinationStation    string    // "" means DefaultMissionStation
	DestinationSettlement string    // written only when given
	Expiry                time.Time // the zero value means DefaultMissionLength after the line's time
	Wing                  bool
	Reward                int64 // 0 means DefaultMissionReward
	Omit                  []string
}

// Line returns the line.
func (m MissionAccepted) Line() string {
	at := m.At
	if at.IsZero() {
		at = DefaultTime
	}
	expiry := m.Expiry
	if expiry.IsZero() {
		expiry = at.Add(DefaultMissionLength)
	}
	fields := []KeyValue{
		{"Faction", or(m.Faction, DefaultMissionFaction)},
		{"Name", or(m.Name, DefaultMissionName)},
		{"LocalisedName", or(m.LocalisedName, DefaultMissionTitle)},
		{"Commodity", or(m.Commodity, DefaultMissionCommodity)},
		{"Commodity_Localised", or(m.CommodityLocalised, DefaultMissionGoods)},
		{"Count", or(m.Count, DefaultMissionCount)},
	}
	for _, kv := range []KeyValue{
		{"TargetType", m.TargetType}, {"TargetType_Localised", m.TargetTypeLocalised},
		{"TargetFaction", m.TargetFaction}, {"Target", m.Target},
	} {
		if kv.Value != "" {
			fields = append(fields, kv)
		}
	}
	if m.KillCount != 0 {
		fields = append(fields, KeyValue{"KillCount", m.KillCount})
	}
	fields = append(fields,
		KeyValue{"DestinationSystem", or(m.DestinationSystem, DefaultMissionSystem)},
		KeyValue{"DestinationStation", or(m.DestinationStation, DefaultMissionStation)},
	)
	if m.DestinationSettlement != "" {
		fields = append(fields, KeyValue{"DestinationSettlement", m.DestinationSettlement})
	}
	fields = append(fields,
		KeyValue{"Expiry", expiry.UTC().Format(time.RFC3339)},
		KeyValue{"Wing", m.Wing},
		KeyValue{"Influence", "++"},
		KeyValue{"Reputation", "++"},
		KeyValue{"Reward", or(m.Reward, DefaultMissionReward)},
		KeyValue{"MissionID", or(m.MissionID, DefaultMissionID)},
	)
	return build(m.At, "MissionAccepted", m.Omit, fields...)
}

// everyAcceptance is the acceptance Every writes: one with every key its
// builder can write, those of a kill mission, a settlement and a target
// among them.
func everyAcceptance(omit []string) MissionAccepted {
	return MissionAccepted{
		TargetType: "$MissionUtil_FactionTag_Pirate;", TargetTypeLocalised: "Pirates",
		TargetFaction: "Made Up Pirates", KillCount: 12, Target: "Made Up Target",
		DestinationSettlement: "Made Up Settlement", Omit: omit,
	}
}

// MissionFailed is the line the game writes when a mission fails.
type MissionFailed struct {
	At        time.Time
	MissionID uint64 // 0 means DefaultMissionID
	Omit      []string
}

// Line returns the line.
func (m MissionFailed) Line() string {
	return build(m.At, "MissionFailed", m.Omit, missionEndKeys(m.MissionID)...)
}

// MissionAbandoned is the line the game writes when the player abandons a
// mission.
type MissionAbandoned struct {
	At        time.Time
	MissionID uint64 // 0 means DefaultMissionID
	Omit      []string
}

// Line returns the line.
func (m MissionAbandoned) Line() string {
	return build(m.At, "MissionAbandoned", m.Omit, missionEndKeys(m.MissionID)...)
}

// missionEndKeys are the keys of a MissionFailed or MissionAbandoned line.
func missionEndKeys(id uint64) []KeyValue {
	return []KeyValue{
		{"Name", DefaultMissionName},
		{"LocalisedName", DefaultMissionTitle},
		{"MissionID", or(id, DefaultMissionID)},
		{"Fine", 5000},
	}
}

// MissionRedirected is the line the game writes when it sends a mission to
// another destination: by default, back to the default station.
type MissionRedirected struct {
	At                    time.Time
	MissionID             uint64 // 0 means DefaultMissionID
	Name                  string // "" means DefaultMissionName
	LocalisedName         string // "" means DefaultMissionTitle
	NewDestinationStation string // "" means DefaultStation
	NewDestinationSystem  string // "" means DefaultSystem
	OldDestinationStation string // "" means DefaultMissionStation
	OldDestinationSystem  string // "" means DefaultMissionSystem
	Omit                  []string
}

// Line returns the line.
func (m MissionRedirected) Line() string {
	return build(m.At, "MissionRedirected", m.Omit,
		KeyValue{"MissionID", or(m.MissionID, DefaultMissionID)},
		KeyValue{"Name", or(m.Name, DefaultMissionName)},
		KeyValue{"LocalisedName", or(m.LocalisedName, DefaultMissionTitle)},
		KeyValue{"NewDestinationStation", or(m.NewDestinationStation, DefaultStation)},
		KeyValue{"NewDestinationSystem", or(m.NewDestinationSystem, DefaultSystem)},
		KeyValue{"OldDestinationStation", or(m.OldDestinationStation, DefaultMissionStation)},
		KeyValue{"OldDestinationSystem", or(m.OldDestinationSystem, DefaultMissionSystem)},
	)
}

// CargoDepot is the line the game writes when units of a mission's cargo
// are collected or delivered.
type CargoDepot struct {
	At                  time.Time
	MissionID           uint64 // 0 means DefaultMissionID
	ItemsCollected      int    // written as given
	ItemsDelivered      int    // written as given
	TotalItemsToDeliver int    // 0 means DefaultMissionCount
	Omit                []string
}

// Line returns the line.
func (c CargoDepot) Line() string {
	return build(c.At, "CargoDepot", c.Omit,
		KeyValue{"MissionID", or(c.MissionID, DefaultMissionID)},
		KeyValue{"UpdateType", "Deliver"},
		KeyValue{"CargoType", "Gold"},
		KeyValue{"CargoType_Localised", DefaultMissionGoods},
		KeyValue{"Count", 5},
		KeyValue{"StartMarketID", 0},
		KeyValue{"EndMarketID", DefaultMarketID},
		KeyValue{"ItemsCollected", c.ItemsCollected},
		KeyValue{"ItemsDelivered", c.ItemsDelivered},
		KeyValue{"TotalItemsToDeliver", or(c.TotalItemsToDeliver, DefaultMissionCount)},
		KeyValue{"Progress", 0.25},
	)
}
