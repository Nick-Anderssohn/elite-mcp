package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// TestNoTestProgramUsesTheDefaultFolder checks that no program a test of
// this package starts reads the default journal folder, which on this PC is
// the owner's, except TestLiveState's, behind the -journal flag:
//
//   - only_helpers_make_programs: mcptest.Built and mcptest.ReRun are
//     called only by program; program only by serverProgram and
//     defaultFolderProgram; defaultFolderProgram only by TestLiveState; and
//     no test writes an mcptest.Program of its own.
//   - own_folder_comes_first: serverProgram's first argument gives a
//     journal folder in the test's temporary folder where no folder is, and
//     the caller's arguments follow it.
//   - program_reports_the_missing_folder: the program serverProgram starts
//     answers the state tool with the text of a folder that does not exist,
//     which neither the owner's folder nor a system without a default
//     folder gives.
func TestNoTestProgramUsesTheDefaultFolder(t *testing.T) {
	t.Run("only_helpers_make_programs", func(t *testing.T) {
		// Who may call each function, by the name of the calling function.
		allowed := map[string][]string{
			"mcptest.Built":        {"program"},
			"mcptest.ReRun":        {"program"},
			"program":              {"serverProgram", "defaultFolderProgram"},
			"defaultFolderProgram": {"TestLiveState"},
		}
		calls := map[string]int{}
		files, err := filepath.Glob("*_test.go")
		if err != nil {
			t.Fatal(err)
		}
		fset := token.NewFileSet()
		for _, file := range files {
			f, err := parser.ParseFile(fset, file, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil {
					continue
				}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.CallExpr:
						name := calleeName(n.Fun)
						callers, watched := allowed[name]
						if !watched {
							return true
						}
						calls[name]++
						if !slices.Contains(callers, fn.Name.Name) {
							t.Errorf("%s: %s calls %s; start a program through serverProgram", fset.Position(n.Pos()), fn.Name.Name, name)
						}
					case *ast.CompositeLit:
						if calleeName(n.Type) == "mcptest.Program" {
							t.Errorf("%s: %s writes an mcptest.Program of its own; start a program through serverProgram", fset.Position(n.Pos()), fn.Name.Name)
						}
					}
					return true
				})
			}
		}
		for name := range allowed {
			if calls[name] == 0 {
				t.Errorf("%s is never called, so this check looks at nothing", name)
			}
		}
	})

	t.Run("own_folder_comes_first", func(t *testing.T) {
		prog := serverProgram(t, "--log-level=debug")
		if len(prog.Args) != 2 || prog.Args[1] != "--log-level=debug" {
			t.Fatalf("args = %q, want the folder, then the caller's argument", prog.Args)
		}
		dir, ok := strings.CutPrefix(prog.Args[0], journalDirFlag+"=")
		if !ok {
			t.Fatalf("the first argument %q does not give a journal folder", prog.Args[0])
		}
		if !filepath.IsAbs(dir) || !strings.HasPrefix(dir, filepath.Dir(t.TempDir())) {
			t.Errorf("the journal folder %q is not in the test's temporary folder", dir)
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Errorf("a folder or file is at the journal folder given: %v", err)
		}
	})

	t.Run("program_reports_the_missing_folder", func(t *testing.T) {
		proc := mcptest.Start(t, serverProgram(t))
		cs := proc.Connect(mcptest.Newest)
		text := stateErrorText(t, proc, cs)
		if !strings.Contains(text, missingFolderText) || !strings.Contains(text, journalDirFlag) {
			t.Errorf("the state tool did not report a journal folder of the test's own that does not exist: %s", text)
		}
		if err := proc.Stop(); err != nil {
			t.Errorf("%v\nstderr:\n%s", err, proc.Stderr())
		}
	})
}

// calleeName returns the name of a called function or a type as the source
// writes it: "name" or "pkg.Name"; "" for anything else.
func calleeName(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		if pkg, ok := e.X.(*ast.Ident); ok {
			return pkg.Name + "." + e.Sel.Name
		}
	}
	return ""
}
