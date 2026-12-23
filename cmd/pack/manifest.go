package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/buildinfo"
	"github.com/Nick-Anderssohn/elite-mcp/internal/config"
)

// The paths inside the bundle that the manifest and the archive share.
const (
	manifestPath      = "manifest.json"
	bundleProgramPath = "server/" + programFile
)

// journalDirSetting is the key of the extension's one setting. The manifest
// names it twice: where the setting is described, and where the program's
// argument takes its value.
const journalDirSetting = "journal_dir"

// manifest is a bundle's manifest.json, in version 0.3 of the format, which
// MANIFEST.md of modelcontextprotocol/mcpb describes. It holds the fields
// this bundle uses, not all there are.
type manifest struct {
	ManifestVersion string             `json:"manifest_version"`
	Name            string             `json:"name"`
	Version         string             `json:"version"`
	Description     string             `json:"description"`
	Author          author             `json:"author"`
	Repository      repository         `json:"repository"`
	Homepage        string             `json:"homepage"`
	License         string             `json:"license"`
	Server          server             `json:"server"`
	Compatibility   compatibility      `json:"compatibility"`
	UserConfig      map[string]setting `json:"user_config"`
}

type author struct {
	Name string `json:"name"`
}

type repository struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type server struct {
	Type       string    `json:"type"`
	EntryPoint string    `json:"entry_point"`
	MCPConfig  mcpConfig `json:"mcp_config"`
}

type mcpConfig struct {
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
}

type compatibility struct {
	Platforms []string `json:"platforms"`
}

type setting struct {
	Type        string `json:"type"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
	Default     string `json:"default"`
}

// newManifest returns the manifest of the bundle for version.
func newManifest(version string) (manifest, error) {
	owner, err := repositoryOwner()
	if err != nil {
		return manifest{}, err
	}
	return manifest{
		ManifestVersion: "0.3",
		Name:            buildinfo.Name,
		Version:         version,
		Description: "Answers Elite Dangerous questions: searches of stations, markets, ships, modules, bodies and systems, " +
			"and your own state, read from the game's journal files on this PC.",
		Author:     author{Name: owner},
		Repository: repository{Type: "git", URL: buildinfo.Repository},
		Homepage:   buildinfo.Repository,
		License:    "Apache-2.0",
		Server: server{
			Type:       "binary",
			EntryPoint: bundleProgramPath,
			MCPConfig: mcpConfig{
				Command: "${__dirname}/" + bundleProgramPath,
				Args:    []string{"--" + config.JournalDirFlag + "=${user_config." + journalDirSetting + "}"},
				Env:     map[string]string{},
			},
		},
		Compatibility: compatibility{Platforms: []string{"win32"}},
		UserConfig: map[string]setting{
			journalDirSetting: {
				Type:  "directory",
				Title: "Journal folder",
				Description: "Leave this empty unless the game writes its journals somewhere other than your Saved Games folder. " +
					"It is the folder that holds the Journal.*.log files.",
				// An empty default makes Claude pass an empty value when the
				// player sets nothing, which the program reads as its default
				// folder.
				Default: "",
			},
		},
	}, nil
}

// repositoryOwner is the account that owns the repository, the first part of
// its address's path. It is taken from the address, which buildinfo states
// once.
func repositoryOwner() (string, error) {
	u, err := url.Parse(buildinfo.Repository)
	if err != nil {
		return "", fmt.Errorf("the repository's address: %w", err)
	}
	owner, _, ok := strings.Cut(strings.TrimPrefix(u.Path, "/"), "/")
	if !ok || owner == "" {
		return "", fmt.Errorf("the repository's address %q names no owner", buildinfo.Repository)
	}
	return owner, nil
}

// encode returns the manifest as the bundle holds it: indented JSON, since a
// person may open it.
func (m manifest) encode() ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		return nil, fmt.Errorf("the manifest: %w", err)
	}
	return buf.Bytes(), nil
}
