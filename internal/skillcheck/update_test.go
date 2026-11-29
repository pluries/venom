package skillcheck

import (
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

// #3944 (skill 1.0.1): update.md carries the install command proven against the public fork at a tag (docs/release/skill-1.0.0/npx-skills-add-proof.md),
// shown for approval, with the tool's telemetry off, and never without a tag; the old sentence that sent the skill to the tool's documentation is gone.
func TestUpdate_InstallCommandIsTheProvenOne(t *testing.T) {
	text := skillText(t, "references/update.md")
	// skill 1.1.1: in the tool, `owner/repo@name` names a skill, not a ref, so `@<tag>` installed the tip of the branch (the 1.1.0 install proof
	// recorded the commit of master, not of the tag); the ref is written `owner/repo#<tag>` and the lock file then records it
	requireParagraph(t, text, `npx skills add pluries/venom#<tag> --skill venom-pluries`, `DISABLE_TELEMETRY=1`)
	require.NotContains(t, text, "pluries/venom@")
	requireParagraph(t, text, `skills-lock.json`, `ref`, `commit`, `tag`)
	requireParagraph(t, text, `this command`, `approval`, `anonymous usage data`)
	requireParagraph(t, text, `never run it without a tag`)
	require.NotRegexp(t, regexp.MustCompile(`(?i)check its documentation`), text)
}

// Skill 1.1.1: the public pages that give the install command write the ref with `#`, as the skill does; the `@` form does not pin a tag.
func TestUpdate_PublicPagesInstallWithTheHashRef(t *testing.T) {
	root := repoRoot(t)
	pages := []string{"README.md", "site/pages/skill.md", "site/i18n/fr/skill.md", "site/i18n/de/skill.md", "site/i18n/it/skill.md", "site/i18n/es/skill.md", "site/i18n/zh/skill.md"}
	for _, page := range pages {
		text := readFile(t, filepath.Join(root, filepath.FromSlash(page)))
		require.Regexp(t, `npx skills add pluries/venom#skill-v[0-9]+\.[0-9]+\.[0-9]+ --skill venom-pluries`, text, page)
		require.NotContains(t, text, "pluries/venom@", page)
	}
}
