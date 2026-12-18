package skillcheck

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Spec 034: the conversion of an Appium session says that each mobile case opens its own session and starts from a fresh app.

// appiumSection is the Appium section of references/convert-automation.md, up to the next heading.
func appiumSection(t *testing.T) string {
	t.Helper()
	text := skillText(t, "references/convert-automation.md")
	i := strings.Index(text, "## An Appium session or script")
	require.GreaterOrEqual(t, i, 0, "the Appium section is there")
	rest := text[i:]
	if j := strings.Index(rest[3:], "\n## "); j >= 0 {
		rest = rest[:j+3]
	}
	return rest
}

// US1-AS1: each mobile case opens its own session and starts from a fresh app, so a case repeats the steps the session made before its check.
func TestFreshSession_US1AS1_EachCaseOpensItsOwnSessionAndRepeatsTheStepsBeforeItsCheck(t *testing.T) {
	requireParagraph(t, appiumSection(t), `own session`, `fresh`, `repeat`, `before its check`)
}

// US1-AS2: a check on an element the case's own steps never created or changed proves nothing.
func TestFreshSession_US1AS2_ACheckOnAnElementTheCaseNeverMadeProvesNothing(t *testing.T) {
	requireParagraph(t, appiumSection(t), `proves nothing`, `never created`, `first makes it`)
}

// US1-AS5, NFR-001: version 1.3.4, the reference within 140 lines and the paragraph within 6.
func TestFreshSession_US1AS5_VersionAndLength(t *testing.T) {
	root := repoRoot(t)
	require.Contains(t, readFile(t, filepath.Join(root, "skills", "venom-pluries", "release.env")), "SKILL_VERSION=1.3.4")
	require.Contains(t, skillText(t, "SKILL.md"), "| Skill version | 1.3.4 |")
	require.LessOrEqual(t, strings.Count(skillText(t, "references/convert-automation.md"), "\n")+1, 140)
	for _, p := range strings.Split(strings.ReplaceAll(appiumSection(t), "\r\n", "\n"), "\n\n") {
		if strings.Contains(p, "own session") {
			require.LessOrEqual(t, strings.Count(p, "\n")+1, 6, "the paragraph is short")
		}
	}
}
