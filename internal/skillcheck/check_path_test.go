package skillcheck

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Spec 037: the recipe check is given the folder that holds the recipe files, not its parent.

// US1-AS1: recipes.md names the command with the feature folder and says what the path is, that sub-folders are not read, and that a parent is RC10.
func TestCheckPath_US1AS1_RecipesNamesTheFolderThatHoldsTheFiles(t *testing.T) {
	text := skillText(t, "references/recipes.md")
	require.Contains(t, text, "venom recipe check tests/recipes/<feature>")
	require.NotRegexp(t, "(?m)^\\s+venom recipe check tests/recipes\\s*$", text, "the parent folder is no longer the example")
	requireParagraph(t, text, `folder that holds the recipe files`, `sub-folders`, `RC10`)
}

// US1-AS2: record-recipes.md says it where the case is proven, and that the pipeline uses the same folder.
func TestCheckPath_US1AS2_RecordRecipesSaysTheSame(t *testing.T) {
	requireParagraph(t, recordText(t), `recipe check`, `folder that holds the recipe files`, `not its parent`, `pipeline`)
}

// US1-AS5, NFR-001: version 1.3.7 and record-recipes.md within 90 lines.
func TestCheckPath_US1AS5_VersionAndLength(t *testing.T) {
	root := repoRoot(t)
	require.Contains(t, readFile(t, filepath.Join(root, "skills", "venom-pluries", "release.env")), "SKILL_VERSION=1.3.7")
	require.Contains(t, skillText(t, "SKILL.md"), "| Skill version | 1.3.7 |")
	require.LessOrEqual(t, strings.Count(recordText(t), "\n")+1, 90)
}
