package journaltest

import (
	"os"
	"strings"
	"time"
)

// The side files are rewritten in place: the game truncates the file and
// writes it again, and the file keeps its identity. Each helper here opens
// the file, writes, and closes it at once, so the test holds nothing open
// while a reader runs, unless it asks to with HoldOpen.

// StatusFile is the name of the side file the game writes its cockpit state
// to.
const StatusFile = "Status.json"

// DefaultBalance is the made-up credit balance Status writes by default.
const DefaultBalance = 1000000

// Status is the content of Status.json while the game runs, on one line as
// the game writes it. Write it with Folder.WriteSide. Flags and the other
// keys of the cockpit are written and not read.
type Status struct {
	At         time.Time
	Balance    int64  // 0 means DefaultBalance
	LegalState string // "" means DefaultLegalState; Empty writes an empty word
	Omit       []string
}

// Line returns the file's content, without its line end.
func (s Status) Line() string {
	return build(s.At, "Status", s.Omit,
		KeyValue{"Flags", 16777240},
		KeyValue{"Flags2", 0},
		KeyValue{"Pips", []int{4, 4, 4}},
		KeyValue{"FireGroup", 0},
		KeyValue{"GuiFocus", 0},
		KeyValue{"Fuel", map[string]any{"FuelMain": 2.0, "FuelReservoir": 0.5}},
		KeyValue{"Cargo", 0.0},
		KeyValue{"LegalState", orText(s.LegalState, DefaultLegalState)},
		KeyValue{"Balance", or(s.Balance, DefaultBalance)},
	)
}

// StatusClosed returns the content of Status.json the game writes when it
// closes, without its line end: the timestamp, the event and Flags 0, and
// nothing else.
func StatusClosed(at time.Time) string {
	if at.IsZero() {
		at = DefaultTime
	}
	return "{ " + encode("timestamp") + ":" + encode(at.UTC().Format(time.RFC3339)) +
		`, "event":"Status", "Flags":0 }`
}

// WriteSide writes the side file name whole, in place: content and the CR
// LF the game ends every side file with. It creates the file when it is
// absent.
func (f *Folder) WriteSide(name, content string) {
	f.tb.Helper()
	f.rewrite(name, content+CRLF)
}

// EmptySide empties the side file name in place, as the game does for a
// moment before it writes the file again. It creates the file when it is
// absent.
func (f *Folder) EmptySide(name string) {
	f.tb.Helper()
	f.rewrite(name, "")
}

// HalfSide writes the first half of content to the side file name, in
// place, as a reader could catch it while the game writes.
func (f *Folder) HalfSide(name, content string) {
	f.tb.Helper()
	f.rewrite(name, content[:len(content)/2])
}

// RemoveSide removes the side file name. It fails the test if the file is
// absent.
func (f *Folder) RemoveSide(name string) {
	f.tb.Helper()
	if err := os.Remove(f.Path(name)); err != nil {
		f.tb.Fatalf("journaltest: remove %s: %v", name, err)
	}
}

// HoldOpen opens the existing file name for writing and holds it open, as
// the game holds a file it writes, until release is called or the test
// ends. It writes nothing.
func (f *Folder) HoldOpen(name string) (release func()) {
	f.tb.Helper()
	w, err := os.OpenFile(f.Path(name), os.O_WRONLY, 0)
	if err != nil {
		f.tb.Fatalf("journaltest: hold %s open: %v", name, err)
	}
	held := &File{tb: f.tb, name: name, w: w}
	f.tb.Cleanup(held.close)
	return held.close
}

// rewrite truncates the file name in place and writes content to it.
func (f *Folder) rewrite(name, content string) {
	f.tb.Helper()
	w, err := os.OpenFile(f.Path(name), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		f.tb.Fatalf("journaltest: rewrite %s: %v", name, err)
	}
	_, werr := w.WriteString(content)
	cerr := w.Close()
	if werr != nil {
		f.tb.Fatalf("journaltest: write %s: %v", name, werr)
	}
	if cerr != nil {
		f.tb.Fatalf("journaltest: close %s: %v", name, cerr)
	}
}

// The names of the side files of the modules panel and of the plotted
// route.
const (
	ModulesInfoFile = "ModulesInfo.json"
	NavRouteFile    = "NavRoute.json"
)

// ModuleDraw is one module of ModulesInfo.json.
type ModuleDraw struct {
	Slot     string  // written as given
	Item     string  // the module's code, written plain as the file does
	Power    float64 // megawatts, written as given
	Priority int     // written as given
	Omit     []string
}

// DefaultModuleDraws are the modules ModulesInfo lists when it is given
// none, with made-up figures.
var DefaultModuleDraws = []ModuleDraw{
	{Slot: "MainEngines", Item: "int_engine_size2_class1", Power: 2.0},
	{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size2_class1", Power: 0.16},
	{Slot: "LifeSupport", Item: "int_lifesupport_size1_class1", Power: 0.32, Priority: 1},
}

// ModulesInfo is the content of ModulesInfo.json, which the game writes when
// the cockpit's right-hand modules panel is opened and a figure has changed.
// Write it with Folder.WriteSide.
type ModulesInfo struct {
	At      time.Time
	Modules []ModuleDraw // nil means DefaultModuleDraws
	Omit    []string
}

// Content returns the file's content, without its last line end: one
// module on a line, as the game writes the file.
func (m ModulesInfo) Content() string {
	draws := m.Modules
	if draws == nil {
		draws = DefaultModuleDraws
	}
	items := make([]string, len(draws))
	for i, d := range draws {
		items[i] = object(d.Omit,
			KeyValue{"Slot", d.Slot},
			KeyValue{"Item", d.Item},
			KeyValue{"Power", d.Power},
			KeyValue{"Priority", d.Priority},
		)
	}
	return build(m.At, "ModuleInfo", m.Omit, KeyValue{"Modules", fileList(items)})
}

// RouteStop is one system of NavRoute.json.
type RouteStop struct {
	StarSystem    string     // written as given
	SystemAddress uint64     // written as given
	StarPos       [3]float64 // written as given
	StarClass     string     // written as given
	Omit          []string
}

// DefaultRoute is the route NavRoute lists when it is given none: three
// well-known systems at their public coordinates, with made-up addresses.
var DefaultRoute = []RouteStop{
	{StarSystem: DefaultSystem, SystemAddress: DefaultSystemAddress, StarPos: [3]float64{0, 0, 0}, StarClass: "G"},
	{StarSystem: "Alpha Centauri", SystemAddress: DefaultSystemAddress + 1, StarPos: [3]float64{3.03125, -0.09375, 3.15625}, StarClass: "G"},
	{StarSystem: "Barnard's Star", SystemAddress: DefaultSystemAddress + 2, StarPos: [3]float64{-3.03125, 1.375, 4.9375}, StarClass: "M"},
}

// NavRoute is the content of NavRoute.json, which the game writes when the
// player plots a route in the galaxy map. Write it with Folder.WriteSide.
type NavRoute struct {
	At    time.Time
	Route []RouteStop // nil means DefaultRoute
	Omit  []string
}

// Content returns the file's content, without its last line end: one stop
// on a line, as the game writes the file.
func (n NavRoute) Content() string {
	stops := n.Route
	if stops == nil {
		stops = DefaultRoute
	}
	items := make([]string, len(stops))
	for i, s := range stops {
		items[i] = object(s.Omit,
			KeyValue{"StarSystem", s.StarSystem},
			KeyValue{"SystemAddress", s.SystemAddress},
			KeyValue{"StarPos", s.StarPos},
			KeyValue{"StarClass", s.StarClass},
		)
	}
	return build(n.At, "NavRoute", n.Omit, KeyValue{"Route", fileList(items)})
}

// NavRouteClear returns the content of NavRoute.json after the player
// cleared the route, without its last line end: the event NavRouteClear
// and an empty list.
func NavRouteClear(at time.Time) string {
	return build(at, "NavRouteClear", nil, KeyValue{"Route", fileList(nil)})
}

// fileList writes a list of objects as the game writes one in a side file:
// each object on a line of its own, with CR LF line ends.
func fileList(items []string) verbatim {
	if len(items) == 0 {
		return "[ " + CRLF + " ]"
	}
	return verbatim("[ " + CRLF + strings.Join(items, ","+CRLF) + CRLF + " ]")
}
