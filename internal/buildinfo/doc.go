// Package buildinfo holds the program's name, its version, the address of its
// repository, and the User-Agent built from the three.
//
// No other package repeats the name, the version or the address. The tests of
// internal/spansh, which may not import this package, write the User-Agent
// out.
//
// The version is "dev" unless the build sets Version with -ldflags -X. A
// release build sets it to its tag without the "v", so that what the program
// prints for --version, tells an MCP client and sends in its User-Agent all
// come from the tag.
//
// The User-Agent names the project and never its user: nothing in it differs
// between two copies of one version. TestRepositoryAddress holds the address
// to the module path in go.mod.
package buildinfo
