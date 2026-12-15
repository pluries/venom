package skillpatches

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Spec 029: the project's patches to vendored skill files are checked, so that a skills upgrade that removes one fails a test that names it.

var scanner = Patch{
	ID:      "P1",
	File:    ".claude/skills/cst-g-commit/scripts/secret-patterns.js",
	Markers: []string{"function isAllowedFinding", "publish-scan-allow.txt"},
	Why:     "the secret scan reads the reviewed-exceptions file (D-022 of spec 013)",
	Restore: "git cherry-pick -n 126ec043",
}

var hook = Patch{
	ID:      "P3",
	File:    ".claude/hooks/secrets-guard.js",
	Markers: []string{"PATTERNS.isAllowedFinding("},
	Why:     "the edit hook honours the reviewed-exceptions file",
	Restore: "git cherry-pick d5897e2f (a protected path: the maker applies it)",
}

// tree writes files under a temporary root and returns it.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, text := range files {
		path := filepath.Join(root, filepath.FromSlash(rel))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
	}
	return root
}

// goodFiles holds both patches.
func goodFiles() map[string]string {
	return map[string]string{
		scanner.File: "const A = 'docs/compliance/publish-scan-allow.txt';\nfunction isAllowedFinding(file, kind) {}\n",
		hook.File:    "if (m && !PATTERNS.isAllowedFinding(file, m.kind)) hits.push(x);\n",
	}
}

// US1-AS1: every marker present, nothing reported.
func TestCheck_US1AS1_AllPatchesPresentReportsNothing(t *testing.T) {
	assert.Empty(t, Check(tree(t, goodFiles()), []Patch{scanner, hook}))
}

// US1-AS2: one marker removed, exactly that patch is reported, with the file, the marker, the reason and the restore command.
func TestCheck_US1AS2_AMissingMarkerNamesThePatch(t *testing.T) {
	files := goodFiles()
	files[scanner.File] = "const A = 'docs/compliance/publish-scan-allow.txt';\n" // the function is gone
	problems := Check(tree(t, files), []Patch{scanner, hook})

	require.Len(t, problems, 1)
	for _, want := range []string{"P1", scanner.File, "function isAllowedFinding", scanner.Why, scanner.Restore} {
		assert.Contains(t, problems[0], want)
	}
	assert.NotContains(t, problems[0], "publish-scan-allow.txt\" is missing", "the marker that is present is not reported")
}

// US1-AS3: a patched file that does not exist is reported, and does not pass.
func TestCheck_US1AS3_AMissingFileIsReported(t *testing.T) {
	files := goodFiles()
	delete(files, hook.File)
	problems := Check(tree(t, files), []Patch{scanner, hook})

	require.Len(t, problems, 1)
	assert.Contains(t, problems[0], "P3")
	assert.Contains(t, problems[0], hook.File)
	assert.Contains(t, problems[0], "does not exist")
	assert.Contains(t, problems[0], hook.Restore)
}

// Two patches missing are two lines, in the order of the manifest.
func TestCheck_EachMissingPatchIsOneLine(t *testing.T) {
	problems := Check(tree(t, map[string]string{}), []Patch{scanner, hook})
	require.Len(t, problems, 2)
	assert.True(t, strings.HasPrefix(problems[0], "P1 "), problems[0])
	assert.True(t, strings.HasPrefix(problems[1], "P3 "), problems[1])
}

// US2-AS2: a manifest that would check nothing, or twice, is refused.
func TestValidate_US2AS2_AManifestThatChecksNothingIsRefused(t *testing.T) {
	cases := map[string]struct {
		patch Patch
		want  string
	}{
		"no marker":       {Patch{ID: "P9", File: "a", Why: "w", Restore: "r"}, "P9 has no marker"},
		"an empty marker": {Patch{ID: "P9", File: "a", Markers: []string{""}, Why: "w", Restore: "r"}, "P9 has an empty marker"},
		"no restore":      {Patch{ID: "P9", File: "a", Markers: []string{"m"}, Why: "w"}, "P9 has no restore command"},
		"no reason":       {Patch{ID: "P9", File: "a", Markers: []string{"m"}, Restore: "r"}, "P9 has no reason"},
		"no file":         {Patch{ID: "P9", Markers: []string{"m"}, Why: "w", Restore: "r"}, "P9 has no file"},
		"no id":           {Patch{File: "a", Markers: []string{"m"}, Why: "w", Restore: "r"}, "an entry has no id"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			problems := Validate(Manifest{Patches: []Patch{c.patch}})
			require.NotEmpty(t, problems)
			assert.Contains(t, strings.Join(problems, "\n"), c.want)
		})
	}
	dup := Validate(Manifest{Patches: []Patch{scanner, scanner}})
	assert.Contains(t, strings.Join(dup, "\n"), "P1 is used twice")
	assert.Contains(t, strings.Join(Validate(Manifest{}), "\n"), "no patch")
	assert.Empty(t, Validate(Manifest{Patches: []Patch{scanner, hook}}))
}

// US2-AS2: Load refuses an invalid manifest and a file that is not JSON.
func TestLoad_US2AS2_RefusesAnInvalidManifest(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.json")
	require.NoError(t, os.WriteFile(bad, []byte(`{"patches":[{"id":"P9","file":"a"}]}`), 0o600))
	_, err := Load(bad)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "P9 has no marker")

	notJSON := filepath.Join(dir, "x.json")
	require.NoError(t, os.WriteFile(notJSON, []byte("not json"), 0o600))
	_, err = Load(notJSON)
	require.Error(t, err)

	_, err = Load(filepath.Join(dir, "absent.json"))
	require.Error(t, err)
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	require.NoError(t, err)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		require.NotEqual(t, dir, parent, "repository root (go.mod) not found")
		dir = parent
	}
}

// US1-AS4, US2-AS1: the real repository has the six recorded patches, each with what a person needs to restore it. Where the manifest is
// absent (the public mirror strips docs/ and .claude/), the test is skipped and not failed.
func TestRealTree_US1AS4_TheRepositoryHasEveryRecordedPatch(t *testing.T) {
	root := repoRoot(t)
	path, skip, err := Locate(root)
	require.NoError(t, err)
	if skip {
		t.Skip("the manifest is private (absent from the public mirror)")
	}
	m, err := Load(path)
	require.NoError(t, err)
	require.Len(t, m.Patches, 6, "the six patches of D-003")

	problems := Check(root, m.Patches)
	assert.Empty(t, problems, "a project patch to a vendored skill file is missing; restore it as each line says:\n%s", strings.Join(problems, "\n"))
}

// US2-AS1: the hook's restore command says that the file is a protected path.
func TestRealTree_US2AS1_TheHooksRestoreCommandNamesTheProtectedPath(t *testing.T) {
	path, skip, err := Locate(repoRoot(t))
	require.NoError(t, err)
	if skip {
		t.Skip("the manifest is private (absent from the public mirror)")
	}
	m, err := Load(path)
	require.NoError(t, err)
	for _, p := range m.Patches {
		if p.File == ".claude/hooks/secrets-guard.js" {
			assert.Contains(t, p.Restore, "protected")
			return
		}
	}
	t.Fatal("the hook's patch is not in the manifest")
}

// US3-AS1, US3-AS2: CLAUDE.md names the manifest and the rule, and does not tell the reader to skip the guard.
func TestRealTree_US3_ClaudeMdStatesTheRule(t *testing.T) {
	root := repoRoot(t)
	text, err := os.ReadFile(filepath.Join(root, "CLAUDE.md"))
	if err != nil {
		if _, dirErr := os.Stat(filepath.Join(root, ".claude")); dirErr != nil {
			t.Skip("CLAUDE.md is private (absent from the public mirror)")
		}
		t.Fatal("CLAUDE.md is missing from a tree that has .claude/: the rule about the manifest is gone")
	}
	body := string(text)
	assert.Contains(t, body, "docs/compliance/skill-patches.json")
	assert.Contains(t, body, "internal/skillpatches")
	line := ""
	for _, l := range strings.Split(body, "\n") {
		if strings.Contains(l, "skill-patches.json") {
			line += l + "\n"
		}
	}
	for _, bad := range []string{"skip the guard", "disable the guard", "loosen the guard", "comment out"} {
		assert.NotContains(t, strings.ToLower(line), bad)
	}
}

// US1-AS4 (negative): deleting the manifest of a private tree must fail, not skip; the public mirror, which has neither, skips.
func TestLocate_US1AS4_ADeletedManifestIsNotASkip(t *testing.T) {
	withManifest := tree(t, map[string]string{ManifestPath: "{}"})
	path, skip, err := Locate(withManifest)
	require.NoError(t, err)
	assert.False(t, skip)
	assert.Equal(t, filepath.Join(withManifest, filepath.FromSlash(ManifestPath)), path)

	privateWithout := tree(t, map[string]string{".claude/rules/x.md": "x"})
	_, skip, err = Locate(privateWithout)
	require.Error(t, err, "the manifest is gone from a tree that has .claude/")
	assert.False(t, skip)
	assert.Contains(t, err.Error(), ManifestPath)

	_, skip, err = Locate(tree(t, map[string]string{"README.md": "public"}))
	require.NoError(t, err)
	assert.True(t, skip, "the public mirror has neither .claude/ nor the manifest")
}

// US2-AS2: the order of the problems of one entry is the same on every run, and an entry with no id is still checked in full.
func TestValidate_US2AS2_TheProblemsAreInAStableOrder(t *testing.T) {
	want := []string{"P9 has no file", "P9 has no reason", "P9 has no restore command", "P9 has no marker"}
	for i := 0; i < 30; i++ {
		assert.Equal(t, want, Validate(Manifest{Patches: []Patch{{ID: "P9"}}}), "run %d", i)
	}
	problems := strings.Join(Validate(Manifest{Patches: []Patch{{File: "a"}}}), "\n")
	for _, w := range []string{"an entry has no id", "an entry has no reason", "an entry has no restore command", "an entry has no marker"} {
		assert.Contains(t, problems, w)
	}
}

// US2-AS2: a file outside the repository, and a marker no line can hold, are refused.
func TestValidate_US2AS2_ARiskyEntryIsRefused(t *testing.T) {
	good := Patch{ID: "P9", File: "a/b.js", Markers: []string{"m"}, Why: "w", Restore: "r"}
	for name, c := range map[string]struct {
		edit func(Patch) Patch
		want string
	}{
		"a path with ..":        {func(p Patch) Patch { p.File = "../x.js"; return p }, "P9 has a file outside the repository"},
		"a nested ..":           {func(p Patch) Patch { p.File = "a/../../x.js"; return p }, "P9 has a file outside the repository"},
		"an absolute path":      {func(p Patch) Patch { p.File = "/etc/hosts"; return p }, "P9 has a file outside the repository"},
		"a windows drive":       {func(p Patch) Patch { p.File = "C:/x.js"; return p }, "P9 has a file outside the repository"},
		"a marker with a break": {func(p Patch) Patch { p.Markers = []string{"a\nb"}; return p }, "P9 has a marker with a line break"},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Contains(t, strings.Join(Validate(Manifest{Patches: []Patch{c.edit(good)}}), "\n"), c.want)
		})
	}
	assert.Empty(t, Validate(Manifest{Patches: []Patch{good}}))
}
