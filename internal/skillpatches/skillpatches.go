// Package skillpatches checks that the project's own changes to vendored skill and pack files are still there. A skills upgrade
// replaces those files with the upstream's; this check turns the silent loss into a failure that names each missing patch, why it
// exists and how to restore it (spec 029).
package skillpatches

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Patch is one project change to a vendored file: the literal markers that prove it is there, why it exists and how to restore it.
type Patch struct {
	ID      string   `json:"id"`
	File    string   `json:"file"`
	Markers []string `json:"markers"`
	Why     string   `json:"why"`
	Restore string   `json:"restore"`
}

// Manifest is the record of the patches, docs/compliance/skill-patches.json.
type Manifest struct {
	Classification string  `json:"classification"`
	Patches        []Patch `json:"patches"`
}

// Load reads the manifest at path and refuses one that would check nothing, or check it twice (FR-003).
func Load(path string) (Manifest, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, fmt.Errorf("skill patches: %w", err)
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return Manifest{}, fmt.Errorf("skill patches: %s is not valid JSON: %w", filepath.Base(path), err)
	}
	if problems := Validate(m); len(problems) > 0 {
		return Manifest{}, errors.New("skill patches: the manifest is not valid: " + strings.Join(problems, "; "))
	}
	return m, nil
}

// Validate returns what is wrong with the manifest itself, one line each, in a stable order.
func Validate(m Manifest) []string {
	if len(m.Patches) == 0 {
		return []string{"the manifest lists no patch"}
	}
	var problems []string
	seen := map[string]bool{}
	for _, p := range m.Patches {
		name := p.ID
		switch {
		case p.ID == "":
			name = "an entry"
			problems = append(problems, "an entry has no id")
		case seen[p.ID]:
			problems = append(problems, p.ID+" is used twice")
		}
		seen[p.ID] = true
		problems = append(problems, validatePatch(name, p)...)
	}
	return problems
}

func validatePatch(name string, p Patch) []string {
	var problems []string
	for _, f := range []struct {
		field string
		empty bool
	}{{"file", p.File == ""}, {"reason", p.Why == ""}, {"restore command", p.Restore == ""}, {"marker", len(p.Markers) == 0}} {
		if f.empty {
			problems = append(problems, fmt.Sprintf("%s has no %s", name, f.field))
		}
	}
	if p.File != "" && !insideRepository(p.File) {
		problems = append(problems, name+" has a file outside the repository")
	}
	for _, m := range p.Markers {
		switch {
		case m == "":
			problems = append(problems, name+" has an empty marker")
		case strings.ContainsAny(m, "\r\n"):
			problems = append(problems, name+" has a marker with a line break")
		}
	}
	return problems
}

// insideRepository says whether a manifest path stays under the repository root: relative, no drive, no ".." step.
func insideRepository(file string) bool {
	slashed := strings.ReplaceAll(file, "\\", "/")
	if path.IsAbs(slashed) || filepath.IsAbs(file) || (len(slashed) > 1 && slashed[1] == ':') {
		return false
	}
	for _, part := range strings.Split(slashed, "/") {
		if part == ".." {
			return false
		}
	}
	return true
}

// Check returns one line for each marker that is missing from a patched file, or for a patched file that does not exist, in the order
// of the manifest. A line holds the id, the file, what is missing, why the patch exists and how to restore it (FR-002).
func Check(root string, patches []Patch) []string {
	var problems []string
	for _, p := range patches {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p.File)))
		if err != nil {
			problems = append(problems, line(p, "the file does not exist or cannot be read"))
			continue
		}
		text := string(raw)
		for _, marker := range p.Markers {
			if !strings.Contains(text, marker) {
				problems = append(problems, line(p, fmt.Sprintf("the marker %q is missing", marker)))
			}
		}
	}
	return problems
}

func line(p Patch, what string) string {
	return fmt.Sprintf("%s %s: %s; why it exists: %s; restore: %s", p.ID, p.File, what, p.Why, p.Restore)
}

// ManifestPath is where the manifest lives, relative to the repository root.
const ManifestPath = "docs/compliance/skill-patches.json"

// Locate finds the manifest under root. Where the repository's private files are absent (the public mirror strips docs/ and .claude/)
// it says to skip; where they are there and the manifest is not, that is an error, so that deleting the manifest cannot switch the
// guard off (spec 029, review of 2026-12-14).
func Locate(root string) (manifest string, skip bool, err error) {
	manifest = filepath.Join(root, filepath.FromSlash(ManifestPath))
	if _, statErr := os.Stat(manifest); statErr == nil {
		return manifest, false, nil
	}
	if _, statErr := os.Stat(filepath.Join(root, ".claude")); statErr != nil {
		return "", true, nil
	}
	return "", false, fmt.Errorf("skill patches: %s is missing from a tree that has .claude/: restore it, the guard cannot run without it", ManifestPath)
}
