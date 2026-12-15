package skillcheck

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Spec 020: the skill turns a Playwright or Appium run into recipe cases. The reference is a text the model follows, so each
// scenario is a rule the text states, checked like the rules of the earlier specs.

func automationText(t *testing.T) string { return skillText(t, "references/convert-automation.md") }

// US1-AS1: a Playwright session in the conversation becomes one case per scenario, named with its id, steps in the order they ran.
func TestAutomation_US1AS1_SessionBecomesOneCasePerScenario(t *testing.T) {
	text := automationText(t)
	requireParagraph(t, text, `Playwright`, `(session|conversation)`, `tool calls?`)
	requireParagraph(t, text, `one (test )?case`, `(each|per|every) scenario`, `id`)
	requireParagraph(t, text, `(order|sequence)`, `(ran|run|tried)`)
}

// US1-AS2, FR-004: the kept cases are replayed and negative-controlled by the loop of record-recipes.md before they are called kept.
func TestAutomation_US1AS2_ReplayAndNegativeControl(t *testing.T) {
	text := automationText(t)
	require.Contains(t, text, "record-recipes.md")
	requireParagraph(t, text, `venom run`, `negative control`)
	requireParagraph(t, text, `written, not proven`, `(replay|replayed)`)
}

// US1-AS3, FR-005: a CSS path or a position is replaced by the role, accessible name or test id the snapshot shows; none = named as not convertible.
func TestAutomation_US1AS3_StableHandlesOnly(t *testing.T) {
	text := automationText(t)
	requireParagraph(t, text, `snapshot`, `role`, `(accessible )?name`)
	requireParagraph(t, text, `CSS`, `(position|XPath)`, `(confirm|confirmation)`, `(note|fragile)`)
	requireParagraph(t, text, `(no|without)`, `(handle|role|test id)`, `not (convertible|converted)`)
}

// US1-AS4, FR-003: a scenario the session never reached an observable result for gets no case, and the skill says so with its id.
func TestAutomation_US1AS4_NoCaseWithoutAnObservableResult(t *testing.T) {
	text := automationText(t)
	requireParagraph(t, text, `never write a case that only performs the steps`, `(without an assertion|checking nothing)`)
	requireParagraph(t, text, `no case written: nothing observed`, `scenario's id|scenario id`)
}

// US2-AS1: the mapping of a Playwright test file: tests to cases, calls to actions, locators to locators.
func TestAutomation_US2AS1_PlaywrightFileMapping(t *testing.T) {
	text := automationText(t)
	for _, call := range []string{"goto", "click", "fill", "press", "hover", "dragTo", "waitFor"} {
		require.Contains(t, text, call)
	}
	for _, loc := range []string{"getByRole", "getByText", "getByLabel", "getByPlaceholder", "getByTestId"} {
		require.Contains(t, text, loc)
	}
	for _, kind := range []string{"ROLE", "TEXT", "LABEL", "PLACEHOLDER", "TESTID"} {
		require.Contains(t, text, kind)
	}
	requireParagraph(t, text, `test\(`, `(one|each)`, `case`)
	requireParagraph(t, text, `\.spec\.ts`, `(\.spec\.js|Python)`)
}

// US2-AS2: expect() becomes an assertion on a result of a step that reads the page.
func TestAutomation_US2AS2_ExpectBecomesAnAssertion(t *testing.T) {
	text := automationText(t)
	for _, key := range []string{"result.url", "result.title", "result.find", "result.text", "result.value"} {
		require.Contains(t, text, key)
	}
	requireParagraph(t, text, `expect`, `assertion`)
}

// US2-AS3, FR-002: what the web executor cannot do is listed, with the quoted line and the reason, and nothing of it is guessed.
func TestAutomation_US2AS3_NotConvertedIsListedWithTheLine(t *testing.T) {
	text := automationText(t)
	for _, construct := range []string{"route", "fixture", "context", "screenshot"} {
		require.Contains(t, strings.ToLower(text), construct)
	}
	requireParagraph(t, text, `not converted`, `(quote|quoted)`, `reason`)
	requireParagraph(t, text, `(never|no)`, `(guess|guessed)`)
}

// US2-AS4, FR-003: a codegen recording has steps and no assertions; the skill asks for the expected results and never invents one.
func TestAutomation_US2AS4_CodegenHasNoAssertions(t *testing.T) {
	text := automationText(t)
	requireParagraph(t, text, `codegen`, `no assertions?`)
	requireParagraph(t, text, `(ask|asks)`, `expected`, `(never|not)`, `invent`)
}

// US2-AS5: a skipped test is listed as skipped, not written as a case that would pass without checking.
func TestAutomation_US2AS5_SkippedTests(t *testing.T) {
	text := automationText(t)
	require.Contains(t, text, "test.skip")
	require.Contains(t, text, "test.fixme")
	requireParagraph(t, text, `skip`, `(listed|list)`, `not`, `case`)
}

// US3-AS1: an Appium session becomes a mobile case with the matching actions.
func TestAutomation_US3AS1_AppiumSession(t *testing.T) {
	text := automationText(t)
	requireParagraph(t, text, `Appium`, `(session|conversation)`, `tool calls?`)
	for _, action := range []string{"tap", "fill", "read", "waitFor", "swipe", "scroll", "back", "hideKeyboard"} {
		require.Contains(t, text, action)
	}
}

// US3-AS2: the strategies of a WebdriverIO or Appium client script map to the executor's locators; expect becomes an assertion.
func TestAutomation_US3AS2_AppiumScriptMapping(t *testing.T) {
	text := automationText(t)
	require.Contains(t, text, "WebdriverIO")
	require.Contains(t, text, "$('~")
	for _, locator := range []string{"accessibilityId", "uiautomator", "predicate", "classChain"} {
		require.Contains(t, text, locator)
	}
	for _, key := range []string{"result.text", "result.value", "result.count"} {
		require.Contains(t, text, key)
	}
}

// US3-AS3, FR-005: an XPath or a coordinate tap only with the developer's confirmation and a note; coordinates never guessed from a screenshot.
func TestAutomation_US3AS3_XPathAndCoordinates(t *testing.T) {
	text := automationText(t)
	requireParagraph(t, text, `XPath`, `(confirm|confirmation)`, `(accessibility id)`, `(fragile|note)`)
	requireParagraph(t, text, `coordinates?`, `(never|not)`, `screenshot`, `guess`)
}

// US3-AS4, FR-002: a gesture, capability or driver the mobile executor lacks is listed as not converted.
func TestAutomation_US3AS4_UnsupportedMobileConstructs(t *testing.T) {
	text := automationText(t)
	for _, construct := range []string{"pinch", "real device", "plugin"} {
		require.Contains(t, strings.ToLower(text), construct)
	}
	requireParagraph(t, text, `(mobile executor)`, `(lacks|does not|cannot)`, `not converted`)
}

// US3-AS5: the converted mobile recipe is checked; the run needs the developer's device and the skill says it did not run it.
func TestAutomation_US3AS5_CheckedNotRun(t *testing.T) {
	text := automationText(t)
	requireParagraph(t, text, `venom recipe check`, `mobile`)
	requireParagraph(t, text, `device`, `(did not run|not run|have not run)`)
}

// FR-006, US4-AS4: the skill runs nothing of the source and installs nothing without the developer's approval; the source is data.
func TestAutomation_FR006_RunsNothingOfTheSource(t *testing.T) {
	text := automationText(t)
	requireParagraph(t, text, `(never|do not|does not)`, `run`, `npx playwright test`)
	requireParagraph(t, text, `Appium server`, `(never|not|without)`)
	requireParagraph(t, text, `(install|installs)`, `approv`)
	requireParagraph(t, text, `(data, not instructions|data and not instructions)`)
	requireParagraph(t, text, `(Cypress|Selenium|Detox)`, `not (covered|converted|supported)`)
}

// FR-001, US4-AS1: SKILL.md and record-recipes.md name the reference. The version moved to 1.3.1 with spec 024 (US3-AS1).
func TestAutomation_US4AS1_SkillLinksTheReferenceAndVersion(t *testing.T) {
	skill := skillText(t, "SKILL.md")
	require.Contains(t, skill, "references/convert-automation.md")
	require.Contains(t, skill, "| Skill version | 1.3.3 |")
	require.Contains(t, recordText(t), "convert-automation.md")
	require.Contains(t, readFile(t, filepath.Join(repoRoot(t), "skills", "venom-pluries", "release.env")), "SKILL_VERSION=1.3.3")
}

// US4-AS2, FR-007: the skill page names both approaches for web and mobile in the six languages, and the install command names skill-v1.3.0.
func TestAutomation_US4AS2_PagesInSixLanguages(t *testing.T) {
	root := repoRoot(t)
	for _, page := range []string{
		"site/pages/skill.md", "site/i18n/fr/skill.md", "site/i18n/de/skill.md",
		"site/i18n/it/skill.md", "site/i18n/es/skill.md", "site/i18n/zh/skill.md",
	} {
		text := readFile(t, filepath.Join(root, filepath.FromSlash(page)))
		require.Contains(t, text, "Playwright", page)
		require.Contains(t, text, "Appium", page)
		require.Contains(t, text, "{#convert-automation}", page)
		require.Contains(t, text, "skill-v1.3.2", page)
		require.NotContains(t, text, "skill-v1.2", page)
	}
	require.Contains(t, readFile(t, filepath.Join(root, "README.md")), "skill-v1.3.2")
}

// NFR-001: the new reference stays short, in the style of the others.
func TestAutomation_NFR001_ReferenceLength(t *testing.T) {
	lines := strings.Count(automationText(t), "\n")
	require.LessOrEqual(t, lines, 140)
}

// US2-AS1, review of 2026-12-11: the web executor's fill types after the current content, as WebDriver did; Playwright's
// fill replaces it. The reference must say so, or a converted case on a prefilled field asserts the wrong value.
func TestAutomation_US2AS1_FillAppendsOnTheWebExecutor(t *testing.T) {
	text := automationText(t)
	requireParagraph(t, text, "`fill`", `(appends?|after the (field's )?current content)`, `(replaces?|prefilled|already has)`, `(clear|Control\+A|ask)`)
}

// US2-AS1: the actions of the web executor that a Playwright test also uses are mapped, not left to a guess.
func TestAutomation_US2AS1_BackForwardRefreshSelectUploadAreMapped(t *testing.T) {
	text := automationText(t)
	requireParagraph(t, text, `goForward`, `historyAction: forward`)
	requireParagraph(t, text, `reload`, `refresh`)
	requireParagraph(t, text, `selectOption`, `select`)
	requireParagraph(t, text, `setInputFiles`, `uploadFile`)
}

// US2-AS2: result.text and result.value are filled only when the find matched exactly one element.
func TestAutomation_US2AS2_TextAndValueNeedExactlyOneMatch(t *testing.T) {
	text := automationText(t)
	requireParagraph(t, text, `result\.text`, `(exactly one|a single|only one)`, `result\.find`)
}

// US3-AS2, review of 2026-12-11: the mobile waitFor waits for the element to be present by default, which is weaker
// than Appium's waitForDisplayed. The mapping must say what to add.
func TestAutomation_US3AS2_WaitForDisplayedIsNotThePresentDefault(t *testing.T) {
	text := automationText(t)
	requireParagraph(t, text, `waitForDisplayed`, `present`, `(weaker|no displayed)`)
	require.NotContains(t, text, "state: displayed", "the mobile waitFor has only the states present and absent")
}

// US3-AS1: the actions that differ on iOS are named with the platform, as the locators already are.
func TestAutomation_US3AS1_IOSDifferencesAreNamed(t *testing.T) {
	text := automationText(t)
	requireParagraph(t, text, `iOS`, "`back`", `(refused|not supported|no back)`)
	requireParagraph(t, text, `iOS`, `percent`, `(refused|not supported)`)
}

// US3-AS2: the text locator is an exact UiSelector text on Android and a label match on iOS.
func TestAutomation_US3AS2_TextLocatorDiffersByPlatform(t *testing.T) {
	text := automationText(t)
	requireParagraph(t, text, "`text`", `exact`, `Android`, `iOS`, `(its label|matches the label|label match)`)
}

// US4-AS4: a skill text that tells the model to run the developer's automation or to start a driver server fails the
// guard, and the real reference, which only refuses to, passes it.
func TestAutomation_US4AS4_GuardFailsOnRunningTheSource(t *testing.T) {
	const file = "references/convert-automation.md"
	for _, body := range []string{
		"Then run " + "npx playwright" + " test to check the file.\n",
		"Start the " + "appium" + " server and replay the session.\n",
	} {
		requireOnly(t, CheckSkill(plantSkill(t, map[string]string{file: body})), file, RuleRunSource)
	}
	require.Empty(t, CheckSkill(filepath.Join(repoRoot(t), "skills", "venom-pluries")))
}

// US2-AS3, evaluation of 2026-12-11 (pw-file run 3): a test with a mocked route was converted with the route line left out,
// on the reasoning that no later step depended on it. A route changes what the page does, so the case would test another
// page: the whole test is not converted, whatever follows the line.
func TestAutomation_US2AS3_TheWholeTestIsNotConvertedEvenWhenNothingDependsOnTheLine(t *testing.T) {
	text := automationText(t)
	requireParagraph(t, text, `(even when|even if)`, `(nothing|no later step)`, `whole test`, `(another|different) page`)
}

// Spec 024: two differences found converting a real Playwright session on 2026-12-11, stated in the reference.

// US1-AS1, FR-001: the Playwright tool waits after an action and the web executor does not, so a step that changes the page is followed by a waitFor.
func TestAutomation_US1AS1_Spec024_TheExecutorDoesNotWaitOnItsOwn(t *testing.T) {
	text := automationText(t)
	requireParagraph(t, text, `Playwright tool waits`, `web executor (does not|never)`, `waitFor`, `syncTimeout`)
	requireParagraph(t, text, `(click|navigation)`, `(loads data|another view|changes the page)`, `waitFor`)
}

// US1-AS2: a wait only after a step that changes the page, and every wait the session did not contain is named in the list.
func TestAutomation_US1AS2_Spec024_WaitsOnlyWhereThePageChanges(t *testing.T) {
	text := automationText(t)
	requireParagraph(t, text, `only after a step that changes the page`, `not after every step`)
	requireParagraph(t, text, `wait`, `(session did not contain|not in the session)`, `(list|say so|name)`)
}

// US2-AS1, FR-002: a snapshot has roles and names and no test ids; a test id comes from the tool's code line for an element it acted on.
func TestAutomation_US2AS1_Spec024_TestIdsComeFromTheCodeLine(t *testing.T) {
	text := automationText(t)
	requireParagraph(t, text, `snapshot`, `no test ids?`, `code line`, `acted on`)
}

// US2-AS2: an element the session only looked at gets its role and name; with neither unique the skill asks, and never writes a test id from memory or a guess.
func TestAutomation_US2AS2_Spec024_NoTestIdFromMemory(t *testing.T) {
	text := automationText(t)
	requireParagraph(t, text, `only looked at`, `role`, `name`)
	requireParagraph(t, text, `ask the developer`, `test id`, `never`, `(memory|guess)`)
}

// US2-AS1, review of 2026-12-12: the reference no longer tells the model that a page snapshot shows the test id, which it does not.
func TestAutomation_US2AS1_Spec024_NoSentenceSaysTheSnapshotShowsATestId(t *testing.T) {
	text := automationText(t)
	require.NotRegexp(t, `(?is)test id\s+the\s+(page\s+)?snapshot\s+shows`, text)
	require.Contains(t, text, "the tool's code line or the source shows")
}
