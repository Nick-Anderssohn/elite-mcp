package app

import (
	"path/filepath"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// toolListGolden holds the names of the tools the server lists, in order.
const toolListGolden = "testdata/tool_list.json"

// schemaGolden is the golden file of one tool's contract. Each tool has its
// own, so adding a tool never touches another tool's file.
func schemaGolden(tool string) string {
	return filepath.Join("testdata", "schemas", tool+".json")
}

// toolContract is the part of a listed tool that its golden file holds.
type toolContract struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	InputSchema  any    `json:"inputSchema"`
	OutputSchema any    `json:"outputSchema"`
}

// TestToolSchemasMatchGolden checks the tool list against its golden file,
// and each tool's description, input schema and output schema against that
// tool's own golden file, so a change to a contract is always deliberate.
// Subtests are named tool first, then path.
func TestToolSchemasMatchGolden(t *testing.T) {
	listed := map[string][]*mcp.Tool{}
	for _, p := range mcptest.Paths() {
		listed[p.Name] = listTools(t, mcptest.Connect(t, newServer(t), p))
	}

	t.Run("tool_list", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			matchGolden(t, toolListGolden, p, toolNames(listed[p.Name]))
		})
	})

	for _, tool := range listed[mcptest.Newest.Name] {
		t.Run(tool.Name, func(t *testing.T) {
			mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
				var found *mcp.Tool
				for _, other := range listed[p.Name] {
					if other.Name == tool.Name {
						found = other
					}
				}
				if found == nil {
					t.Fatalf("%s is not listed on the %s path", tool.Name, p.Name)
				}
				matchGolden(t, schemaGolden(found.Name), p, toolContract{
					Name:         found.Name,
					Description:  found.Description,
					InputSchema:  asJSON(t, found.InputSchema),
					OutputSchema: asJSON(t, found.OutputSchema),
				})
			})
		})
	}
}
