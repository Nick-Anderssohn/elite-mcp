// Package toolkit holds the rules every tool shares: building a tool's schema
// from its Go input type plus the limits and lists in its Def, the read-only
// annotation, a deadline for each call, turning any failure of a tool call
// into an error result the model can read, and a log line per call.
//
// A tool registers with Add and sees no MCP types. The server installs the
// per-call rules once with Protect.
//
// In short, it holds the rules every tool shares: schema, annotations, call
// deadline, panic and error handling, the per-call log line, and `Count`, by
// which a handler adds named counts, numbers only, to its own call's log line.
package toolkit
