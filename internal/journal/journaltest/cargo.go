package journaltest

import "time"

// The builders of the hold: the Cargo line and Cargo.json, which the game
// writes in the same shape. They follow the rules of the builders in
// lines.go. Goods are named by the game's own codes; every count is made up.

// CargoFile is the name of the side file the game writes the hold of the
// vessel the player is in to, whenever the cargo changes.
const CargoFile = "Cargo.json"

// The vessels a Cargo line or Cargo.json names.
const (
	CargoShip = "Ship"
	CargoSRV  = "SRV"
)

// CargoItem is one kind of goods in a hold.
type CargoItem struct {
	Name          string // the goods' code, written as given
	NameLocalised string // the display name; written only when given, as the game leaves it out for many goods
	MissionID     uint64 // written only when given, as the game does for goods of a mission
	Count         int    // written as given
	// Stolen is written as given: a count of units, as the game writes it,
	// or true or false, as older versions did. nil writes 0.
	Stolen any
	Omit   []string
}

// object returns the item as the game writes it.
func (it CargoItem) object() string {
	fields := []KeyValue{{"Name", it.Name}}
	if it.NameLocalised != "" {
		fields = append(fields, KeyValue{"Name_Localised", it.NameLocalised})
	}
	if it.MissionID != 0 {
		fields = append(fields, KeyValue{"MissionID", it.MissionID})
	}
	stolen := it.Stolen
	if stolen == nil {
		stolen = 0
	}
	fields = append(fields, KeyValue{"Count", it.Count}, KeyValue{"Stolen", stolen})
	return object(it.Omit, fields...)
}

// DefaultCargo is what a hold holds when it is given nothing: limpets, with
// the display name the game writes beside their code, and gold, with none.
var DefaultCargo = []CargoItem{
	{Name: "drones", NameLocalised: "Limpet", Count: 4},
	{Name: "gold", Count: 8},
}

// Cargo is the hold of the vessel the player is in, as the game writes it on
// a Cargo line (Line) and in Cargo.json (Content). The game leaves the list
// out of most Cargo lines: leave it out with Omit.
type Cargo struct {
	At        time.Time
	Vessel    string      // "" means CargoShip
	Count     int         // 0 means the sum of the items' counts
	Inventory []CargoItem // nil means DefaultCargo
	Omit      []string
}

// fields returns the keys of the line or the file, with the list of goods
// written by list.
func (c Cargo) fields(list func([]string) verbatim) []KeyValue {
	items := c.Inventory
	if items == nil {
		items = DefaultCargo
	}
	written := make([]string, len(items))
	count := 0
	for i, it := range items {
		written[i] = it.object()
		count += it.Count
	}
	return []KeyValue{
		{"Vessel", or(c.Vessel, CargoShip)},
		{"Count", or(c.Count, count)},
		{"Inventory", list(written)},
	}
}

// Line returns the Cargo line, with its list on the line.
func (c Cargo) Line() string {
	return build(c.At, "Cargo", c.Omit, c.fields(list)...)
}

// Content returns the content of Cargo.json, without its last line end: one
// item on a line, as the game writes the file. Write it with
// Folder.WriteSide.
func (c Cargo) Content() string {
	return build(c.At, "Cargo", c.Omit, c.fields(fileList)...)
}
