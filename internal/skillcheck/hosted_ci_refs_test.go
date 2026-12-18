package skillcheck

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Spec 036: the references of the CI systems that have hosted runners say that a mobile recipe does not run on them.

// US1-AS1: each of the three references says it, where the workflow is described.
func TestHostedCIRefs_US1AS1_EachReferenceStopsAMobileRecipe(t *testing.T) {
	for file, hosted := range map[string]string{
		"references/ci-github.md": `github-hosted`,
		"references/ci-gitlab.md": `shared runner`,
		"references/ci-azure.md":  `microsoft-hosted`,
	} {
		text := skillText(t, file)
		requireParagraph(t, text, `mobile recipe`, hosted, `do not write`, `install appium`, `not even`, `record-recipes.md`)
	}
}

// US1-AS5, NFR-001: version 1.3.6 and each of the three references within 70 lines.
func TestHostedCIRefs_US1AS5_VersionAndLength(t *testing.T) {
	root := repoRoot(t)
	require.Contains(t, readFile(t, filepath.Join(root, "skills", "venom-pluries", "release.env")), "SKILL_VERSION=1.3.6")
	require.Contains(t, skillText(t, "SKILL.md"), "| Skill version | 1.3.6 |")
	for _, f := range []string{"references/ci-github.md", "references/ci-gitlab.md", "references/ci-azure.md"} {
		require.LessOrEqual(t, strings.Count(skillText(t, f), "\n")+1, 70, f)
	}
}
