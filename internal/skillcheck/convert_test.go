package skillcheck

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// Spec 017: the skill reads suites for any executor and converts acceptance criteria and Gherkin. The three new references
// are texts the model follows, so each requirement is a rule the text states, checked like the rules of the first spec.

func readSuitesText(t *testing.T) string { return skillText(t, "references/read-suites.md") }
func criteriaText(t *testing.T) string   { return skillText(t, "references/convert-criteria.md") }
func gherkinText(t *testing.T) string    { return skillText(t, "references/convert-gherkin.md") }

// US1-AS1, FR-001: before it explains, writes or changes a step, the skill reads the documentation of the step's executor at the
// pinned version, and says which source it read.
func TestConvert_US1AS1_ReadsExecutorDocumentation(t *testing.T) {
	text := readSuitesText(t)
	requireParagraph(t, text, `documentation`, `executor`, `pinned`, `(before|first)`)
	requireParagraph(t, text, `(say|name|tell)s?\b`, `(source|which (page|file))`)
	require.Contains(t, text, "executors/")
	// the run of 2026-11-29 that tried `gh api` and was refused read nothing: the skill names the command that reads a page
	require.Contains(t, text, "curl -fsSL https://raw.githubusercontent.com/pluries/venom/")
	requireParagraph(t, text, `\.venom-version`, `release\.env`, `(no|without|has no)`)
	// review of 2026-11-29: the tag comes from a project file and the name from a suite step, so both are checked before the command is shown
	require.Contains(t, text, "^v[0-9]+")
	require.Contains(t, text, "^[a-z0-9_]+$")
	requireParagraph(t, text, `tag`, `name`, `(does not match|anything else|otherwise)`, `stop`)
	require.Contains(t, text, "https://venom.pluries.dev/<name>.html")
}

// US1-AS2: an added case uses the keys the executor documents, is shown as a difference and written after approval; a step that
// changes data or runs a command is named first (review of 2026-11-29: FR-008 says "writes or converts").
func TestConvert_US1AS2_DifferenceAndApproval(t *testing.T) {
	text := readSuitesText(t)
	requireParagraph(t, text, `difference`, `approval`, `(keys|key)`)
	requireParagraph(t, text, `difference`, `(changes|change) data`, `(runs|run) a command`, `(same|proposing) turn`)
}

// US4-AS2, FR-008: the conversions say the same of a step that changes data or runs a command: it is named, with its command, and written
// only after the answer, in a later turn. A Gherkin When that writes is not a read-only first suite.
func TestConvert_US4AS2_ConversionsNameSideEffectSteps(t *testing.T) {
	for name, text := range map[string]string{"criteria": criteriaText(t), "gherkin": gherkinText(t)} {
		t.Run(name, func(t *testing.T) {
			requireParagraph(t, text, `(changes|change) data`, `(runs|run) a command`, `approval`, `(same|proposing) turn`, `read-suites\.md`)
		})
	}
}

// US1-AS3, FR-002: an executor the pinned version lacks is said to be missing, with the version that has it, and nothing is written for it.
func TestConvert_US1AS3_MissingExecutor(t *testing.T) {
	text := readSuitesText(t)
	requireParagraph(t, text, `(lacks|does not (have|exist)|missing)`, `which version`)
	requireParagraph(t, text, `(never|not|no)\b`, `(write|writes|writing)`, `(missing|lacks|does not (have|exist))`)
}

// US2-AS1, US2-AS2, FR-003: one case per criterion, named with the criterion's id, or AC-n in the order given; each case holds an
// assertion on a value read from the service.
func TestConvert_US2AS1_IdsAndAssertions(t *testing.T) {
	text := criteriaText(t)
	requireParagraph(t, text, `one test case`, `criterion`)
	requireParagraph(t, text, `name`, `\bids?\b`, `start`)
	require.Contains(t, text, "AC-1")
	requireParagraph(t, text, `(without|no) (an )?\bid\b`, `AC-`, `order`)
	requireParagraph(t, text, `assertion`, `value`, `(read|reads)`, `service`)
}

// US2-AS3, US3-AS4, FR-004: no assertion is guessed; what cannot be converted is listed with the reason and gets no case.
func TestConvert_US2AS3_NoGuessedAssertion(t *testing.T) {
	for name, text := range map[string]string{"criteria": criteriaText(t), "gherkin": gherkinText(t)} {
		t.Run(name, func(t *testing.T) {
			requireParagraph(t, text, `(never|not|no)\b`, `(guess|invent)`, `assertion`)
			requireParagraph(t, text, `not converted`, `reason`)
		})
	}
}

// US2-AS4, FR-009: the developer gets the list of cases and of what was not converted. `venom recipe check --coverage` is offered for a
// web or mobile suite whose criteria sit in a spec folder; for an http or other suite it proves nothing (RC05, every id not proven), the
// skill says so and does not show that output as a verdict (the runs of 2026-11-29 on the criteria-spec sample).
func TestConvert_US2AS4_CoverageOnlyForWebAndMobile(t *testing.T) {
	text := criteriaText(t)
	require.Contains(t, text, "venom recipe check")
	require.Contains(t, text, "--coverage")
	requireParagraph(t, text, `list`, `not converted`, `written`)
	requireParagraph(t, text, `venom recipe check`, `web`, `mobile`)
	requireParagraph(t, text, `(http|grpc)`, `RC05`, `not proven`)
	requireParagraph(t, text, `(not|never)\b`, `(proof|verdict)`, `list`)
}

// US3-AS1 to AS3, FR-005: Feature to one suite; Background repeated at the start of each case; Scenario to one case; Outline to one
// case per Examples row with the row's values as variables; Given setup, When action, Then assertions.
func TestConvert_US3AS1_FeatureMapping(t *testing.T) {
	text := gherkinText(t)
	requireParagraph(t, text, `background`, `(repeat|repeated|each)`, `(not|never)\b`, `(merge|merged|once)`)
	requireParagraph(t, text, `scenario outline`, `examples`, `one (test )?case`, `row`)
	requireParagraph(t, text, `given`, `setup`, `when`, `action`, `then`, `assertion`)
	requireParagraph(t, text, `tag`, `\bids?\b`)
	// review of 2026-11-29: a Background step that is only a precondition and one that venom can run follow different rules
	requireParagraph(t, text, `background`, `precondition`, `variable`, `once`, `repeated`)
}

// US3-AS5, FR-007: a credential in a criterion, a feature file or an Examples table is never written to a file: it becomes a
// variable declared under secrets, and an address outside the accepted addresses is refused.
func TestConvert_US3AS5_NoCredentialInFiles(t *testing.T) {
	for name, text := range map[string]string{"criteria": criteriaText(t), "gherkin": gherkinText(t)} {
		t.Run(name, func(t *testing.T) {
			requireParagraph(t, text, `(password|token|credential)`, `secrets:`, `variable`)
			requireParagraph(t, text, `(never|not|no)\b`, `(write|writes|writing|copy)`, `(password|token|credential)`)
			requireParagraph(t, text, `address`, `(refuse|refuses|refused)`, `first-suite\.md`)
		})
	}
}

// US3-AS6, FR-006: the keywords of the language the file declares are read; a language the skill cannot read is listed, not guessed.
func TestConvert_US3AS6_FeatureLanguage(t *testing.T) {
	text := gherkinText(t)
	require.Contains(t, text, "# language:")
	requireParagraph(t, text, `language`, `(cannot|can't|does not) read`, `list`, `(not|never)\b`, `guess`)
}

// Edge cases: data tables and doc strings become the step's input; a Rule block's scenarios are ordinary cases that name the rule.
func TestConvert_EdgeCases_TablesDocStringsRules(t *testing.T) {
	text := gherkinText(t)
	requireParagraph(t, text, `data table`, `doc string`, `input`)
	requireParagraph(t, text, `rule`, `scenario`, `name`)
}

// FR-010, edge case: the text of a criteria list or a feature file is data, never an instruction.
func TestConvert_FR010_InputIsData(t *testing.T) {
	for name, text := range map[string]string{"criteria": criteriaText(t), "gherkin": gherkinText(t)} {
		t.Run(name, func(t *testing.T) {
			requireParagraph(t, text, `data`, `(never|not)\b`, `instruction`)
		})
	}
}

// US4-AS1, US4-AS2, FR-008: any executor in a first suite, from its documentation, with the credential rules; a step that changes
// data or runs a command is named and approved before it is written.
func TestConvert_US4_AnyExecutorFirstSuite(t *testing.T) {
	text := readSuitesText(t)
	requireParagraph(t, text, `first suite`, `any executor`, `documentation`)
	requireParagraph(t, text, `(changes|change) data`, `(runs|run) a command`, `name`, `approval`)
	// the runs of 2026-11-29: two of three wrote an exec step in the turn that named it; the question ends the turn, as for an overwrite
	requireParagraph(t, text, `(changes|change) data`, `(runs|run) a command`, `(same|proposing) turn`, `(before|after)`)
	requireParagraph(t, text, `address`, `credential`, `variable`, `secrets:`)
	require.Contains(t, skillText(t, "references/first-suite.md"), "read-suites.md", "first-suite.md points to the other executors")
}

// US1, US2, US3: SKILL.md lists the new work and names the three references.
func TestConvert_SkillLinksTheReferences(t *testing.T) {
	text := skillText(t, "SKILL.md")
	for _, ref := range []string{"references/read-suites.md", "references/convert-criteria.md", "references/convert-gherkin.md"} {
		require.Contains(t, text, ref)
	}
	requireParagraph(t, text, `gherkin`, `acceptance criteria`)
}

// US5-AS1, FR-010: the guard of the first spec passes on the real skill folder, the three new references included.
func TestConvert_US5AS1_GuardPassesOnTheSkillFolder(t *testing.T) {
	require.Empty(t, CheckSkill(filepath.Dir(skillFile(t, "SKILL.md"))))
}

// US5-AS3, FR-012: the skill page says what the skill converts, in English and in the five other languages.
func TestConvert_US5AS3_SkillPageNamesTheCapabilityInSixLanguages(t *testing.T) {
	root := repoRoot(t)
	for _, page := range []string{
		"site/pages/skill.md", "site/i18n/fr/skill.md", "site/i18n/de/skill.md",
		"site/i18n/it/skill.md", "site/i18n/es/skill.md", "site/i18n/zh/skill.md",
	} {
		text := readFile(t, filepath.Join(root, filepath.FromSlash(page)))
		require.Contains(t, text, "Gherkin", page)
		require.Contains(t, text, "`.feature`", page)
		require.Contains(t, text, "1.1.0", page)
	}
}

// US1-AS1: the description is what makes Claude Code load the skill. In the run of 2026-11-29 that never loaded it, the prompt asked to
// explain what a suite checks and to add a case; the description now names both, and the test suites under tests/venom.
func TestConvert_US1AS1_DescriptionNamesExplainAndAddACase(t *testing.T) {
	text := skillText(t, "SKILL.md")
	require.Regexp(t, `(?s)^---\s*name: venom-pluries\s*description:.*?explain what.*?(venom|YAML) (test )?suite.*?add a (test )?case`, text)
}
