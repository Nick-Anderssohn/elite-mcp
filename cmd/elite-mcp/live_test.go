package main

import (
	"flag"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// live turns on TestLiveScenarios, which calls the real Spansh API, read-only,
// through a built program:
//
//	go build -o bin/elite-mcp.exe ./cmd/elite-mcp
//	go test ./cmd/elite-mcp -run '^TestLiveScenarios$' -v -args -live -exe=bin/elite-mcp.exe
var live = flag.Bool("live", false, "run the live scenarios against the real Spansh API; needs -exe")

// livePause is how long TestLiveScenarios waits between stopping one program
// and starting the next. Each process paces its own requests, but nothing
// paces two processes, so without it the new one's first request could
// follow the old one's last by less than upstream.DefaultMinInterval. The
// archtest rules forbid this package to import upstream, so the value is
// written out here.
const livePause = time.Second

// TestLiveScenarios asks the owner's questions of the built program, with its
// default settings, against the real Spansh: every scenario on the newest
// protocol path from one process, then S1 on the older path from a second.
// Each answer must pass its scenario's Check, and have at least one row where
// the scenario wants rows. It logs how long each call took, and mcptest logs
// how long each process took to answer its first request.
//
// If Spansh answers differently from the verified research, this test fails.
// Do not change a scenario's Check, a verification rule or a golden file to
// make it pass: report what was asked and what came back.
func TestLiveScenarios(t *testing.T) {
	if !*live || *exe == "" {
		t.Skip("calls the real Spansh API through a built program; run with -args -live -exe=bin/elite-mcp.exe")
	}

	// One process for every scenario on the newest path, so the value lists
	// and system lookups it keeps are fetched once.
	proc := mcptest.Start(t, serverProgram(t))
	cs := proc.Connect(mcptest.Newest)
	for _, sc := range scenarios.All() {
		t.Run(sc.ID, func(t *testing.T) { askLive(t, proc, cs, sc) })
	}
	if err := proc.Stop(); err != nil {
		t.Fatalf("%v\nstderr:\n%s", err, proc.Stderr())
	}

	time.Sleep(livePause)

	sc := scenarioByID(t, "S1")
	older := mcptest.Start(t, serverProgram(t))
	ocs := older.Connect(mcptest.Older)
	t.Run(sc.ID+"_older", func(t *testing.T) { askLive(t, older, ocs, sc) })
	if err := older.Stop(); err != nil {
		t.Errorf("%v\nstderr:\n%s", err, older.Stderr())
	}
}

// askLive makes sc's call, logs how long it took, and checks the answer. An
// answer without rows, such as a distance, is logged whole: it is one figure.
func askLive(t *testing.T, proc *mcptest.Process, cs *mcp.ClientSession, sc scenarios.Scenario) {
	t.Helper()
	got, took := callScenario(t, proc, cs, sc)
	if sc.HasRows() {
		t.Logf("%s for %s answered in %v with %d rows of %v", sc.Tool, sc.ID, took, len(sc.Rows(got)), got["total"])
	} else {
		t.Logf("%s for %s answered in %v: %v", sc.Tool, sc.ID, took, got)
	}
	checkAnswer(t, sc, got)
}
