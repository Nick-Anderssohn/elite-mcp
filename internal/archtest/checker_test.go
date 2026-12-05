package archtest

import (
	"bufio"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// allowance is what the files of one package may import.
type allowance struct {
	Project    []string // project packages, as directories relative to the module root
	ThirdParty []string // module paths; a module allows every package inside it
	NetHTTP    bool     // net/http and the packages under it
}

// rules is a whole import policy: one row per package, plus the allowances
// that apply to test files only.
type rules struct {
	Packages  map[string]allowance
	TestOnly  []string  // project packages that only test files may import
	TestExtra allowance // what any test file may import on top of its row and its own package
}

// module is a parsed module tree.
type module struct {
	Root     string // the directory that holds go.mod
	Path     string // the module path from go.mod
	Packages []pkg  // sorted by Dir
}

// pkg is one directory of Go files. External test files share it.
type pkg struct {
	Dir   string // relative to the module root, slash-separated; "." for the root
	Files []file
}

type file struct {
	Path    string // relative to the module root, slash-separated
	Test    bool   // the name ends in _test.go
	Imports []imp
	GoStmts []int // the line of each go statement
}

type imp struct {
	Path string
	Line int
}

// The kinds of violation the checker reports.
const (
	kindImport   = "forbidden import"       // an import the package's row does not allow
	kindTestOnly = "test-only import"       // non-test code imports a test-only package
	kindGoStmt   = "go statement"           // a go statement in a non-test file
	kindUnlisted = "unlisted package"       // a package with no row
	kindStale    = "stale row"              // a row for a package that does not exist
	kindBadRow   = "unknown package in row" // a row allows a project package that has no row
)

type violation struct {
	Kind   string
	Pkg    string // the package directory, or the row's key
	File   string // empty for a package-level or table-level violation
	Line   int
	Import string // the import path, or for kindBadRow the unknown package
}

func (v violation) String() string {
	where := v.Pkg
	if v.File != "" {
		where = fmt.Sprintf("%s:%d", v.File, v.Line)
	}
	if v.Import != "" {
		return fmt.Sprintf("%s: %s %q", where, v.Kind, v.Import)
	}
	return fmt.Sprintf("%s: %s", where, v.Kind)
}

// findModuleRoot walks up from dir to the first directory that holds go.mod.
func findModuleRoot(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no go.mod found above the test's directory")
		}
		dir = parent
	}
}

// readModulePath returns the module path declared in root/go.mod.
func readModulePath(root string) (string, error) {
	f, err := os.Open(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		rest, ok := strings.CutPrefix(strings.TrimSpace(sc.Text()), "module")
		if !ok || rest == "" || (rest[0] != ' ' && rest[0] != '\t') {
			continue
		}
		path := strings.TrimSpace(rest)
		if unq, err := strconv.Unquote(path); err == nil {
			path = unq
		}
		if path != "" {
			return path, nil
		}
	}
	if err := sc.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("%s has no module line", filepath.Join(root, "go.mod"))
}

// loadModule parses every .go file of the module rooted at root. It does not
// use go/build, which silently drops files excluded by a build tag. Like the
// go command, it skips testdata and vendor folders, folders whose name starts
// with "." or "_", and nested modules.
func loadModule(root string) (module, error) {
	path, err := readModulePath(root)
	if err != nil {
		return module{}, err
	}
	m := module{Root: root, Path: path}
	byDir := map[string]*pkg{}
	fset := token.NewFileSet()
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p == root {
				return nil
			}
			name := d.Name()
			if name == "testdata" || name == "vendor" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") {
			return nil
		}
		f, err := parseFile(fset, root, p)
		if err != nil {
			return err
		}
		dir := pathDir(f.Path)
		if byDir[dir] == nil {
			byDir[dir] = &pkg{Dir: dir}
		}
		byDir[dir].Files = append(byDir[dir].Files, f)
		return nil
	})
	if err != nil {
		return module{}, err
	}
	for _, p := range byDir {
		m.Packages = append(m.Packages, *p)
	}
	slices.SortFunc(m.Packages, func(a, b pkg) int { return strings.Compare(a.Dir, b.Dir) })
	return m, nil
}

// pathDir is the directory of a slash-separated relative file path.
func pathDir(rel string) string {
	i := strings.LastIndex(rel, "/")
	if i < 0 {
		return "."
	}
	return rel[:i]
}

func parseFile(fset *token.FileSet, root, p string) (file, error) {
	rel, err := filepath.Rel(root, p)
	if err != nil {
		return file{}, err
	}
	af, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
	if err != nil {
		return file{}, err
	}
	f := file{Path: filepath.ToSlash(rel), Test: strings.HasSuffix(p, "_test.go")}
	for _, spec := range af.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return file{}, fmt.Errorf("%s: bad import %s: %w", f.Path, spec.Path.Value, err)
		}
		f.Imports = append(f.Imports, imp{Path: path, Line: fset.Position(spec.Pos()).Line})
	}
	ast.Inspect(af, func(n ast.Node) bool {
		if g, ok := n.(*ast.GoStmt); ok {
			f.GoStmts = append(f.GoStmts, fset.Position(g.Pos()).Line)
		}
		return true
	})
	return f, nil
}

// checkImports reports every import a listed package's files may not make.
// Unlisted packages are left to checkListed.
func checkImports(m module, r rules) []violation {
	var out []violation
	for _, p := range m.Packages {
		row, ok := r.Packages[p.Dir]
		if !ok {
			continue
		}
		testRow := allowance{
			Project:    slices.Concat(row.Project, r.TestExtra.Project, []string{p.Dir}),
			ThirdParty: slices.Concat(row.ThirdParty, r.TestExtra.ThirdParty),
			NetHTTP:    row.NetHTTP || r.TestExtra.NetHTTP,
		}
		for _, f := range p.Files {
			a := row
			if f.Test {
				a = testRow
			}
			for _, i := range f.Imports {
				if kind := judge(m.Path, r, a, f.Test, i.Path); kind != "" {
					out = append(out, violation{Kind: kind, Pkg: p.Dir, File: f.Path, Line: i.Line, Import: i.Path})
				}
			}
		}
	}
	return out
}

// judge returns the kind of violation an import is, or "" when a allows it.
func judge(modPath string, r rules, a allowance, test bool, path string) string {
	if rel, ok := projectRel(modPath, path); ok {
		if !test && slices.Contains(r.TestOnly, rel) {
			return kindTestOnly
		}
		if slices.Contains(a.Project, rel) {
			return ""
		}
		return kindImport
	}
	if isStd(path) {
		if (path == "net/http" || strings.HasPrefix(path, "net/http/")) && !a.NetHTTP {
			return kindImport
		}
		return ""
	}
	for _, mod := range a.ThirdParty {
		if path == mod || strings.HasPrefix(path, mod+"/") {
			return ""
		}
	}
	return kindImport
}

// projectRel returns an import path's directory relative to the module root,
// and whether the path is inside the module at all.
func projectRel(modPath, path string) (string, bool) {
	if path == modPath {
		return ".", true
	}
	rel, ok := strings.CutPrefix(path, modPath+"/")
	return rel, ok
}

// isStd reports whether an import path belongs to the standard library: its
// first element has no dot, as the go command decides it.
func isStd(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	return !strings.Contains(first, ".")
}

// checkListed reports packages with no row, rows with no package, and rows
// that allow a project package the table does not know.
func checkListed(m module, r rules) []violation {
	var out []violation
	exists := map[string]bool{}
	for _, p := range m.Packages {
		exists[p.Dir] = true
		if _, ok := r.Packages[p.Dir]; !ok {
			out = append(out, violation{Kind: kindUnlisted, Pkg: p.Dir})
		}
	}
	for _, key := range slices.Sorted(maps.Keys(r.Packages)) {
		if !exists[key] {
			out = append(out, violation{Kind: kindStale, Pkg: key})
		}
		for _, dep := range r.Packages[key].Project {
			if _, ok := r.Packages[dep]; !ok {
				out = append(out, violation{Kind: kindBadRow, Pkg: key, Import: dep})
			}
		}
	}
	return out
}

// checkGoStatements reports every go statement in a non-test file.
func checkGoStatements(m module) []violation {
	var out []violation
	for _, p := range m.Packages {
		for _, f := range p.Files {
			if f.Test {
				continue
			}
			for _, line := range f.GoStmts {
				out = append(out, violation{Kind: kindGoStmt, Pkg: p.Dir, File: f.Path, Line: line})
			}
		}
	}
	return out
}
