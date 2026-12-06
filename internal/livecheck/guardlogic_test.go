package livecheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The tests of the guard's own logic. They need no flag: they run the guard
// on made-up values in a temporary git repository. Every name in them is
// made up.

// testModule is the module path of a test repository. Its owner, the second
// part, is made up.
const testModule = "github.com/ana-example/made-up-repo"

// testRepo is a temporary git repository whose main branch stands in for
// origin/main.
type testRepo struct {
	t   *testing.T
	dir string
}

// newTestRepo makes a repository with a go.mod for module, commits it, and
// marks that commit as origin/main.
func newTestRepo(t *testing.T, module string) *testRepo {
	t.Helper()
	r := &testRepo{t: t, dir: t.TempDir()}
	r.git("init", "-q", "-b", "main")
	r.write("go.mod", "module "+module+"\n\ngo 1.27\n")
	r.commit("Start the module", "go.mod")
	r.git("update-ref", "refs/remotes/origin/main", "HEAD")
	return r
}

// git runs git in the repository with a made-up author, no signing and no
// hooks, and fails the test when git fails.
func (r *testRepo) git(args ...string) string {
	r.t.Helper()
	full := append([]string{
		"-c", "user.name=Test Author", "-c", "user.email=author@example.invalid",
		"-c", "commit.gpgsign=false", "-c", "core.autocrlf=false",
	}, args...)
	cmd := exec.Command("git", full...)
	cmd.Dir = r.dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// write writes a file of the repository, making its folders.
func (r *testRepo) write(rel, content string) {
	r.t.Helper()
	path := filepath.Join(r.dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

// commit stages the files named and commits them with msg, which may be
// empty of files.
func (r *testRepo) commit(msg string, files ...string) string {
	r.t.Helper()
	if len(files) > 0 {
		r.git(append([]string{"add", "--"}, files...)...)
	}
	r.git("commit", "-q", "--no-verify", "--allow-empty", "-m", msg)
	return r.git("rev-parse", "--short", "HEAD")
}

// guard runs the guard from the folder rel of the repository, against
// origin/main.
func (r *testRepo) guard(rel string, values ...string) guardResult {
	r.t.Helper()
	res, err := runGuard(r.t.Context(), filepath.Join(r.dir, filepath.FromSlash(rel)), "origin/main", values)
	if err != nil {
		r.t.Fatalf("runGuard: %v", err)
	}
	return res
}

// wantHits fails the test unless the guard found exactly the places want.
func wantHits(t *testing.T, res guardResult, want ...string) {
	t.Helper()
	if !slices.Equal(res.Hits, want) {
		t.Errorf("hits = %q, want %q", res.Hits, want)
	}
}

func TestGuardLogic(t *testing.T) {
	t.Run("finds_a_planted_value", func(t *testing.T) {
		r := newTestRepo(t, testModule)
		r.write("notes.txt", "first line\nsecond line\nthe pilot Zed Quill flew\n")
		r.commit("Add notes", "notes.txt")
		res := r.guard("", "Zed Quill")
		wantHits(t, res, "notes.txt:3")
		if res.Values != 1 || res.TooShort != 0 || res.Files != 2 || res.Commits != 1 {
			t.Errorf("counts = %s, want values=1 too_short=0 files=2 commits=1", res)
		}
	})

	t.Run("whole_value_only", func(t *testing.T) {
		r := newTestRepo(t, testModule)
		r.write("notes.txt", strings.Join([]string{
			"Zed Quills",     // a letter after
			"AZed Quill",     // a letter before
			"Zed Quill2",     // a digit after
			"Zed Quil",       // part of the value
			"[Zed Quill]",    // whole, between punctuation
			"Zed Quill",      // whole, the line alone
			"x Zed Quill, y", // whole, among words
		}, "\n"))
		res := r.guard("", "Zed Quill")
		wantHits(t, res, "notes.txt:5", "notes.txt:6", "notes.txt:7")
	})

	t.Run("any_case", func(t *testing.T) {
		r := newTestRepo(t, testModule)
		r.write("notes.txt", "ZED QUILL\nnothing\nzed quill\nzEd QuIlL\n")
		res := r.guard("", "Zed Quill")
		wantHits(t, res, "notes.txt:1", "notes.txt:3", "notes.txt:4")
	})

	t.Run("short_values_are_counted_not_searched", func(t *testing.T) {
		r := newTestRepo(t, testModule)
		r.write("notes.txt", "Zq\nQ\nZqx\n")
		res := r.guard("", "Zq", "Q", "Zqx")
		if res.Values != 3 || res.TooShort != 2 {
			t.Errorf("counts = %s, want values=3 too_short=2", res)
		}
		wantHits(t, res, "notes.txt:3")
	})

	t.Run("module_path_is_blanked", func(t *testing.T) {
		// Not on GitHub, so that only the module path's own rule blanks
		// its first part.
		r := newTestRepo(t, "gitlab.example/ana-example/made-up-repo")
		r.write("main.go", "package main\n\nimport _ \"gitlab.example/ana-example/made-up-repo/internal/x\"\n")
		r.write("notes.txt", "GITLAB.EXAMPLE/ANA-EXAMPLE/MADE-UP-REPO\ngitlab on its own\n")
		res := r.guard("", "gitlab")
		wantHits(t, res, "notes.txt:2")
	})

	t.Run("owner_addresses_are_blanked", func(t *testing.T) {
		r := newTestRepo(t, testModule)
		r.write("notes.txt", strings.Join([]string{
			"see https://github.com/ana-example/other-tool/issues/1",
			"clone ana-example/side-project first",
			"GitHub.com/Ana-Example/Other-Tool",
			"github.com/ana-example",
			"other-tool on its own",
			"side-project on its own",
			"not the same owner: bana-example/side-project",
		}, "\n"))
		res := r.guard("", "other-tool", "side-project", "github.com")
		wantHits(t, res, "notes.txt:5", "notes.txt:6", "notes.txt:7")
	})

	t.Run("owner_name_alone_is_blanked", func(t *testing.T) {
		r := newTestRepo(t, testModule)
		r.write("notes.txt", "Thanks to ANA-EXAMPLE.\n@ana-example wrote it\n(Ana-Example)\n")
		res := r.guard("", "Ana", "Example", "ana-example")
		wantHits(t, res)
	})

	t.Run("one_word_of_the_owner_name_is_still_found", func(t *testing.T) {
		r := newTestRepo(t, testModule)
		r.write("notes.txt", "ana-example\nAna flew to Sol\nan example: Example\nana-example-two\n")
		res := r.guard("", "Ana", "Example")
		// The fourth line names another account, of which the owner's
		// name is only a part, so nothing of it is blanked.
		wantHits(t, res, "notes.txt:2", "notes.txt:3", "notes.txt:4")
	})

	t.Run("author_trailers_are_blanked", func(t *testing.T) {
		r := newTestRepo(t, testModule)
		r.commit("Add nothing\n\nCo-authored-by: Zed Quill <zq@example.invalid>\nSigned-off-by: Zed Quill <zq@example.invalid>")
		r.commit("Add nothing again\n\nco-authored-by: Zed Quill <zq@example.invalid>")
		res := r.guard("", "Zed Quill", "zq@example.invalid")
		if res.Commits != 2 {
			t.Errorf("commits = %d, want 2", res.Commits)
		}
		wantHits(t, res)
		hash := r.commit("Zed Quill wrote this line\n\nCo-authored-by: Zed Quill <zq@example.invalid>")
		wantHits(t, r.guard("", "Zed Quill"), "commit "+hash)
	})

	t.Run("runs_from_a_subfolder", func(t *testing.T) {
		r := newTestRepo(t, testModule)
		r.write("notes.txt", "Zed Quill\n")
		r.write("sub/deeper/other.txt", "nothing\n")
		r.commit("Add files", "notes.txt", "sub/deeper/other.txt")
		res := r.guard("sub/deeper", "Zed Quill")
		wantHits(t, res, "notes.txt:1")
		if res.Files != 3 {
			t.Errorf("files = %d, want 3: the whole checkout, not the folder the guard started in", res.Files)
		}
	})

	t.Run("untracked_files_are_searched", func(t *testing.T) {
		r := newTestRepo(t, testModule)
		r.write("draft/new.txt", "one\nZed Quill\n")
		res := r.guard("", "Zed Quill")
		wantHits(t, res, "draft/new.txt:2")
	})

	t.Run("ignored_files_are_not", func(t *testing.T) {
		r := newTestRepo(t, testModule)
		r.write(".gitignore", "*.log\nscratch/\n")
		r.write("run.log", "Zed Quill\n")
		r.write("scratch/notes.txt", "Zed Quill\n")
		r.write("kept.txt", "Zed Quill\n")
		res := r.guard("", "Zed Quill")
		wantHits(t, res, "kept.txt:1")
		if res.Files != 3 {
			t.Errorf("files = %d, want 3: go.mod, .gitignore and kept.txt", res.Files)
		}
	})

	t.Run("commit_messages_are_searched", func(t *testing.T) {
		r := newTestRepo(t, testModule)
		// A commit already on origin/main is not the branch's: not searched.
		r.commit("Zed Quill on main")
		r.git("update-ref", "refs/remotes/origin/main", "HEAD")
		r.commit("Nothing here")
		hash := r.commit("Add the\n\nbody names zed quill.")
		res := r.guard("", "Zed Quill")
		wantHits(t, res, "commit "+hash)
		if res.Commits != 2 {
			t.Errorf("commits = %d, want 2", res.Commits)
		}
	})

	t.Run("reports_place_never_value", func(t *testing.T) {
		r := newTestRepo(t, testModule)
		values := []string{"Zed Quill", "F0000001", "TP-01"}
		r.write("notes.txt", "Zed Quill flew\nF0000001\nident TP-01\n")
		r.commit("Name Zed Quill, F0000001 and TP-01", "notes.txt")
		res := r.guard("", values...)
		if len(res.Hits) != 4 {
			t.Fatalf("hits = %q, want three lines and one commit", res.Hits)
		}
		printed := append([]string{res.String()}, res.Hits...)
		for _, p := range printed {
			for _, v := range values {
				if strings.Contains(strings.ToLower(p), strings.ToLower(v)) {
					t.Errorf("%q holds a value", p)
				}
			}
			if !strings.HasPrefix(p, "guard: ") && !strings.HasPrefix(p, "notes.txt:") && !strings.HasPrefix(p, "commit ") {
				t.Errorf("%q is not a place", p)
			}
		}
	})
}

// TestValuesAreReadByKey checks that the guard reads each personal value by
// its key from raw lines, and nothing else of them.
func TestValuesAreReadByKey(t *testing.T) {
	lines := strings.Join([]string{
		string(byteOrderMark) + `{ "timestamp":"2026-12-01T12:00:00Z", "event":"Fileheader", "part":1, "gameversion":"4.0" }`,
		`{ "timestamp":"2026-12-01T12:00:01Z", "event":"Commander", "FID":"F0000001", "Name":"Test Pilot" }`,
		`{ "timestamp":"2026-12-01T12:00:02Z", "event":"NewCommander", "FID":"F0000002", "Name":"New Pilot", "Package":"Default" }`,
		`{ "timestamp":"2026-12-01T12:00:03Z", "event":"LoadGame", "FID":"F0000001", "Commander":"Load Pilot", "Ship":"sidewinder", "ShipName":"Made Up", "ShipIdent":"TP-01", "Credits":1000 }`,
		`{ "timestamp":"2026-12-01T12:00:04Z", "event":"Loadout", "Ship":"cobramkiii", "ShipName":"Loadout Name", "ShipIdent":"LD-02", "Modules":[] }`,
		`{ "timestamp":"2026-12-01T12:00:05Z", "event":"SetUserShipName", "Ship":"cobramkiii", "UserShipName":"Renamed", "UserShipId":"RN-03" }`,
		`{ "timestamp":"2026-12-01T12:00:06Z", "event":"StoredShips", "StarSystem":"Sol", "ShipsHere":[ { "ShipType":"adder", "Name":"Here Ship" }, { "ShipType":"eagle" } ], "ShipsRemote":[ { "ShipType":"hauler", "Name":"Far Ship", "StarSystem":"Lave" } ] }`,
		`{ "timestamp":"2026-12-01T12:00:07Z", "event":"Location", "StarSystem":"Sol", "StationName":"Abraham Lincoln", "Name":"Not Read" }`,
		`{ "timestamp":"2026-12-01T12:00:08Z", "event":"Loadout", "ShipName":42, "ShipIdent":"  " }`,
		`not json at all, Name Not Read`,
		`{ "timestamp":"2026-12-01T12:00:09Z", "event":"Commander", "FID":"f0000001", "Name":"TEST PILOT" }`,
		``,
	}, "\r\n")
	s := valueSet{}
	addValues(s, []byte(lines))
	got := s.list()
	want := []string{
		"F0000001", "F0000002", "Far Ship", "Here Ship", "LD-02", "Load Pilot", "Loadout Name",
		"Made Up", "New Pilot", "RN-03", "Renamed", "TP-01", "Test Pilot",
	}
	slices.Sort(want)
	// The last Commander line differs from the first in case only, so it is
	// the same value; which spelling is kept does not matter.
	lower := func(xs []string) []string {
		out := make([]string, len(xs))
		for i, x := range xs {
			out[i] = strings.ToLower(x)
		}
		slices.Sort(out)
		return out
	}
	if !slices.Equal(lower(got), lower(want)) {
		t.Errorf("values = %q, want %q", got, want)
	}
}
