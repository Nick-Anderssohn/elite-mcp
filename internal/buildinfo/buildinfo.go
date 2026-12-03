// Package buildinfo identifies this build of elite-mcp.
//
// It owns the program name and version string, so that every place that
// needs to report them (for example the MCP server handshake) reads one
// source of truth.
package buildinfo

import "strings"

// Name is the program name.
const Name = "elite-mcp"

// defaultVersion is reported when no version has been set.
const defaultVersion = "dev"

// Version is a var, not a const, so a release build can set it with
// -ldflags -X.
var Version = defaultVersion

// Ident returns Name + "/" + v, where v is version with surrounding
// whitespace trimmed, or "dev" when that leaves it empty.
func Ident(version string) string {
	v := strings.TrimSpace(version)
	if v == "" {
		v = defaultVersion
	}
	return Name + "/" + v
}

// Current returns Ident(Version).
func Current() string {
	return Ident(Version)
}
