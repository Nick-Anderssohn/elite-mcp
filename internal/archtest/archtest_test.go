package archtest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// loadRepo parses the module this test belongs to.
func loadRepo(t *testing.T) module {
	t.Helper()
	root, err := findModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	m, err := loadModule(root)
	if err != nil {
		t.Fatalf("parse the module at %s: %v", root, err)
	}
	if len(m.Packages) == 0 {
		t.Fatalf("found no Go packages under %s", root)
	}
	return m
}

func reportAll(t *testing.T, vs []violation) {
	t.Helper()
	for _, v := range vs {
		t.Error(v)
	}
}

func TestImports(t *testing.T) {
	m := loadRepo(t)
	reportAll(t, checkImports(m, projectRules))
}

func TestEveryPackageIsListed(t *testing.T) {
	m := loadRepo(t)
	reportAll(t, checkListed(m, projectRules))
}

func TestNoGoStatements(t *testing.T) {
	m := loadRepo(t)
	reportAll(t, checkGoStatements(m))
}

// TestCheckerCatchesViolations runs the checks on a fixture module whose
// violations are known, and requires exactly those: each kind is caught, and
// nothing allowed is reported.
func TestCheckerCatchesViolations(t *testing.T) {
	m, err := loadModule("testdata/fixture")
	if err != nil {
		t.Fatal(err)
	}
	if m.Path != "example.com/fixture" {
		t.Fatalf("module path = %q, want example.com/fixture", m.Path)
	}

	r := rules{
		Packages: map[string]allowance{
			"base":         {},
			"clean":        {Project: []string{"base"}, ThirdParty: []string{"example.org/sdk"}},
			"forbidden":    {Project: []string{"base"}, ThirdParty: []string{"example.org/sdk"}},
			"goroutine":    {},
			"nethttp":      {NetHTTP: true},
			"tagged":       {},
			"testonly":     {},
			"usestestonly": {},
			"gone":         {Project: []string{"nowhere"}},
		},
		TestOnly:  []string{"testonly"},
		TestExtra: allowance{Project: []string{"testonly"}},
	}

	got := slices.Concat(checkImports(m, r), checkListed(m, r), checkGoStatements(m))

	want := []violation{
		// A forbidden standard-library, project and third-party import. The
		// last one shares a prefix with an allowed module.
		{Kind: kindImport, Pkg: "forbidden", File: "forbidden/forbidden.go", Import: "net/http"},
		{Kind: kindImport, Pkg: "forbidden", File: "forbidden/forbidden.go", Import: "example.com/fixture/clean"},
		{Kind: kindImport, Pkg: "forbidden", File: "forbidden/forbidden.go", Import: "example.org/sdkextra"},
		// A test file gets no net/http either.
		{Kind: kindImport, Pkg: "forbidden", File: "forbidden/forbidden_test.go", Import: "net/http/httptest"},
		// An import and a go statement behind a build tag.
		{Kind: kindImport, Pkg: "tagged", File: "tagged/tagged.go", Import: "net/http"},
		{Kind: kindGoStmt, Pkg: "tagged", File: "tagged/tagged.go"},
		// A test-only package imported from non-test code. Its test file may.
		{Kind: kindTestOnly, Pkg: "usestestonly", File: "usestestonly/uses.go", Import: "example.com/fixture/testonly"},
		// A go statement outside a test file. The one in its test file is fine.
		{Kind: kindGoStmt, Pkg: "goroutine", File: "goroutine/goroutine.go"},
		// A package with no row, a row with no package, and a row that
		// allows a package the table does not know.
		{Kind: kindUnlisted, Pkg: "unlisted"},
		{Kind: kindStale, Pkg: "gone"},
		{Kind: kindBadRow, Pkg: "gone", Import: "nowhere"},
	}

	// Lines are checked for presence, not value, so editing a fixture's
	// comments does not break the test.
	key := func(v violation) string {
		return fmt.Sprintf("%s|%s|%s|%s", v.Kind, v.Pkg, v.File, v.Import)
	}
	gotKeys := map[string]int{}
	for _, v := range got {
		if v.File != "" && v.Line <= 0 {
			t.Errorf("%v: no line number", v)
		}
		gotKeys[key(v)]++
	}
	for _, v := range want {
		k := key(v)
		if gotKeys[k] == 0 {
			t.Errorf("missed: %s", strings.ReplaceAll(k, "|", " "))
			continue
		}
		gotKeys[k]--
	}
	for _, v := range got {
		if k := key(v); gotKeys[k] > 0 {
			t.Errorf("reported but not expected: %v", v)
			gotKeys[k]--
		}
	}
}

func TestReadModulePath(t *testing.T) {
	cases := []struct {
		name  string
		gomod string // "" means no go.mod at all
		want  string // "" means an error is wanted
	}{
		{"no go.mod", "", ""},
		{"no module line", "go 1.27\n", ""},
		{"modules is not module", "modules example.com/x\n", ""},
		{"plain", "// a comment\nmodule example.com/x\n\ngo 1.27\n", "example.com/x"},
		{"quoted", "module \"example.com/x\"\n", "example.com/x"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if c.gomod != "" {
				if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(c.gomod), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			got, err := readModulePath(dir)
			switch {
			case c.want == "" && err == nil:
				t.Errorf("got %q, want an error", got)
			case c.want != "" && err != nil:
				t.Errorf("got error %v, want %q", err, c.want)
			case got != c.want:
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestJudge(t *testing.T) {
	r := rules{TestOnly: []string{"internal/helper"}}
	a := allowance{Project: []string{"internal/x"}, ThirdParty: []string{"example.org/mod"}}
	cases := []struct {
		path string
		test bool
		want string
	}{
		{"fmt", false, ""},
		{"net/http", false, kindImport},
		{"net/http/httptest", true, kindImport},
		{"net/url", false, ""},
		{"example.com/me/internal/x", false, ""},
		{"example.com/me/internal/y", false, kindImport},
		{"example.com/me", false, kindImport},
		{"example.com/me/internal/helper", false, kindTestOnly},
		{"example.com/me/internal/helper", true, kindImport},
		{"example.org/mod", false, ""},
		{"example.org/mod/sub", false, ""},
		{"example.org/modx", false, kindImport},
		{"example.org/other", false, kindImport},
	}
	for _, c := range cases {
		if got := judge("example.com/me", r, a, c.test, c.path); got != c.want {
			t.Errorf("judge(%q, test=%v) = %q, want %q", c.path, c.test, got, c.want)
		}
	}
}
