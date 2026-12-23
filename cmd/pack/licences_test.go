package main

import (
	"bytes"
	"flag"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// update writes THIRD_PARTY_LICENSES.txt again from what is linked now:
//
//	go test ./cmd/pack -run '^TestThirdPartyLicenses$' -args -update
var update = flag.Bool("update", false, "rewrite THIRD_PARTY_LICENSES.txt")

// The shape of THIRD_PARTY_LICENSES.txt: an opening text, then a section for
// each licence, whose title stands between two rules.
const (
	licencesFile = repoRoot + "/THIRD_PARTY_LICENSES.txt"
	rule         = "================================================================================\n"
	opening      = "The elite-mcp program contains code of the projects below. Each section names a\n" +
		"project, with the version of a Go module, and gives its licence as the project\n" +
		"publishes it. elite-mcp's own licence is in LICENSE, and the data it copies is\n" +
		"credited in NOTICE.\n"
	// goTitle is the title of Go's own section. It names no version: the
	// program is built with the newest patch of Go, and the licence is the
	// same in each.
	goTitle = "Go: its standard library and runtime"
)

// TestThirdPartyLicenses holds THIRD_PARTY_LICENSES.txt to the program as it
// is released, for Windows on amd64: a section for each module linked into
// it, at its version, and one for Go, each with that project's own licence
// text, and no other section.
func TestThirdPartyLicenses(t *testing.T) {
	want := linkedLicences(t)
	if *update {
		var b strings.Builder
		b.WriteString(opening)
		for _, title := range slices.Sorted(maps.Keys(want)) {
			b.WriteString("\n" + rule + title + "\n" + rule + "\n" + want[title] + "\n")
		}
		if err := os.WriteFile(licencesFile, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got := map[string]string{}
	parts := strings.Split(licenceText(readFile(t, licencesFile))+"\n", rule)
	if len(parts)%2 == 0 {
		t.Fatal("the file has a title that does not stand between two rules")
	}
	// The opening, then a title and a text for each section.
	for i := 1; i+1 < len(parts); i += 2 {
		title := strings.TrimSpace(parts[i])
		if _, twice := got[title]; twice {
			t.Errorf("the file has two sections for %s", title)
		}
		got[title] = licenceText([]byte(parts[i+1]))
	}
	for title, text := range want {
		switch have, ok := got[title]; {
		case !ok:
			t.Errorf("no section for %s, which is linked into the program", title)
		case have != text:
			t.Errorf("the section for %s does not hold its licence as the project publishes it", title)
		}
	}
	for title := range got {
		if _, ok := want[title]; !ok {
			t.Errorf("a section for %s, which is not linked into the program", title)
		}
	}
	if t.Failed() {
		t.Log("write the file again with: go test ./cmd/pack -run '^TestThirdPartyLicenses$' -args -update")
	}
}

// linkedLicences returns the licence text of each module linked into the
// released program, by module and version, and that of Go. The go command
// says which modules those are, and where their files and Go's own are.
func linkedLicences(t *testing.T) map[string]string {
	t.Helper()
	licence := func(dir string) string {
		text := licenceText(readFile(t, filepath.Join(dir, "LICENSE")))
		if text == "" {
			t.Fatalf("the LICENSE in %s is empty", dir)
		}
		return text
	}
	out := map[string]string{goTitle: licence(strings.TrimSpace(goCommand(t, "env", "GOROOT")))}
	// The standard library has no module, and the project itself is the main
	// one: neither prints a line.
	const format = "{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}\t{{.Dir}}{{end}}{{end}}"
	for line := range strings.Lines(goCommand(t, "list", "-deps", "-f", format, "./cmd/elite-mcp")) {
		title, dir, ok := strings.Cut(strings.TrimSpace(line), "\t")
		if !ok {
			continue
		}
		if _, seen := out[title]; !seen {
			out[title] = licence(dir)
		}
	}
	if len(out) < 2 {
		t.Fatal("the go command names no module linked into the program, so this test compares nothing")
	}
	return out
}

// goCommand runs the go command at the root of the repository, for the
// system the release is built for, and returns what it prints.
func goCommand(t *testing.T, args ...string) string {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = repoRoot
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, &stderr)
	}
	return string(out)
}

// licenceText is a licence as it is compared: with LF line endings, and
// without the empty lines around it.
func licenceText(data []byte) string {
	return strings.Trim(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
}
