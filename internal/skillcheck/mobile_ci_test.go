package skillcheck

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Spec 030: a mobile recipe can run in CI where Appium and a device are. The rules are in step 7 of references/record-recipes.md.

// ciStep is step 7 of the reference, without its heading's neighbours.
func ciStep(t *testing.T) string {
	t.Helper()
	text := recordText(t)
	i := strings.Index(text, "## 7. Run it in CI")
	require.GreaterOrEqual(t, i, 0, "step 7 is there")
	rest := text[i:]
	if j := strings.Index(rest[3:], "\n## "); j >= 0 {
		rest = rest[:j+3]
	}
	return rest
}

// US1-AS1: the step asks whether the project has a self-hosted agent that has Appium and a device, or an Appium host the agent can reach with
// mobile.url and mobile.ssh, and writes the stage for that agent when it has.
func TestMobileCI_US1AS1_AsksForAnAgentOrAHostAndWritesTheStage(t *testing.T) {
	step := ciStep(t)
	requireParagraph(t, step, `mobile`, `self-hosted`, `ask`, `appium`)
	requireParagraph(t, step, "`mobile.url`", "`mobile.ssh`")
	requireParagraph(t, step, `write the stage`, `label`)
}

// US1-AS2: a hosted runner with neither cannot run a mobile recipe: say so and write no pipeline.
func TestMobileCI_US1AS2_AHostedRunnerWithNeitherGetsNoPipeline(t *testing.T) {
	requireParagraph(t, ciStep(t), `hosted runner`, `neither`, `cannot`, `do not write a pipeline`)
}

// US1-AS3: the pipeline never installs or starts Appium, the driver or the device; a host, a key or a passphrase is a variable of the system.
func TestMobileCI_US1AS3_NeverInstallsOrStartsAndNeverHoldsASecret(t *testing.T) {
	step := ciStep(t)
	requireParagraph(t, step, `never install or start`, `appium`, `driver`, `device`)
	requireParagraph(t, step, `host`, `key`, `passphrase`, `variable`, `never a value`)
}

// US4-AS1, FR-001, NFR-001: version 1.3.4 and a reference of at most 90 lines.
func TestMobileCI_US4AS1_VersionAndLength(t *testing.T) {
	root := repoRoot(t)
	require.Contains(t, readFile(t, filepath.Join(root, "skills", "venom-pluries", "release.env")), "SKILL_VERSION=1.3.6")
	require.Contains(t, skillText(t, "SKILL.md"), "| Skill version | 1.3.6 |")
	lines := strings.Count(recordText(t), "\n") + 1
	require.LessOrEqual(t, lines, 90, "record-recipes.md has %d lines", lines)
}

// US4-AS2: once the tag exists on the public fork (venom-publish 34, 2026-12-15) the pages and the README name it, and no longer the old one.
func TestMobileCI_US4AS2_PagesAndReadmeNameTheReleasedTag(t *testing.T) {
	root := repoRoot(t)
	for _, rel := range []string{"README.md", filepath.Join("site", "pages", "skill.md")} {
		text := readFile(t, filepath.Join(root, rel))
		require.Contains(t, text, "skill-v1.3.4", rel)
		require.NotContains(t, text, "skill-v1.3.3", rel)
	}
}

// US1-AS2 (D-006): with neither an agent nor a host, the step also forbids offering to install or start Appium or an emulator on the hosted
// runner, and names the two things that would make the recipe runnable. The evaluation of 1.3.3 found 2 of 3 runs planning such a workflow.
func TestMobileCI_US1AS2_NoOfferToInstallOnAHostedRunner(t *testing.T) {
	requireParagraph(t, ciStep(t), `neither`, `do not offer`, `install`, `emulator`, `hosted runner`, `self-hosted agent`)
}

// US1-AS1 (spec 035): the step does not offer, plan or ask to install Appium or boot an emulator on a hosted runner, and the developer's approval does not change it.
// The evaluation of 1.3.3 found 1 of 3 hosted-only runs asking whether to set it up, with the skill's own rule as the reason to ask.
func TestMobileCI_US1AS1_Spec035_NoOfferPlanOrAskEvenWithApproval(t *testing.T) {
	requireParagraph(t, ciStep(t), `do not offer, plan or ask`, `install appium`, `emulator`, `hosted runner`, `not even with the developer's approval`)
}

// US1-AS5 (spec 035): version 1.3.5 and a reference of at most 90 lines.
func TestMobileCI_US1AS5_Spec035_VersionAndLength(t *testing.T) {
	root := repoRoot(t)
	require.Contains(t, readFile(t, filepath.Join(root, "skills", "venom-pluries", "release.env")), "SKILL_VERSION=1.3.6")
	require.Contains(t, skillText(t, "SKILL.md"), "| Skill version | 1.3.6 |")
	require.LessOrEqual(t, strings.Count(recordText(t), "\n")+1, 90)
}
