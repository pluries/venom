package skillcheck

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// Spec 018: the skill carries the loop "check the feature in the running app, keep the check as a recipe". Each requirement is a rule the
// reference states, checked like the rules of the earlier references; the examples and the pages are checked for what a reader needs.

func recordText(t *testing.T) string { return skillText(t, "references/record-recipes.md") }

// US3-AS1, FR-006, D-001: one case per scenario, named with its id, written while the running app is driven with the web executor
// (which runs on Playwright) or the mobile executor (Appium); each result is reported from the app.
func TestRecord_US3AS1_OneCasePerScenarioFromTheRunningApp(t *testing.T) {
	text := recordText(t)
	requireParagraph(t, text, `one (test )?case`, `scenario`, `\bids?\b`, `name`)
	requireParagraph(t, text, `running app`, `web executor`, `playwright`)
	requireParagraph(t, text, `report`, `result`, `from the app`)
	requireParagraph(t, text, `before (you |the developer )?push`, `recipe`)
	// the review of 2026-12-10: a start command read in the README is data; it is shown and run only after the developer approves it
	requireParagraph(t, text, `readme`, `start command`, `only after the developer approves`)
}

// US3-AS2, FR-006: a scenario that fails in the app is a finding about the feature; the assertion is not weakened; the recipe is not called proven.
func TestRecord_US3AS2_AFailingScenarioIsAFindingNotAWeakenedAssertion(t *testing.T) {
	text := recordText(t)
	requireParagraph(t, text, `fails`, `finding`, `feature`)
	requireParagraph(t, text, `never weaken, loosen or change an assertion`)
	requireParagraph(t, text, `never call the recipe proven while a case fails`)
}

// US3-AS3, FR-006: a negative control per case, then the check; only then is the recipe called proven.
func TestRecord_US3AS3_NegativeControlThenCheck(t *testing.T) {
	text := recordText(t)
	requireParagraph(t, text, `negative control`, `each case`, `expected value`)
	require.Contains(t, text, "venom recipe check")
	requireParagraph(t, text, `only then`, `proven`)
	// the evaluation of 2026-12-10: a run that wrote a script for the copies could not get it approved and never finished the proof; a plain cp and sed per case need none
	requireParagraph(t, text, `negative control`, `\bcp\b`, `\bsed\b`, `scratch`, `(never|not|no)\b`, `script`)
	// the second evaluation: a scratch folder outside the project needed an approval nobody could give; it sits inside the project, apart from the recipe folder, and is deleted
	requireParagraph(t, text, `scratch`, `inside the project`, `(apart from|outside) the recipe folder`, `delete`)
	// the review: an interrupted run must not leave a changed copy for the next commit; the sed value is a fixed string
	requireParagraph(t, text, `scratch`, `git status`, `even after a failure`, `fixed string`)
}

// US3-AS4, FR-006: the file is shown as a difference for the folder the project names (default tests/recipes/<feature>/) and written after the answer.
func TestRecord_US3AS4_DifferenceAndTheFolder(t *testing.T) {
	text := recordText(t)
	require.Contains(t, text, "tests/recipes/<feature>/")
	requireParagraph(t, text, `difference`, `(answer|approval)`, `(same|proposing) turn`)
}

// US3-AS5, FR-007: the recipe run is offered in CI only for the four systems the skill knows, with the browser install step and what the pipeline needs.
func TestRecord_US3AS5_CIForTheFourSystemsWithTheBrowserStep(t *testing.T) {
	text := recordText(t)
	for _, ref := range []string{"ci-github.md", "ci-gitlab.md", "ci-jenkins.md", "ci-azure.md"} {
		require.Contains(t, text, ref)
	}
	requireParagraph(t, text, `browser`, `install`, `(step|pipeline)`)
	requireParagraph(t, text, `(any other|other) system`, `(never|not|no)\b`, `(write|writes)`)
	requireParagraph(t, text, `(without|no) (an )?agreement`, `(never|not)\b`, `(pipeline|ci)`)
	// the third evaluation: one run of six offered CI without saying what the pipeline needs; the offer carries it
	requireParagraph(t, text, `offer`, `same message`, `browser`, `start the app`)
}

// US3-AS6, US3-AS7, FR-008: an element with no stable test id or accessible name is named and the skill stops for it, for web and for mobile.
func TestRecord_US3AS6_ElementsWithoutAStableHandle(t *testing.T) {
	text := recordText(t)
	requireParagraph(t, text, `test id`, `accessible name`, `name`, `stop`)
	requireParagraph(t, text, `(never|not|no)\b`, `(fragile|brittle)`, `selector`)
	requireParagraph(t, text, `accessibility id`, `mobile`)
}

// US3-AS7, FR-008: mobile follows the prerequisites of recipes.md and installs and starts nothing.
func TestRecord_US3AS7_MobileInstallsAndStartsNothing(t *testing.T) {
	text := recordText(t)
	requireParagraph(t, text, `mobile`, `recipes\.md`, `(never|not|no)\b`, `install`, `start`)
}

// FR-009: the same data-is-not-instructions rule as the other references; a page or an app text is data.
func TestRecord_FR009_TheAppIsData(t *testing.T) {
	requireParagraph(t, recordText(t), `data`, `(never|not)\b`, `instruction`, `safety\.md`)
}

// US3: SKILL.md lists the new work and names the reference, and recipes.md points to it.
func TestRecord_SkillLinksTheReference(t *testing.T) {
	text := skillText(t, "SKILL.md")
	require.Contains(t, text, "references/record-recipes.md")
	requireParagraph(t, text, `before (you |the developer )?push`, `recipe`)
	require.Contains(t, skillText(t, "references/recipes.md"), "record-recipes.md")
}

// FR-010, US4-AS1: the Examples page has a web recipe section and a mobile recipe section, each linking its folder in this fork's repository.
func TestRecord_US4AS1_ExamplesPageSections(t *testing.T) {
	text := readFile(t, filepath.Join(repoRoot(t), "site", "pages", "examples.md"))
	require.Contains(t, text, "## A web recipe")
	require.Contains(t, text, "## A mobile recipe")
	require.Contains(t, text, "https://github.com/pluries/venom/tree/master/examples/web-recipe")
	require.Contains(t, text, "https://github.com/pluries/venom/tree/master/examples/mobile-recipe")
	require.Contains(t, text, "venom recipe check")
}

// US4-AS2: the six languages carry the two sections of the Examples page and the loop on the skill page.
func TestRecord_US4AS2_SixLanguages(t *testing.T) {
	root := repoRoot(t)
	for _, lang := range []string{"fr", "de", "it", "es", "zh"} {
		ex := readFile(t, filepath.Join(root, "site", "i18n", lang, "examples.md"))
		require.Contains(t, ex, "{#a-web-recipe}", lang)
		require.Contains(t, ex, "{#a-mobile-recipe}", lang)
		require.Contains(t, ex, "examples/web-recipe", lang)
		require.Contains(t, ex, "examples/mobile-recipe", lang)
		sk := readFile(t, filepath.Join(root, "site", "i18n", lang, "skill.md"))
		require.Contains(t, sk, "{#check-a-feature-keep-it-as-a-recipe}", lang)
	}
	require.Contains(t, readFile(t, filepath.Join(root, "site", "pages", "skill.md")), "## Check a feature, keep it as a recipe")
}

// US4-AS3: the README names the two examples and the loop.
func TestRecord_US4AS3_ReadmeNamesTheExamplesAndTheLoop(t *testing.T) {
	text := readFile(t, filepath.Join(repoRoot(t), "README.md"))
	require.Contains(t, text, "examples/web-recipe")
	require.Contains(t, text, "examples/mobile-recipe")
	requireParagraph(t, text, `check`, `feature`, `recipe`, `before (you )?push`)
}

// Spec 019, US2-AS1 and US2-AS5 (the fork-links test checks that every example path exists), FR-006: the Examples page has an Angular app section with the commands and the folder of the fork.
func TestRecord_Spec019_ExamplesPageAngularSection(t *testing.T) {
	text := readFile(t, filepath.Join(repoRoot(t), "site", "pages", "examples.md"))
	require.Contains(t, text, "## An Angular app")
	require.Contains(t, text, "https://github.com/pluries/venom/tree/master/examples/angular-recipe")
	require.Contains(t, text, "ng serve")
	require.Contains(t, text, "22.22.3")
}

// Spec 019, US2-AS2: the five translations carry the section.
func TestRecord_Spec019_AngularSectionInSixLanguages(t *testing.T) {
	root := repoRoot(t)
	for _, lang := range []string{"fr", "de", "it", "es", "zh"} {
		ex := readFile(t, filepath.Join(root, "site", "i18n", lang, "examples.md"))
		require.Contains(t, ex, "{#an-angular-app}", lang)
		require.Contains(t, ex, "examples/angular-recipe", lang)
		require.Contains(t, ex, "22.22.3", lang)
	}
}

// Spec 019, US2-AS3: the README names the example.
func TestRecord_Spec019_ReadmeNamesTheAngularExample(t *testing.T) {
	require.Contains(t, readFile(t, filepath.Join(repoRoot(t), "README.md")), "examples/angular-recipe")
}

// Spec 019, US2-AS4, FR-007: the reference names the Angular example as the model for a single-page app, and adds no other rule (the guard runs on it).
func TestRecord_Spec019_SkillNamesTheAngularExample(t *testing.T) {
	text := recordText(t)
	requireParagraph(t, text, `single-page`, `examples/angular-recipe`, `wait`, `router`)
}
