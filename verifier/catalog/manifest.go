package catalog

import (
	"encoding/json"
	"fmt"
	"io/fs"

	"github.com/Animus-OSC/argus-open/verifier/gap"
	"github.com/Animus-OSC/argus-open/verifier/seal"
)

const ManifestVersion = "argus.catalog/v1"

// Coverage counts the declared support for headlines, independently of any run.
type Coverage struct {
	Headlines    int `json:"headlines"`
	ByCheck      int `json:"by_check"`
	ByRecord     int `json:"by_record"`
	Unformalized int `json:"unformalized"`
}

// Metadata summarizes an embedded profile. Revision binds every byte, including
// the declared source trees, scripts, rules and claims. Zero tasks means that
// this revision does not declare a minimum.
type Metadata struct {
	ID           string   `json:"id"`
	Revision     string   `json:"revision"`
	Title        string   `json:"title"`
	Commit       string   `json:"commit"`
	Runner       string   `json:"runner"`
	Level        string   `json:"level"`
	Checks       int      `json:"checks"`
	Tools        []string `json:"tools"`
	CPU          []string `json:"cpu_features"`
	MemoryMiB    int      `json:"memory_mib"`
	Tasks        int      `json:"tasks"`
	WallSeconds  int      `json:"wall_seconds"`
	Jobs         int      `json:"jobs"`
	Script       string   `json:"script,omitempty"`
	ScriptDigest string   `json:"script_sha256,omitempty"`
	Coverage     Coverage `json:"coverage"`
}

// Manifest lists each profile by ID and hashes all embedded files by path,
// including reviewed scripts. The digest covers the version and the file
// inventory. Derived summaries are excluded so presentation can evolve.
type Manifest struct {
	Version  string            `json:"version"`
	Digest   string            `json:"digest"`
	Files    map[string]string `json:"files"`
	Profiles []Metadata        `json:"profiles"`
}

func inventoryDigest(src fs.FS) (map[string]string, string, error) {
	sums := make(map[string]string)
	err := fs.WalkDir(src, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := fs.ReadFile(src, name)
		if err != nil {
			return fmt.Errorf("catalog %s: %w", name, err)
		}
		sums[name] = seal.Digest(raw)
		return nil
	})
	if err != nil {
		return nil, "", err
	}
	// encoding/json orders string keys lexicographically.
	raw, err := json.Marshal(sums)
	if err != nil {
		return nil, "", err
	}
	return sums, seal.Digest(append([]byte(ManifestVersion+"\n"), raw...)), nil
}

func summarize(p Profile, raw []byte) Metadata {
	r := p.Runner
	m := Metadata{
		ID: p.ID, Revision: seal.Digest(raw), Title: p.Title, Commit: p.Commit,
		Runner: r.Kind, Level: r.Level, Checks: len(p.Stages), Tools: append([]string{}, r.Tools...),
		CPU: append([]string{}, r.Processor...), MemoryMiB: r.MemoryMB, Tasks: r.Processes,
		WallSeconds: r.WallSeconds, Jobs: r.Jobs, Script: r.Script, ScriptDigest: r.ScriptSHA256,
	}
	for _, c := range p.Claims {
		if !c.Headline {
			continue
		}
		m.Coverage.Headlines++
		switch c.Support {
		case gap.ByCheck:
			m.Coverage.ByCheck++
		case gap.ByRecord:
			m.Coverage.ByRecord++
		case gap.Unformalized:
			m.Coverage.Unformalized++
		}
	}
	return m
}

// Inventory reads embedded data only. It neither checks out sources nor starts
// any tool supplied by a profile.
func Inventory() (Manifest, error) {
	ids, err := IDs()
	if err != nil {
		return Manifest{}, err
	}
	sums, digest, err := inventoryDigest(files)
	if err != nil {
		return Manifest{}, err
	}
	m := Manifest{Version: ManifestVersion, Digest: digest, Files: sums, Profiles: make([]Metadata, 0, len(ids))}
	for _, id := range ids {
		p, raw, err := Get(id)
		if err != nil {
			return Manifest{}, err
		}
		m.Profiles = append(m.Profiles, summarize(p, raw))
	}
	return m, nil
}
