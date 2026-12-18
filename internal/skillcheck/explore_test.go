package skillcheck

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Spec 027: the skill looks at the screen before it writes a mobile recipe. The rules are in the Mobile section of
// references/record-recipes.md, checked like the rules of the earlier references.

// US1-AS1, FR-001: look with the executor's own `source` action in a scratch case, before the first step and again after each
// step that changes the screen, and write only what the screen showed.
func TestExplore_US1AS1_LookAtTheScreenWithSourceBeforeAndAfterEachChange(t *testing.T) {
	text := recordText(t)
	requireParagraph(t, text, "`source`", `scratch`, `before (you write )?(the|a|any) (first )?(step|case)`, `screen`)
	requireParagraph(t, text, "`source`", `after each step that changes the screen`)
	requireParagraph(t, text, `write only what the screen showed`)
}

// US1-AS2, D-003: a locator that was not seen on this screen is not written, whatever its origin; the public example is the layout of a
// recipe and not the locators of the app.
func TestExplore_US1AS2_ALocatorNotSeenOnThisScreenIsNotWritten(t *testing.T) {
	text := recordText(t)
	requireParagraph(t, text, `not seen on this screen`, `example`, `layout`)
	requireParagraph(t, text, `copied from`, `example`, `remembered`)
}

// US1-AS3: a scenario of the form "no longer shows X" is proven with a waitFor on X in the state absent, not by reading another element.
func TestExplore_US1AS3_NoLongerShowsIsAnAbsentWait(t *testing.T) {
	text := recordText(t)
	requireParagraph(t, text, `no longer`, "`waitFor`", `absent`, `not by reading`)
}

// US3-AS1, FR-003, NFR-001: the skill is 1.3.2 in release.env and SKILL.md and the reference stays within 90 lines.
func TestExplore_US3AS1_VersionAndLength(t *testing.T) {
	root := repoRoot(t)
	require.Contains(t, readFile(t, filepath.Join(root, "skills", "venom-pluries", "release.env")), "SKILL_VERSION=1.3.4")
	require.Contains(t, skillText(t, "SKILL.md"), "| Skill version | 1.3.4 |")
	lines := strings.Count(recordText(t), "\n") + 1
	require.LessOrEqual(t, lines, 90, "record-recipes.md has %d lines", lines)
}

// US3-AS2, D-002 of spec 024: until the release the pages and the README name the tag that exists on the public fork. This held on
// 2026-12-13 until the release of 1.3.2, which moves them (D-002: only after the tag exists); from then on they name the new tag
// and no longer the old one.
func TestExplore_US3AS2_PagesAndReadmeNameTheTagOfTheReleasedVersion(t *testing.T) {
	root := repoRoot(t)
	readme := readFile(t, filepath.Join(root, "README.md"))
	require.Contains(t, readme, "skill-v1.3.3")
	require.NotContains(t, readme, "skill-v1.3.2")
	page := readFile(t, filepath.Join(root, "site", "pages", "skill.md"))
	require.Contains(t, page, "skill-v1.3.3")
	require.NotContains(t, page, "skill-v1.3.2")
}

// US1-AS2 (the evaluation of 2026-12-13): a locator for a state the screen is not in yet, such as the counter after a press, is written only
// after the step that gets there has run and the screen was looked at again; the three runs of the first text looked once, before any press,
// and wrote the locators "1" and "2" without having seen them.
func TestExplore_US1AS2_ALocatorForAStateNotReachedYetWaitsForTheStep(t *testing.T) {
	text := recordText(t)
	requireParagraph(t, text, `state the screen is not in yet`, `run the step that gets there`, `look again`, `then write`)
}
