package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/buildinfo"
)

// The release files. Links to the latest release name them, so no name holds
// a version.
const (
	bundleFile    = buildinfo.Name + ".mcpb"
	zipFile       = buildinfo.Name + "-windows-amd64.zip"
	checksumsFile = "SHA256SUMS.txt"
)

// programFile is the server program's name in both archives.
const programFile = buildinfo.Name + ".exe"

// licenceFiles are the files at the root of the repository that both archives
// hold, because the licences of the linked code and the copied data ask for
// them.
var licenceFiles = []string{"LICENSE", "NOTICE", "THIRD_PARTY_LICENSES.txt"}

// versionTimeout bounds the start of the program that asks for its version.
// It is generous, since antivirus scanning can hold a freshly built program.
const versionTimeout = 2 * time.Minute

// semver is the form of a version, as semver.org gives it.
var semver = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)` +
	`(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?` +
	`(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`)

// request is what pack needs.
type request struct {
	Program string // the built server program
	Version string // the version it was built with, without a "v"
	Out     string // the folder the release files go to; made when missing
	Root    string // the root of the repository, which holds the licence files
}

// entry is one file of an archive.
type entry struct {
	path string
	mode fs.FileMode
	data []byte
}

// pack writes the release files and returns their paths. It checks everything
// it was given, and makes both archives, before it writes the first file.
func pack(req request) ([]string, error) {
	if !semver.MatchString(req.Version) {
		return nil, fmt.Errorf("the version %q is not semver, such as 1.2.3 or 1.2.3-rc.1, without a v", req.Version)
	}
	if err := checkReportedVersion(req.Program, req.Version); err != nil {
		return nil, err
	}

	program, err := os.ReadFile(req.Program)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(req.Program)
	if err != nil {
		return nil, err
	}
	var licences []entry
	for _, name := range licenceFiles {
		data, err := os.ReadFile(filepath.Join(req.Root, name))
		if err != nil {
			return nil, fmt.Errorf("a licence file, looked for at the root of the checkout: %w", err)
		}
		licences = append(licences, entry{name, 0o644, data})
	}
	m, err := newManifest(req.Version)
	if err != nil {
		return nil, err
	}
	manifestJSON, err := m.encode()
	if err != nil {
		return nil, err
	}

	bundle, err := archive(info.ModTime(), append([]entry{
		{manifestPath, 0o644, manifestJSON},
		{bundleProgramPath, 0o755, program},
	}, licences...))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", bundleFile, err)
	}
	plain, err := archive(info.ModTime(), append([]entry{
		{programFile, 0o755, program},
	}, licences...))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", zipFile, err)
	}

	if err := os.MkdirAll(req.Out, 0o755); err != nil {
		return nil, err
	}
	var written []string
	for _, f := range []struct {
		name string
		data []byte
	}{
		{bundleFile, bundle},
		{zipFile, plain},
		{checksumsFile, []byte(checksumLine(bundleFile, bundle) + checksumLine(zipFile, plain))},
	} {
		path := filepath.Join(req.Out, f.name)
		if err := os.WriteFile(path, f.data, 0o644); err != nil {
			return nil, err
		}
		written = append(written, path)
	}
	return written, nil
}

// checkReportedVersion starts program with --version and returns an error
// unless it reports buildinfo's name and the version want. The server prints
// its version and exits before it looks at any folder.
func checkReportedVersion(program, want string) error {
	path, err := filepath.Abs(program)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), versionTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, "--version").Output()
	if err != nil {
		return fmt.Errorf("asking %s for its version: %w", program, err)
	}
	reported := strings.TrimSpace(string(out))
	got, ok := strings.CutPrefix(reported, buildinfo.Name+" ")
	if !ok {
		return fmt.Errorf("%s is not %s: asked for its version, it says %q", program, buildinfo.Name, reported)
	}
	if got != want {
		return fmt.Errorf("the program reports version %s, and the version given is %s", got, want)
	}
	return nil
}

// archive returns a zip of entries, each dated modified.
func archive(modified time.Time, entries []entry) ([]byte, error) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e.path, Method: zip.Deflate, Modified: modified.UTC()}
		h.SetMode(e.mode)
		f, err := w.CreateHeader(h)
		if err != nil {
			return nil, err
		}
		if _, err := f.Write(e.data); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// checksumLine is a file's line of SHA256SUMS.txt, as sha256sum writes it.
func checksumLine(name string, data []byte) string {
	return fmt.Sprintf("%x  %s\n", sha256.Sum256(data), name)
}
