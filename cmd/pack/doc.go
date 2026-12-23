// Command pack builds the files of a release from the built server program.
//
// Run it from the root of the checkout, where the licence files are:
//
//	go run ./cmd/pack --program=<elite-mcp.exe> --version=<version> --out=<folder>
//
// The release workflow and a developer who tries a bundle run this same
// command. The program given is the Windows one, amd64; pack starts it once,
// with --version, so pack runs on Windows too.
//
// # What it writes
//
// Three files, whose names hold no version, so that a link to a file of the
// latest release never changes:
//
//   - elite-mcp.mcpb, the bundle the Claude desktop app installs: a zip that
//     holds manifest.json, server/elite-mcp.exe, LICENSE, NOTICE and
//     THIRD_PARTY_LICENSES.txt.
//   - elite-mcp-windows-amd64.zip: the program and the same three licence
//     files, for every other app.
//   - SHA256SUMS.txt: the checksums of the two, as sha256sum -c reads them.
//
// An archive is a function of what goes into it: its files carry the
// program's own time, never the time of packing. The bundle is made here and
// not with the mcpb command-line tool, which needs Node.
//
// # One version
//
// The version is semver, given without a "v". Pack writes nothing when the
// program reports another version than the one given, so the program, the
// manifest and the User-Agent of one download always agree.
//
// # The manifest
//
// pack owns the manifest, in manifest.go. Claude builds the identity of the
// installed extension from the manifest's author name and its name, so a
// change to either would make an update install as a second extension. Both
// come from buildinfo: the author is the account in the repository's address.
// The journal folder is an optional setting of the extension. Left empty, it
// reaches the program as an empty flag, which config reads as the default
// folder.
//
// # The licences of the linked code
//
// THIRD_PARTY_LICENSES.txt, at the root of the repository, holds the licence
// of every module linked into the program, and Go's. TestThirdPartyLicenses
// holds it to what is linked, and with -update writes it again:
//
//	go test ./cmd/pack -run '^TestThirdPartyLicenses$' -args -update
package main
