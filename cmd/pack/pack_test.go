package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/buildinfo"
	"github.com/Nick-Anderssohn/elite-mcp/internal/config"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// repoRoot is the root of the repository, relative to this package.
const repoRoot = "../.."

// testVersion is the version the tests' program is built with.
const testVersion = "0.1.0-rc.0"

// buildDir holds the program the tests share. TestMain makes and removes it.
var buildDir string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "elite-mcp-pack-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	buildDir = dir
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// buildProgram builds the server with testVersion, once for all tests. It is
// built for the system the tests run on, so that they can start it.
var buildProgram = sync.OnceValues(func() (string, error) {
	path := filepath.Join(buildDir, programFile)
	versionVar := strings.TrimPrefix(buildinfo.Repository, "https://") + "/internal/buildinfo.Version"
	cmd := exec.Command("go", "build", "-ldflags", "-X "+versionVar+"="+testVersion, "-o", path, "./cmd/elite-mcp")
	cmd.Dir = repoRoot
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("building the server: %w\n%s", err, out)
	}
	return path, nil
})

func program(t *testing.T) string {
	t.Helper()
	path, err := buildProgram()
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// packed packs the tests' program and returns the folder of release files.
func packed(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "out")
	if _, err := pack(request{Program: program(t), Version: testVersion, Out: out, Root: repoRoot}); err != nil {
		t.Fatalf("pack: %v", err)
	}
	return out
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// unzip returns the files of the zip at path by name, and the names in the
// order the zip holds them.
func unzip(t *testing.T, path string) (map[string][]byte, []string) {
	t.Helper()
	r, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	files := map[string][]byte{}
	var names []string
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatalf("%s in %s: %v", f.Name, filepath.Base(path), err)
		}
		files[f.Name] = data
		names = append(names, f.Name)
	}
	return files, names
}

// TestManifest pins what the Claude desktop app reads of the manifest. The
// author is compared with the account in the repository's address, taken
// from it here as well, so that no file writes it out as a name.
func TestManifest(t *testing.T) {
	m, err := newManifest("1.2.3-rc.4")
	if err != nil {
		t.Fatal(err)
	}
	data, err := m.encode()
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("the manifest is not JSON: %v\n%s", err, data)
	}

	owner := strings.Split(buildinfo.Repository, "/")[3]
	for key, want := range map[string]any{
		"manifest_version": "0.3",
		"name":             "elite-mcp",
		"version":          "1.2.3-rc.4",
		"author":           map[string]any{"name": owner},
		"license":          "Apache-2.0",
		"compatibility":    map[string]any{"platforms": []any{"win32"}},
		"server": map[string]any{
			"type":        "binary",
			"entry_point": "server/elite-mcp.exe",
			"mcp_config": map[string]any{
				"command": "${__dirname}/server/elite-mcp.exe",
				"args":    []any{"--" + config.JournalDirFlag + "=${user_config.journal_dir}"},
				"env":     map[string]any{},
			},
		},
	} {
		if !reflect.DeepEqual(got[key], want) {
			t.Errorf("%s = %v, want %v", key, got[key], want)
		}
	}
	if d, _ := got["description"].(string); d == "" {
		t.Error("the manifest has no description, which the format requires")
	}

	settings, _ := got["user_config"].(map[string]any)
	dir, _ := settings["journal_dir"].(map[string]any)
	if len(settings) != 1 || dir["type"] != "directory" || dir["required"] != false || dir["default"] != "" {
		t.Errorf("user_config = %v, want journal_dir alone, an optional directory with an empty default", settings)
	}
	for _, key := range []string{"title", "description"} {
		if s, _ := dir[key].(string); s == "" {
			t.Errorf("the setting journal_dir has no %s", key)
		}
	}
}

// TestPackRefuses checks what pack will not make a release of, and that it
// then writes nothing.
func TestPackRefuses(t *testing.T) {
	refused := func(t *testing.T, req request) string {
		t.Helper()
		req.Out = filepath.Join(t.TempDir(), "out")
		req.Root = repoRoot
		_, err := pack(req)
		if err == nil {
			t.Fatalf("pack(%+v) made a release, want an error", req)
		}
		if _, statErr := os.Stat(req.Out); !os.IsNotExist(statErr) {
			t.Errorf("a refused pack left its output folder behind (%v)", statErr)
		}
		return err.Error()
	}

	t.Run("other_version", func(t *testing.T) {
		msg := refused(t, request{Program: program(t), Version: "0.1.0"})
		for _, version := range []string{testVersion, "is 0.1.0"} {
			if !strings.Contains(msg, version) {
				t.Errorf("the error does not name both versions: %s", msg)
			}
		}
	})
	t.Run("not_semver", func(t *testing.T) {
		for _, version := range []string{"", "dev", "v0.1.0", "0.1", "01.0.0", "0.1.0-", "0.1.0-rc.01", " 0.1.0", "0.1.0\n"} {
			if msg := refused(t, request{Program: program(t), Version: version}); !strings.Contains(msg, "semver") {
				t.Errorf("version %q: the error does not say it is not semver: %s", version, msg)
			}
		}
	})
	t.Run("no_program", func(t *testing.T) {
		refused(t, request{Program: filepath.Join(t.TempDir(), programFile), Version: testVersion})
	})
}

// TestArchives checks that each archive holds exactly the files it must, each
// the same as its source, and that the checksums are those of the archives.
func TestArchives(t *testing.T) {
	out := packed(t)
	built := readFile(t, program(t))
	licences := map[string][]byte{}
	for _, name := range []string{"LICENSE", "NOTICE", "THIRD_PARTY_LICENSES.txt"} {
		licences[name] = readFile(t, filepath.Join(repoRoot, name))
	}

	// check compares the archive's files with the licences and the program
	// at programPath. The archive may hold the paths in others besides.
	check := func(t *testing.T, archive, programPath string, others ...string) {
		t.Helper()
		files, names := unzip(t, filepath.Join(out, archive))
		want := append([]string{programPath, "LICENSE", "NOTICE", "THIRD_PARTY_LICENSES.txt"}, others...)
		slices.Sort(want)
		slices.Sort(names)
		if !slices.Equal(names, want) {
			t.Errorf("%s holds %v, want %v", archive, names, want)
		}
		if !bytes.Equal(files[programPath], built) {
			t.Errorf("%s in %s is not the program given", programPath, archive)
		}
		for name, data := range licences {
			if len(data) == 0 || !bytes.Equal(files[name], data) {
				t.Errorf("%s in %s is not the repository's, or is empty", name, archive)
			}
		}
	}

	t.Run("bundle", func(t *testing.T) {
		check(t, "elite-mcp.mcpb", "server/elite-mcp.exe", "manifest.json")
	})
	t.Run("zip", func(t *testing.T) {
		check(t, "elite-mcp-windows-amd64.zip", "elite-mcp.exe")
	})
	t.Run("checksums", func(t *testing.T) {
		var want string
		for _, name := range []string{"elite-mcp.mcpb", "elite-mcp-windows-amd64.zip"} {
			sum := sha256.Sum256(readFile(t, filepath.Join(out, name)))
			want += hex.EncodeToString(sum[:]) + "  " + name + "\n"
		}
		if got := string(readFile(t, filepath.Join(out, "SHA256SUMS.txt"))); got != want {
			t.Errorf("SHA256SUMS.txt is\n%s\nwant\n%s", got, want)
		}
		entries, err := os.ReadDir(out)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 3 {
			t.Errorf("the output folder holds %d files, want the two archives and their checksums", len(entries))
		}
	})
}

// TestPackedServerServes does what the Claude desktop app does with a bundle:
// it unpacks it, fills in the manifest's command line and starts it. The
// journal folder is the test's own and does not exist, so the player's is
// never read.
func TestPackedServerServes(t *testing.T) {
	files, _ := unzip(t, filepath.Join(packed(t), "elite-mcp.mcpb"))
	dir := t.TempDir()
	for name, data := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	var m struct {
		Server struct {
			MCPConfig struct {
				Command string   `json:"command"`
				Args    []string `json:"args"`
			} `json:"mcp_config"`
		} `json:"server"`
	}
	if err := json.Unmarshal(files["manifest.json"], &m); err != nil {
		t.Fatal(err)
	}
	journals := filepath.Join(t.TempDir(), "no-journal-folder")
	fill := strings.NewReplacer("${__dirname}", dir, "${user_config.journal_dir}", journals).Replace
	command := filepath.FromSlash(fill(m.Server.MCPConfig.Command))
	var args []string
	for _, arg := range m.Server.MCPConfig.Args {
		args = append(args, fill(arg))
	}
	if !slices.Contains(args, "--"+config.JournalDirFlag+"="+journals) {
		t.Fatalf("the manifest's arguments, filled in, are %q: they do not give the test's journal folder", args)
	}

	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		proc := mcptest.Start(t, mcptest.Program{Path: command, Args: args})
		cs := proc.Connect(p)
		if info := cs.InitializeResult().ServerInfo; info.Name != "elite-mcp" || info.Version != testVersion {
			t.Errorf("the server says it is %s %s, want elite-mcp %s", info.Name, info.Version, testVersion)
		}
		ctx, cancel := context.WithTimeout(context.Background(), mcptest.HangTimeout)
		defer cancel()
		res, err := cs.ListTools(ctx, nil)
		if err != nil {
			t.Fatalf("tools/list: %v\nstderr:\n%s", err, proc.Stderr())
		}
		// The exact list is internal/app's to hold.
		if !slices.ContainsFunc(res.Tools, func(tool *mcp.Tool) bool { return tool.Name == "find_stations" }) {
			t.Errorf("tools/list returned %d tools, none of them find_stations", len(res.Tools))
		}
		if err := proc.Stop(); err != nil {
			t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
		}
	})
}

// TestRun checks the command line: a wrong one is refused before anything is
// packed, and a right one is packed from the licence files of the working
// folder.
func TestRun(t *testing.T) {
	built := program(t)
	t.Chdir(repoRoot)
	out := filepath.Join(t.TempDir(), "out")
	all := []string{"--program=" + built, "--version=" + testVersion, "--out=" + out}
	for name, args := range map[string][]string{
		"nothing":    nil,
		"no_program": all[1:],
		"no_out":     all[:2],
		"extra":      append(slices.Clone(all), "extra"),
		"unknown":    append(slices.Clone(all), "--force"),
	} {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(args, &stdout, &stderr); code != exitBadUsage || stdout.Len() != 0 || stderr.Len() == 0 {
				t.Errorf("run = %d, stdout %q, stderr %q; want %d and a message on stderr alone", code, &stdout, &stderr, exitBadUsage)
			}
		})
	}
	t.Run("packs", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		if code := run(all, &stdout, &stderr); code != exitOK {
			t.Fatalf("run = %d, stderr %q", code, &stderr)
		}
		for path := range strings.Lines(stdout.String()) {
			if _, err := os.Stat(strings.TrimSpace(path)); err != nil {
				t.Errorf("run names a file it did not write: %v", err)
			}
		}
	})
}
