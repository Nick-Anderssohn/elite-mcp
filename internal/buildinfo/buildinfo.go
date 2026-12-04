// Package buildinfo owns the program's name and version. No other package
// repeats either value.
package buildinfo

// Name is the program and MCP server name.
const Name = "elite-mcp"

// Version is a var so a release build can set it with -ldflags -X.
var Version = "dev"
