package journal

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"path/filepath"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The game rewrites a side file in place: it truncates the file and writes
// it again, so a reader can catch it empty, and in principle half written.
// It was seen empty in about one read in ten of its changes, and whole again
// 50 ms later in all but two cases. A part of a JSON value is never a whole
// one, so a file that is whole was not caught in a write.
const (
	// sideTries is how many times in all a side file that is not whole is
	// read before it is "not ready".
	sideTries = 10
	// sideWait is the wait between two tries. Nine waits between ten tries
	// keep a side file's read under half a second.
	sideWait = 50 * time.Millisecond
)

// The side files read, by their names in the journal folder.
const (
	// statusFile is the side file the game writes its cockpit state to.
	statusFile = "Status.json"
	// modulesInfoFile is the side file of the cockpit's right-hand modules
	// panel: the power each module draws.
	modulesInfoFile = "ModulesInfo.json"
	// navRouteFile is the side file of the route plotted in the galaxy map.
	navRouteFile = "NavRoute.json"
	// cargoFile is the side file of the hold of the vessel the player is
	// in, rewritten whenever the cargo changes.
	cargoFile = "Cargo.json"
	// marketFile is the side file of the commodity market the player last
	// opened, rewritten each time the player opens one.
	marketFile = "Market.json"
)

// sideDecoder turns the whole content of a side file into its own timestamp
// and its value. ok is false when the content does not parse or lacks what
// the decoder requires. Whether such a file is not ready or unusable is
// readSide's to decide, not the decoder's. It returns no error, so that
// nothing of the file can leave the package in one.
type sideDecoder[T any] func(data []byte) (at time.Time, value T, ok bool)

// readSide is the one routine that reads a side file, for every side file:
// it opens the file, reads it whole and closes it at once. What it returns
// for a file, it decides for every side file:
//
//   - An absent file is commander.SideAbsent.
//   - Content that is empty or only white space, that cannot be read, or that
//     is not whole, one well-formed JSON value as json.Valid reports it, is
//     not ready: it is read again after a wait of sideWait, sideTries times in
//     all, and then is commander.SideNotReady.
//   - Content that is whole and that decode accepts is commander.SidePresent.
//   - Content that is whole and that decode refuses is commander.SideUnusable
//     at once, with no wait and no further try: the game truncates a side
//     file and writes it again, so a further try could only read the same
//     content, or a new file that the next call reads anyway.
//
// Neither SideNotReady nor SideUnusable is an error, and neither has an At or
// a Value.
//
// Every wait goes through wait. The error is the context's when it ends
// before the file is read, or wait's; nothing else is an error.
func readSide[T any](ctx context.Context, wait func(context.Context, time.Duration) error, path string, decode sideDecoder[T]) (commander.SideFile[T], error) {
	for try := 1; ; try++ {
		if err := ctx.Err(); err != nil {
			return commander.SideFile[T]{}, err
		}
		data, err := readFrom(path, 0)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return commander.SideFile[T]{State: commander.SideAbsent}, nil
		case err == nil && len(bytes.TrimSpace(data)) > 0 && json.Valid(data):
			if at, value, ok := decode(data); ok {
				return commander.SideFile[T]{State: commander.SidePresent, At: at, Value: value}, nil
			}
			return commander.SideFile[T]{State: commander.SideUnusable}, nil
		}
		if try == sideTries {
			return commander.SideFile[T]{State: commander.SideNotReady}, nil
		}
		if err := wait(ctx, sideWait); err != nil {
			return commander.SideFile[T]{}, err
		}
	}
}

// Status returns Status.json, read through the side-file routine. An
// absent file is commander.SideAbsent, a file that stayed empty or not whole
// through every try is commander.SideNotReady, and a whole file its decoder
// refuses is commander.SideUnusable: none is an error.
//
// It needs the folder only to exist: a folder with no journal file in it
// is not an error here. Its error is ctx's, the wait's, or a
// *commander.FolderError.
func (r *Reader) Status(ctx context.Context) (commander.SideFile[commander.Status], error) {
	return readSideIn(ctx, r, statusFile, decodeStatus)
}

// ModulePower returns ModulesInfo.json, read through the side-file routine,
// as Status returns Status.json.
func (r *Reader) ModulePower(ctx context.Context) (commander.SideFile[commander.ModulePower], error) {
	return readSideIn(ctx, r, modulesInfoFile, decodeModulesInfo)
}

// Route returns NavRoute.json, read through the side-file routine, as
// Status returns Status.json.
func (r *Reader) Route(ctx context.Context) (commander.SideFile[commander.Route], error) {
	return readSideIn(ctx, r, navRouteFile, decodeNavRoute)
}

// Cargo returns Cargo.json, read through the side-file routine, as Status
// returns Status.json.
func (r *Reader) Cargo(ctx context.Context) (commander.SideFile[commander.CargoFile], error) {
	return readSideIn(ctx, r, cargoFile, decodeCargoFile)
}

// Market returns Market.json, read through the side-file routine, as Status
// returns Status.json.
func (r *Reader) Market(ctx context.Context) (commander.SideFile[commander.MarketFile], error) {
	return readSideIn(ctx, r, marketFile, decodeMarketFile)
}

// readSideIn reads the side file name of r's folder through readSide. It
// needs the folder only to exist. Its error is ctx's, the wait's, or a
// *commander.FolderError.
func readSideIn[T any](ctx context.Context, r *Reader, name string, decode sideDecoder[T]) (commander.SideFile[T], error) {
	if err := ctx.Err(); err != nil {
		return commander.SideFile[T]{}, err
	}
	dir, err := r.where()
	if err != nil {
		return commander.SideFile[T]{}, err
	}
	return readSide(ctx, r.wait, filepath.Join(dir, name), decode)
}

// decodeStatus decodes Status.json. It requires the file's timestamp. The
// balance and the legal state are each kept only when the file holds them:
// the file the game writes when it closes holds neither. Flags and Flags2
// are not read.
func decodeStatus(data []byte) (time.Time, commander.Status, bool) {
	var raw struct {
		stamped
		Balance    field[int64]  `json:"Balance"`
		LegalState field[string] `json:"LegalState"`
	}
	if json.Unmarshal(data, &raw) != nil || !required(raw.Timestamp) {
		return time.Time{}, commander.Status{}, false
	}
	return raw.stamp().At, commander.Status{
		Balance:       raw.Balance.Value,
		HasBalance:    raw.Balance.Given,
		LegalState:    raw.LegalState.Value,
		HasLegalState: raw.LegalState.Given,
	}, true
}

// decodeModulesInfo decodes ModulesInfo.json. It requires the file's
// timestamp and its list of modules, and each module's slot and code. A
// module's power and its priority may each be absent, as the game leaves the
// power out for some modules: such a module has no figure, never 0. A power
// that is not a number still makes the file one the decoder refuses.
func decodeModulesInfo(data []byte) (time.Time, commander.ModulePower, bool) {
	var raw struct {
		stamped
		Modules field[[]struct {
			Slot     field[string]  `json:"Slot"`
			Item     field[string]  `json:"Item"`
			Power    field[float64] `json:"Power"`
			Priority field[int]     `json:"Priority"`
		}] `json:"Modules"`
	}
	if json.Unmarshal(data, &raw) != nil || !required(raw.Timestamp, raw.Modules) {
		return time.Time{}, commander.ModulePower{}, false
	}
	modules := make([]commander.ModuleDraw, 0, len(raw.Modules.Value))
	for _, m := range raw.Modules.Value {
		if !required(m.Slot, m.Item) {
			return time.Time{}, commander.ModulePower{}, false
		}
		modules = append(modules, commander.ModuleDraw{
			Slot:     m.Slot.Value,
			Item:     m.Item.Value,
			Power:    m.Power.opt(),
			Priority: m.Priority.opt(),
		})
	}
	return raw.stamp().At, commander.ModulePower{Modules: modules}, true
}

// decodeNavRoute decodes NavRoute.json. It requires the file's timestamp,
// its event, which may not be empty, and each stop's system, address,
// coordinates and star class.
// The list of stops is required too, but for a cleared route, whose list is
// empty when the game writes it at all.
func decodeNavRoute(data []byte) (time.Time, commander.Route, bool) {
	var raw struct {
		stamped
		Event field[string] `json:"event"`
		Route field[[]struct {
			StarSystem    field[string]                  `json:"StarSystem"`
			SystemAddress field[commander.SystemAddress] `json:"SystemAddress"`
			StarPos       field[[]float64]               `json:"StarPos"`
			StarClass     field[string]                  `json:"StarClass"`
		}] `json:"Route"`
	}
	if json.Unmarshal(data, &raw) != nil || !required(raw.Timestamp, raw.Event) || raw.Event.Value == "" ||
		(!raw.Route.Given && raw.Event.Value != commander.RouteClearEvent) {
		return time.Time{}, commander.Route{}, false
	}
	stops := make([]commander.RouteStop, 0, len(raw.Route.Value))
	for _, s := range raw.Route.Value {
		if !required(s.StarSystem, s.SystemAddress, s.StarPos, s.StarClass) || len(s.StarPos.Value) != 3 {
			return time.Time{}, commander.Route{}, false
		}
		stops = append(stops, commander.RouteStop{
			System:    s.StarSystem.Value,
			Address:   s.SystemAddress.Value,
			Pos:       [3]float64(s.StarPos.Value),
			StarClass: s.StarClass.Value,
		})
	}
	return raw.stamp().At, commander.Route{Event: raw.Event.Value, Stops: stops}, true
}

// decodeCargoFile decodes Cargo.json. It requires the file's timestamp and
// its list of goods, which the file always holds, and each item's code and
// count; the vessel and the count may be absent. A Stolen is read as on a
// Cargo line.
func decodeCargoFile(data []byte) (time.Time, commander.CargoFile, bool) {
	var raw rawHold
	if json.Unmarshal(data, &raw) != nil || !required(raw.Timestamp, raw.Inventory) {
		return time.Time{}, commander.CargoFile{}, false
	}
	items, ok := cargoItems(raw.Inventory.Value)
	if !ok {
		return time.Time{}, commander.CargoFile{}, false
	}
	return raw.stamp().At, commander.CargoFile{Vessel: raw.Vessel.opt(), Count: raw.Count.opt(), Inventory: items}, true
}
