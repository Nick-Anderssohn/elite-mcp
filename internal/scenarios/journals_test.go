package scenarios

import (
	"flag"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// update rewrites the stored journal folders from their builders:
//
//	go test ./internal/scenarios -run '^TestStoredJournalsMatchTheirBuilders$' -args -update
//
// Nobody edits a stored folder by hand. Read the diff before committing it.
var update = flag.Bool("update", false, "rewrite the stored journal folders in testdata/journals from their builders")

// storedFolder is what a builder writes: the content of each file of a
// stored journal folder by name, each line ending in LF as the repository
// stores it, and the time its questions are asked at.
type storedFolder struct {
	files   map[string]string
	askedAt time.Time
}

// journalBuilders holds the builder of each stored journal folder, by the
// folder's name. A new folder gets a builder here, and its own files: no
// file is shared between two folders.
var journalBuilders = map[string]func() storedFolder{
	commanderFolder: buildCommanderFolder,
}

// buildCommanderFolder writes the folder of CS1 to CS3. In the older file
// the commander logs in aboard a ship of a made-up name and ident, jumps to
// Sol, docks at Abraham Lincoln and closes the game; Status.json is the one
// the game writes when it closes. In the newest file the same commander
// logs in on foot in that station, with commanderCredits, and the login has
// finished: its lists have arrived. An on-foot login names no ship, so the
// ship is found only by the walk back into the older file.
func buildCommanderFolder() storedFolder {
	older := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	closed := older.Add(30 * time.Minute)
	newest := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	const shipID = 7

	olderFile := lines(
		journaltest.Fileheader{At: older}.Line(),
		journaltest.Commander{At: older.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{
			At:            older.Add(5 * time.Second),
			Ship:          commanderShipCode,
			ShipLocalised: commanderShipType,
			ShipID:        shipID,
			ShipName:      commanderShipName,
			ShipIdent:     commanderShipIdent,
		}.Line(),
		journaltest.Location{
			At:            older.Add(10 * time.Second),
			StarSystem:    "Alpha Centauri",
			SystemAddress: journaltest.DefaultSystemAddress + 1, // another system than Sol's default
			Body:          "Alpha Centauri",
			BodyType:      "Star",
		}.Line(),
		journaltest.Missions{At: older.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{
			At:        older.Add(16 * time.Second),
			Ship:      strings.ToLower(commanderShipCode),
			ShipID:    shipID,
			ShipName:  commanderShipName,
			ShipIdent: commanderShipIdent,
		}.Line(),
		journaltest.FSDJump{At: older.Add(10 * time.Minute), StarSystem: commanderSystem}.Line(),
		journaltest.Docked{At: older.Add(20 * time.Minute), StationName: commanderStation, StarSystem: commanderSystem}.Line(),
		journaltest.Shutdown{At: closed}.Line(),
	)

	// On foot, the login's vessel is the suit, which has no name or ident.
	newestFile := lines(
		journaltest.Fileheader{At: newest}.Line(),
		journaltest.Commander{At: newest.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{
			At:            newest.Add(5 * time.Second),
			Ship:          "FlightSuit",
			ShipLocalised: "Flight Suit",
			ShipID:        4293000001,
			Credits:       commanderCredits,
			Omit:          []string{"ShipName", "ShipIdent"},
		}.Line(),
		journaltest.Location{
			At:         newest.Add(10 * time.Second),
			StarSystem: commanderSystem,
			Body:       commanderStation,
			BodyType:   "Station",
			OnFoot:     true,
		}.Line(),
		journaltest.Missions{At: newest.Add(15 * time.Second)}.Line(),
	)

	return storedFolder{
		files: map[string]string{
			journaltest.Name(older, 1):  olderFile,
			journaltest.Name(newest, 1): newestFile,
			journaltest.StatusFile:      lines(journaltest.StatusClosed(closed)),
		},
		askedAt: newest.Add(time.Minute),
	}
}

// lines joins lines as the repository stores a file: each ends in LF.
func lines(ls ...string) string {
	return strings.Join(ls, "\n") + "\n"
}

// storedPath is the folder on disk of the stored journal folder name,
// relative to this package.
func storedPath(name string) string {
	return filepath.Join(filepath.FromSlash(journalsDir), name)
}

// TestStoredJournalsMatchTheirBuilders checks that each stored journal
// folder holds exactly what its builder writes, the asked-at time included,
// and that every stored folder has a builder. With -update it rewrites each
// folder from its builder instead.
func TestStoredJournalsMatchTheirBuilders(t *testing.T) {
	for _, name := range slices.Sorted(maps.Keys(journalBuilders)) {
		t.Run(name, func(t *testing.T) {
			want := journalBuilders[name]()
			files := maps.Clone(want.files)
			files[askedAtFile] = want.askedAt.UTC().Format(time.RFC3339) + "\n"

			dir := storedPath(name)
			if *update {
				if err := os.RemoveAll(dir); err != nil {
					t.Fatal(err)
				}
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				for file, content := range files {
					if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				return
			}

			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatalf("reading the stored folder (rewrite it with -args -update): %v", err)
			}
			var got []string
			for _, e := range entries {
				got = append(got, e.Name())
			}
			if wantNames := slices.Sorted(maps.Keys(files)); !slices.Equal(got, wantNames) {
				t.Fatalf("the stored folder holds %v, its builder writes %v", got, wantNames)
			}
			for file, content := range files {
				data, err := os.ReadFile(filepath.Join(dir, file))
				if err != nil {
					t.Fatal(err)
				}
				// git may check a file out with CR LF on another set-up; the
				// stored form is LF.
				if stored := strings.ReplaceAll(string(data), "\r\n", "\n"); stored != content {
					t.Errorf("%s differs from what its builder writes (rewrite it with -args -update).\n got:\n%s\nwant:\n%s", file, stored, content)
				}
			}

			// Journals hands a test the same folder, without the asked-at file.
			jf, err := Journals(name)
			if err != nil {
				t.Fatalf("Journals: %v", err)
			}
			if !jf.AskedAt.Equal(want.askedAt) {
				t.Errorf("Journals gives the asked-at time %v, want %v", jf.AskedAt, want.askedAt)
			}
			handed, err := fs.ReadDir(jf.Files, ".")
			if err != nil {
				t.Fatal(err)
			}
			var handedNames []string
			for _, e := range handed {
				handedNames = append(handedNames, e.Name())
			}
			if wantNames := slices.Sorted(maps.Keys(want.files)); !slices.Equal(handedNames, wantNames) {
				t.Errorf("Journals hands over %v, want the game's files %v", handedNames, wantNames)
			}
			if _, err := fs.ReadFile(jf.Files, askedAtFile); err == nil {
				t.Errorf("Journals hands over %s, which is not a game file", askedAtFile)
			}
		})
	}

	// Every stored folder has a builder.
	entries, err := os.ReadDir(filepath.FromSlash(journalsDir))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if _, ok := journalBuilders[e.Name()]; !ok {
			t.Errorf("the stored folder %s has no builder", e.Name())
		}
	}
}

// TestJournalsOfAnUnknownName checks that Journals refuses a name that is
// not a stored folder, and any name that could reach outside the folders.
func TestJournalsOfAnUnknownName(t *testing.T) {
	for _, name := range []string{"", "no_such_folder", "../S1", "commander/..", ".", "a\\b"} {
		if _, err := Journals(name); err == nil {
			t.Errorf("Journals(%q) gave no error", name)
		}
	}
}
