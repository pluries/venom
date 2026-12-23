"""Spec 018: the two recipe examples of `examples/`. The static checks run always; the checks that run the venom binary run when
VENOM_BIN names one (`venom recipe check` needs no browser or device)."""
import os
import re
import subprocess
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
WEB = ROOT / "examples" / "web-recipe"
MOBILE = ROOT / "examples" / "mobile-recipe"
ANGULAR = ROOT / "examples" / "angular-recipe"
SCENARIO = re.compile(r"\bUS\d+-AS\d+\b")
VENOM_BIN = os.environ.get("VENOM_BIN")


def read(path):
    return path.read_text(encoding="utf-8")


def case_names(path):
    return re.findall(r"(?m)^\s*-\s+name:\s*(.+?)\s*$", read(path))


def recipe_files(folder):
    return sorted((folder / "tests" / "venom").glob("*.yml"))


def spec_scenarios(folder):
    files = sorted((folder / "specs").glob("*/spec.md"))
    return {s for f in files for s in SCENARIO.findall(read(f))}


class WebRecipeExample(unittest.TestCase):
    def test_us1_as1_the_folder_has_the_app_the_spec_the_recipe_and_the_readme(self):
        for rel in ("go.mod", "main.go", "README.md"):
            self.assertTrue((WEB / rel).is_file(), rel)
        self.assertTrue(list((WEB / "specs").glob("*/spec.md")), "a spec of the page")
        self.assertTrue(recipe_files(WEB), "a recipe in tests/venom")

    def test_fr_001_the_readme_gives_the_commands(self):
        text = read(WEB / "README.md")
        for needle in ("go run .", "venom run", "venom recipe check", "--coverage", "--specs-dir", "install --with-deps chromium"):
            self.assertIn(needle, text)

    def test_fr_001_every_case_name_starts_with_a_scenario_id_of_the_spec(self):
        scenarios = spec_scenarios(WEB)
        self.assertGreaterEqual(len(scenarios), 4)
        names = [n for f in recipe_files(WEB) for n in case_names(f)]
        self.assertTrue(names)
        for name in names:
            m = re.match(r"(US\d+-AS\d+)\b", name)
            self.assertTrue(m, name)
            self.assertIn(m.group(1), scenarios, name)

    def test_us1_as3_every_scenario_of_the_spec_has_a_case(self):
        names = " ".join(n for f in recipe_files(WEB) for n in case_names(f))
        for scenario in spec_scenarios(WEB):
            self.assertRegex(names, rf"\b{scenario}\b")

    def test_fr_002_the_address_is_a_variable_and_the_elements_are_found_by_test_id_or_role(self):
        for recipe in recipe_files(WEB):
            text = read(recipe)
            self.assertRegex(text, r'(?m)^\s*appUrl:\s*""')
            self.assertNotRegex(text, r"https?://|localhost|127\.0\.0\.1")
            self.assertRegex(text, r"locator:\s*(TESTID|ROLE)")
            self.assertNotRegex(text, r"locator:\s*(CSS|XPATH)")
            self.assertRegex(text, r"(?m)^\s*spec:\s*\S+")

    def test_fr_002_the_page_marks_the_elements_the_recipe_uses(self):
        page = (WEB / "page" / "index.html")
        self.assertTrue(page.is_file())
        self.assertIn("data-testid", read(page))

    def test_us1_as2_the_readme_says_how_to_make_the_recipe_fail_and_what_proof_means(self):
        text = read(WEB / "README.md").lower()
        self.assertIn("negative control", text)
        self.assertRegex(text, r"change one\s+expected value")


class MobileRecipeExample(unittest.TestCase):
    def test_fr_004_the_folder_has_the_recipe_the_spec_the_variable_examples_and_the_readme(self):
        for rel in ("README.md", "android.vars.example.yml", "ios.vars.example.yml"):
            self.assertTrue((MOBILE / rel).is_file(), rel)
        self.assertTrue(list((MOBILE / "specs").glob("*/spec.md")))
        self.assertTrue(recipe_files(MOBILE))

    def test_us2_as2_the_readme_lists_what_the_project_provides_and_what_venom_does_not_do(self):
        text = read(MOBILE / "README.md")
        for needle in ("Appium 3", "UiAutomator2", "XCUITest", "SSH"):
            self.assertIn(needle, text)
        self.assertRegex(text, r"(?is)venom\s+(does not|never)\s+install")
        self.assertRegex(text, r"(?is)(does not|never)[^.]*start")

    def test_fr_005_the_readme_states_the_platforms_and_the_dates_of_the_proof_and_what_the_run_was_not(self):
        # Spec 026 (D-005): the recipe was run again for this example on 2026-12-13, so the earlier "not re-run" is no longer
        # true. The rule stays what it was, a README honest about how far the proof goes: both dates, and what the run did not cover.
        text = read(MOBILE / "README.md")
        for needle in ("iOS 26.5", "Android 14", "2026-11-18", "2026-12-13"):
            self.assertIn(needle, text)
        self.assertRegex(text, r"(?i)was not exercised")
        # Spec 030 (D-005): the negative controls were run on iOS too, on 2026-12-15, so "on Android only" is no longer true.
        self.assertRegex(text, r"(?i)on Android on 2026-12-13 and on iOS on 2026-12-15")
        self.assertNotRegex(text, r"(?i)on Android only")

    def test_us2_as3_the_variable_examples_hold_placeholders_only(self):
        for name in ("android.vars.example.yml", "ios.vars.example.yml"):
            text = read(MOBILE / name)
            for key in ("host", "user", "key", "knownhosts", "app", "appSHA256", "appId"):
                m = re.search(rf"(?m)^\s*{key}:\s*(.+?)\s*$", text)
                self.assertTrue(m, f"{name} {key}")
                self.assertTrue(m.group(1).startswith("<") and m.group(1).endswith(">"), f"{name} {key}: {m.group(1)}")
            self.assertNotRegex(text, r"\b(?:\d{1,3}\.){3}\d{1,3}\b(?!:4723)|/Users/|/home/|C:\\")

    def test_every_case_name_starts_with_a_scenario_id_of_the_spec(self):
        scenarios = spec_scenarios(MOBILE)
        names = [n for f in recipe_files(MOBILE) for n in case_names(f)]
        self.assertTrue(names)
        for name in names:
            m = re.match(r"(US\d+-AS\d+)\b", name)
            self.assertTrue(m, name)
            self.assertIn(m.group(1), scenarios, name)


class AngularRecipeExample(unittest.TestCase):
    """Spec 019: a recipe for a single-page app (Angular): data that arrives after the page opens, and the app's own router.

    Scenarios: US1-AS1 (the folder, the names, the handles and the waits: the static tests below; the run itself is the maker's,
    recorded in the README), US1-AS2 (the negative control: the README names it and the run was done 2026-12-10), US1-AS3 (the check:
    test_spec_019_us1_as3 with VENOM_BIN), US1-AS4 (the README says what was run: test_fr_005)."""

    def test_us1_as1_the_folder_has_the_app_the_spec_the_recipe_and_the_readme(self):
        for rel in ("package.json", "angular.json", "tsconfig.json", "tsconfig.app.json", ".gitignore", "README.md",
                    "src/index.html", "src/main.ts", "src/app/app.ts", "src/app/app.routes.ts"):
            self.assertTrue((ANGULAR / rel).is_file(), rel)
        self.assertTrue(list((ANGULAR / "specs").glob("*/spec.md")), "a spec of the app")
        self.assertTrue(recipe_files(ANGULAR), "a recipe in tests/venom")
        self.assertIn("node_modules", read(ANGULAR / ".gitignore"))

    def test_fr_001_the_app_has_two_routes_and_angular_22(self):
        routes = read(ANGULAR / "src" / "app" / "app.routes.ts")
        self.assertRegex(routes, r"path:\s*'tasks'")
        self.assertRegex(routes, r"path:\s*'about'")
        package = read(ANGULAR / "package.json")
        for needle in ('"@angular/core": "^22', '"@angular/router": "^22', '"@angular/build": "^22', '"@angular/cli": "^22'):
            self.assertIn(needle, package)

    def test_fr_001_the_readme_gives_the_node_version_and_the_commands(self):
        text = read(ANGULAR / "README.md")
        for needle in ("22.22.3", "npm install", "ng serve", "venom run", "venom recipe check", "--coverage", "--specs-dir"):
            self.assertIn(needle, text)
        self.assertRegex(text.lower(), r"negative control")
        self.assertRegex(text.lower(), r"change one\s+expected value")

    def test_fr_001_every_case_name_starts_with_a_scenario_id_of_the_spec(self):
        scenarios = spec_scenarios(ANGULAR)
        self.assertGreaterEqual(len(scenarios), 6)
        names = [n for f in recipe_files(ANGULAR) for n in case_names(f)]
        self.assertEqual(len(names), len(scenarios))
        for name in names:
            m = re.match(r"(US\d+-AS\d+)\b", name)
            self.assertTrue(m, name)
            self.assertIn(m.group(1), scenarios, name)
        joined = " ".join(names)
        for scenario in scenarios:
            self.assertRegex(joined, rf"\b{scenario}\b")

    def test_fr_002_fr_003_the_recipe_waits_for_data_follows_the_router_and_uses_stable_handles(self):
        for recipe in recipe_files(ANGULAR):
            text = read(recipe)
            self.assertRegex(text, r'(?m)^\s*appUrl:\s*""')
            self.assertNotRegex(text, r"https?://|localhost|127\.0\.0\.1")
            self.assertRegex(text, r"waitFor:")
            self.assertRegex(text, r"syncTimeout:")
            self.assertRegex(text, r"result\.url\s+ShouldEndWith")
            self.assertRegex(text, r"result\.title\s+ShouldEqual")
            self.assertRegex(text, r"historyAction:\s*back")
            self.assertRegex(text, r"locator:\s*TESTID")
            self.assertRegex(text, r"locator:\s*ROLE")
            self.assertNotRegex(text, r"locator:\s*(CSS|XPATH)")
            self.assertRegex(text, r"(?m)^\s*spec:\s*\S+")

    def test_fr_005_the_readme_says_what_was_run_and_when(self):
        text = read(ANGULAR / "README.md")
        self.assertIn("## What was run", text)
        self.assertRegex(text, r"2026-12-1\d")

    def test_the_example_points_to_nothing_outside_its_own_folder(self):
        """No absolute path of a machine and no link into another checkout: the folder is public and must stand alone."""
        machine_path = re.compile(r"(?<![A-Za-z])[A-Za-z]:[\\/]|/home/|/Users/|\.\./")
        for path in ANGULAR.rglob("*"):
            if path.is_file() and "node_modules" not in path.parts:
                text = path.read_text(encoding="utf-8", errors="ignore")
                self.assertIsNone(machine_path.search(text), str(path.relative_to(ANGULAR)))


class CompactAngularRecipe(unittest.TestCase):
    """Spec 022: the Angular recipe is at most 100 lines (it was 222) and its README says what was run on 2026-12-11.

    Scenarios: US1-AS1 (the line count, and the names: the first test and the existing FR-001 test), US1-AS2 (the check:
    test_spec_019_us1_as3 with VENOM_BIN), US1-AS3 (the negative controls: by hand, named in the README), US1-AS4 and US1-AS5
    (the README: the last two tests)."""

    RECIPE = ANGULAR / "tests" / "venom" / "tasks-app.yml"
    README = ANGULAR / "README.md"

    def what_was_run(self) -> str:
        text = read(self.README)
        return text[text.index("## What was run"):]

    def test_us1_as1_nfr_001_the_recipe_has_at_most_100_lines(self):
        self.assertLessEqual(len(read(self.RECIPE).splitlines()), 100)

    def test_us1_as1_the_recipe_keeps_its_six_cases_and_their_waits(self):
        text = read(self.RECIPE)
        self.assertEqual(len(case_names(self.RECIPE)), 6)
        self.assertEqual(len(re.findall(r"waitFor:", text)), 7)
        self.assertEqual(len(re.findall(r"\bresult\.\w+\s+Should", text)), 13)

    def test_us1_as4_the_readme_says_the_compact_form_was_run_on_2026_12_11(self):
        run = self.what_was_run()
        self.assertIn("2026-12-11", run)
        self.assertRegex(run.lower(), r"flow style")
        self.assertRegex(run.lower(), r"negative control")
        self.assertRegex(run.lower(), r"no finding")
        self.assertIn("npm install", run)
        self.assertRegex(run.lower(), r"not\*\* run")

    def test_us1_as5_the_run_of_2026_12_10_is_not_claimed_for_the_compact_file(self):
        run = self.what_was_run()
        for line in run.splitlines():
            if "2026-12-10" in line:
                self.assertRegex(line.lower(), r"not claimed for this file", line)


class CompactWebRecipe(unittest.TestCase):
    """Spec 031: the web example's recipe is at most 60 lines (it was 111) and its README says what was run on 2026-12-16.

    Scenarios: US1-AS1 (the line count, the line length, the four cases, 14 steps and 11 assertions as before), US1-AS2 and US1-AS3
    (the check and the negative controls: run by hand on 2026-12-16, recorded in evidence.md; the README names them), US1-AS4 and
    US1-AS5 (the README)."""

    RECIPE = WEB / "tests" / "venom" / "items-page.yml"
    README = WEB / "README.md"

    def test_us1_as1_nfr_001_the_recipe_has_at_most_60_lines(self):
        self.assertLessEqual(len(read(self.RECIPE).splitlines()), 60)

    def test_us1_as1_nfr_001_no_line_is_longer_than_140_characters(self):
        self.assertLessEqual(max(len(line) for line in read(self.RECIPE).splitlines()), 140)

    def test_us1_as1_the_recipe_keeps_its_four_cases_steps_and_assertions(self):
        text = read(self.RECIPE)
        self.assertEqual(len(case_names(self.RECIPE)), 4)
        self.assertEqual(len(re.findall(r"type: web", text)), 14)
        self.assertEqual(len(re.findall(r"\bresult\.\w+\s+Should", text)), 11)

    def test_us1_as4_the_readme_says_the_compact_form_was_run_on_2026_12_16(self):
        text = read(self.README).lower()
        self.assertIn("2026-12-16", text)
        self.assertIn("flow style", text)
        self.assertIn("56 lines", text)
        self.assertRegex(text, r"no finding")

    def test_us1_as5_the_earlier_run_and_picture_are_not_claimed_for_the_compact_file(self):
        text = read(self.README)
        self.assertRegex(text, r"2026-12-10 on the block-style file")
        self.assertRegex(text, r"report picture above is of the run of 2026-12-11 of the block-style file")
        self.assertRegex(text, r"(?i)first version had 111")


class NotesAppExample(unittest.TestCase):
    """Spec 032: the mobile example has a second app, the notes app: a Dart file, a spec of five scenarios and a recipe of five cases.

    Scenarios: US1-AS1 (the three files and the five cases, ids US2-AS1 to US2-AS5 so that none is used twice in the example),
    US1-AS2 (the check: by hand, 2026-12-17, named in the README), US1-AS3 (the negative controls on both platforms: by hand,
    named in the README), US1-AS4 (the README says what was run and what was not), US1-AS5 (the app has no text field, and the README says why)."""

    APP = MOBILE / "app" / "main.dart"
    SPEC = MOBILE / "specs" / "notes-app" / "spec.md"
    RECIPE = MOBILE / "tests" / "venom" / "notes.yml"
    README = MOBILE / "README.md"

    def test_us1_as1_the_app_the_spec_and_the_recipe_exist_with_five_scenarios_and_five_cases(self):
        for path in (self.APP, self.SPEC, self.RECIPE):
            self.assertTrue(path.is_file(), path)
        ids = [f"US2-AS{n}" for n in range(1, 6)]
        for scenario in ids:
            self.assertIn(f"**{scenario}**", read(self.SPEC))
        self.assertEqual([n.split()[0] for n in case_names(self.RECIPE)], ids)

    def test_us1_as1_nfr_001_the_app_has_at_most_100_lines_and_the_labels_the_recipe_uses(self):
        text = read(self.APP)
        self.assertLessEqual(len(text.splitlines()), 100)
        for label in ("add-button", "toggle-done", "delete"):
            self.assertIn(f"label: '{label}'", text)

    def test_us1_as5_the_absent_wait_asserts_that_nothing_was_found(self):
        # D-005: with ShouldBeTrue the case failed on the original and the negative control passed.
        text = read(self.RECIPE)
        self.assertRegex(text, r"state: absent\n\s+syncTimeout: \d+\n\s+assertions: \[result\.found ShouldBeFalse\]")

    def test_us1_as1_the_scenario_ids_of_the_counter_and_the_notes_do_not_meet(self):
        counter = {n.split()[0] for n in case_names(MOBILE / "tests" / "venom" / "counter.yml")}
        notes = {n.split()[0] for n in case_names(self.RECIPE)}
        self.assertFalse(counter & notes)

    def test_us1_as5_the_app_has_no_text_field_and_the_readme_says_why(self):
        self.assertNotIn("TextField(", read(self.APP))
        text = read(self.README)
        self.assertRegex(text, r"(?i)no text field in this app, on purpose")
        self.assertIn("hint", text)

    def test_us1_as4_the_readme_says_what_was_run_on_2026_12_17_and_what_was_not(self):
        text = read(self.README)
        self.assertIn("2026-12-17", text)
        self.assertIn("5 of 5 cases on each platform", text)
        self.assertRegex(text, r"(?i)negative controls, one changed expected value each, were run on each platform")
        self.assertRegex(text, r"(?i)staging of the app was not exercised")


class NotesAppOnThePages(unittest.TestCase):
    """Spec 033: the Examples page in six languages and the root README name the notes app.

    Scenarios: US1-AS1 and US1-AS2 (the English paragraph), US1-AS3 (the README sentence), US1-AS4 (the five translations carry
    the same paragraph: date and ids), US1-AS5 (no page says a person read a translation: the stamp tests of the site suite)."""

    LANGS = ("fr", "de", "it", "es", "zh")

    def english(self) -> str:
        text = read(ROOT / "site" / "pages" / "examples.md")
        start = text.index("## A mobile recipe")
        return text[start:text.index("## The HTML report")]

    def test_us1_as1_nfr_001_the_english_paragraph_names_the_notes_app_the_date_and_the_devices(self):
        section = self.english()
        paragraph = next(p for p in section.split("\n\n") if "US2-AS1" in p)
        for needle in ("notes", "five cases", "2026-12-17", "Android 14", "iOS 26.5", "negative controls"):
            self.assertIn(needle, paragraph)
        self.assertLessEqual(len(paragraph.split()), 120)

    def test_us1_as2_the_paragraph_says_there_is_no_text_field_and_what_was_not_done(self):
        paragraph = next(p for p in self.english().split("\n\n") if "US2-AS1" in p)
        self.assertIn("no text field on purpose", paragraph)
        self.assertIn("hint", paragraph)
        self.assertIn("No report picture", paragraph)
        self.assertIn("installed by hand", paragraph)

    def test_us1_as3_the_root_readme_names_both_apps(self):
        text = read(ROOT / "README.md")
        self.assertIn("two recipes, for a Flutter counter app and a small notes app", text)
        self.assertNotIn("a recipe for the Flutter counter app, checked without a device", text)

    def test_us1_as4_each_translation_carries_the_paragraph_with_the_same_date_and_ids(self):
        for lang in self.LANGS:
            text = read(ROOT / "site" / "i18n" / lang / "examples.md")
            for needle in ("2026-12-17", "US2-AS1", "US2-AS5", "iOS 26.5", "Android 14"):
                self.assertIn(needle, text, lang)


class RecipesPageCheckPath(unittest.TestCase):
    """Spec 038: the --coverage example of the recipes page, in six languages, gives the check the feature folder, not its parent.

    Scenarios: US1-AS1 (English), US1-AS2 (the five translations), US1-AS3 (no `venom recipe check` example ends with the bare parent)."""

    PAGES = {"en": ROOT / "site" / "pages" / "recipes.md", **{l: ROOT / "site" / "i18n" / l / "recipes.md" for l in ("fr", "de", "it", "es", "zh")}}

    def test_us1_as1_as2_every_page_gives_the_feature_folder_in_the_coverage_example(self):
        for lang, path in self.PAGES.items():
            line = next(l for l in read(path).splitlines() if "--coverage 014-web-mobile-recipes" in l)
            self.assertIn("tests/recipes/<feature>", line, lang)

    def test_us1_as3_no_check_example_ends_with_the_bare_parent_folder(self):
        for lang, path in self.PAGES.items():
            for line in read(path).splitlines():
                if "venom recipe check" in line:
                    self.assertNotRegex(line, r"tests/recipes(?![/\w<-])", f"{lang}: {line[:80]}")


class HtmlReportInTheExamples(unittest.TestCase):
    """Spec 021: every example says how to get venom's HTML report, the web recipe README shows a real one, and the page too.

    Scenarios: US1-AS1 (the command in each README), US1-AS2 (each example ignores its results folder), US1-AS3 (the screenshot
    and its README caption), US1-AS4 and NFR-001 (the file is a small PNG with no text chunk), US2-AS1 and US2-AS2 (the page in six
    languages), US2-AS3 (a missing image fails the build: test_site_*, the existing rule)."""

    EXAMPLES = ("http-api", "grpc-service", "web-recipe", "angular-recipe", "mobile-recipe")
    PAGES = ["site/pages/examples.md"] + [f"site/i18n/{lang}/examples.md" for lang in ("fr", "de", "it", "es", "zh")]
    PNG = ROOT / "examples" / "web-recipe" / "report.png"

    def test_us1_as1_each_readme_gives_the_report_command(self):
        for name in self.EXAMPLES:
            text = read(ROOT / "examples" / name / "README.md")
            for needle in ("--html-report", "--output-dir results", "results/test_results.html"):
                self.assertIn(needle, text, f"{name}: {needle}")

    def test_us1_as2_each_example_ignores_its_results_folder(self):
        for name in self.EXAMPLES:
            lines = [ln.strip() for ln in read(ROOT / "examples" / name / ".gitignore").splitlines()]
            self.assertIn("results/", lines, name)

    def test_fr_005_no_generated_report_is_committed(self):
        for name in self.EXAMPLES:
            self.assertEqual([], list((ROOT / "examples" / name).rglob("test_results*")), name)
            self.assertFalse((ROOT / "examples" / name / "results").exists(), name)

    def test_us1_as3_the_web_readme_shows_the_screenshot_with_version_and_date(self):
        text = read(ROOT / "examples" / "web-recipe" / "README.md")
        self.assertRegex(text, r"!\[[^\]]+\]\(report\.png\)")
        self.assertRegex(text, r"v1\.5\.0-pluries\.\d")
        self.assertRegex(text, r"2026-12-\d\d")
        self.assertIn("neutral folder", text)
        self.assertTrue(self.PNG.is_file())

    def test_us1_as4_and_nfr_001_the_screenshot_is_a_small_png_with_no_text_chunk(self):
        data = self.PNG.read_bytes()
        self.assertEqual(b"\x89PNG\r\n\x1a\n", data[:8])
        self.assertLessEqual(len(data), 200_000)
        width = int.from_bytes(data[16:20], "big")
        self.assertGreaterEqual(width, 1000)
        for chunk in (b"tEXt", b"iTXt", b"zTXt"):
            self.assertNotIn(chunk, data)

    def test_us2_as1_and_as2_the_page_has_the_section_in_six_languages(self):
        for rel in self.PAGES:
            text = read(ROOT / rel)
            if rel == "site/pages/examples.md":
                self.assertIn("## The HTML report", text, rel)
            else:
                self.assertIn("{#the-html-report}", text, rel)
            self.assertIn("--html-report", text, rel)
            self.assertIn("test_results.html", text, rel)
            self.assertRegex(text, r"!\[[^\]]+\]\([./]*examples/web-recipe/report\.png\)", rel)


class MobileExampleReport(unittest.TestCase):
    """Spec 026: the mobile example shows a real report and says what was run, on a device, on 2026-12-13.

    Scenarios: US1-AS1 (the README shows the picture), US1-AS2 (the picture is a small PNG with no text chunk), US1-AS3 (the account
    of the run, and the old sentences gone), US2-AS1 and US2-AS2 (the variable examples), US3-AS1 to US3-AS3 (the page in six
    languages and the site image)."""

    DIR = ROOT / "examples" / "mobile-recipe"
    PNG = DIR / "report.png"
    PAGES = ["site/pages/examples.md"] + [f"site/i18n/{lang}/examples.md" for lang in ("fr", "de", "it", "es", "zh")]
    OLD = {
        "site/pages/examples.md": "was not run again for this example",
        "site/i18n/fr/examples.md": "n'a pas été relancée pour cet exemple",
        "site/i18n/de/examples.md": "für dieses Beispiel nicht erneut ausgeführt",
        "site/i18n/it/examples.md": "non è stata rieseguita per questo esempio",
        "site/i18n/es/examples.md": "no se volvió a ejecutar para este ejemplo",
        "site/i18n/zh/examples.md": "本示例没有重新运行",
    }

    def test_us1_as1_the_readme_shows_the_picture_with_version_date_and_folder(self):
        text = read(self.DIR / "README.md")
        self.assertRegex(text, r"!\[[^\]]+\]\(report\.png\)")
        self.assertRegex(text, r"v1\.5\.0-pluries\.\d")
        self.assertRegex(text, r"2026-12-\d\d")
        self.assertIn("neutral folder", text)
        self.assertIn("Attachments", text)
        self.assertRegex(text, r"(?i)own run on the Android emulator")
        self.assertTrue(self.PNG.is_file())

    def test_us1_as2_and_nfr_001_the_picture_is_a_small_png_with_no_text_chunk(self):
        data = self.PNG.read_bytes()
        self.assertEqual(b"\x89PNG\r\n\x1a\n", data[:8])
        self.assertLessEqual(len(data), 200_000)
        self.assertGreaterEqual(int.from_bytes(data[16:20], "big"), 1000)
        for chunk in (b"tEXt", b"iTXt", b"zTXt"):
            self.assertNotIn(chunk, data)

    def test_us1_as3_the_readme_says_what_was_run_and_not_the_old_sentences(self):
        text = read(self.DIR / "README.md")
        for needle in ("2026-12-13", "Android 14", "iOS 26.5", "mobile.ssh", "by hand"):
            self.assertIn(needle, text, needle)
        self.assertNotIn("no screenshot", text)
        self.assertNotIn("was not re-run for this example", text)

    def test_us2_as1_both_variable_examples_turn_the_report_on(self):
        for name in ("android.vars.example.yml", "ios.vars.example.yml"):
            self.assertRegex(read(self.DIR / name), r"(?m)^  report: \[snapshot, screenshot\]\s*$", name)
        text = read(self.DIR / "README.md")
        self.assertIn("mobile.report", text)

    def test_us2_as2_the_variable_examples_keep_their_placeholders_and_hold_no_real_value(self):
        for name in ("android.vars.example.yml", "ios.vars.example.yml"):
            text = read(self.DIR / name)
            for placeholder in ("<mac host or address>", "<ssh user>", "<path of the private key>"):
                self.assertIn(placeholder, text, f"{name}: {placeholder}")
            for real in ("botbuilder", "10.10.", "id_ed25519", "vm0"):
                self.assertNotIn(real, text, f"{name}: {real}")

    def test_us3_as1_and_as3_the_page_says_the_recipe_ran_again_and_not_the_old_sentence(self):
        for rel in self.PAGES:
            text = read(ROOT / rel)
            self.assertIn("2026-12-13", text, rel)
            self.assertNotIn(self.OLD[rel], text, rel)

    def test_us3_as2_the_page_shows_the_picture_and_the_site_image_copies_it(self):
        for rel in self.PAGES:
            self.assertRegex(read(ROOT / rel), r"!\[[^\]]+\]\([./]*examples/mobile-recipe/report\.png\)", rel)
        self.assertIn("COPY examples/mobile-recipe/report.png examples/mobile-recipe/report.png", read(ROOT / "deploy" / "site" / "Dockerfile"))


@unittest.skipUnless(VENOM_BIN and Path(VENOM_BIN).is_file(), "set VENOM_BIN to a venom executable to run the checks")
class RecipeCheckOnTheExamples(unittest.TestCase):
    def run_check(self, folder, spec):
        return subprocess.run([VENOM_BIN, "recipe", "check", "--specs-dir", "specs", "--coverage", spec, "tests/venom"],
                              cwd=folder, capture_output=True, text=True, timeout=120)

    def test_us1_as3_the_web_recipe_is_clean_and_every_scenario_is_proven(self):
        spec = next((WEB / "specs").glob("*/spec.md")).parent.name
        result = self.run_check(WEB, spec)
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertNotIn("not proven", result.stdout)
        for scenario in spec_scenarios(WEB):
            self.assertIn(f"{scenario} proven", result.stdout)

    def test_us2_as1_the_mobile_recipe_is_clean_without_a_device(self):
        spec = next((MOBILE / "specs").glob("*/spec.md")).parent.name
        result = subprocess.run([VENOM_BIN, "recipe", "check", "--specs-dir", "specs", "tests/venom"], cwd=MOBILE,
                                capture_output=True, text=True, timeout=120)
        self.assertEqual(result.returncode, 0, spec + result.stdout + result.stderr)

    def test_spec_019_us1_as3_the_angular_recipe_is_clean_and_every_scenario_is_proven(self):
        spec = next((ANGULAR / "specs").glob("*/spec.md")).parent.name
        result = self.run_check(ANGULAR, spec)
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertNotIn("not proven", result.stdout)
        for scenario in spec_scenarios(ANGULAR):
            self.assertIn(f"{scenario} proven", result.stdout)

    def test_us1_as4_a_case_with_an_id_the_spec_does_not_have_is_reported(self):
        import shutil
        import tempfile
        with tempfile.TemporaryDirectory() as tmp:
            work = Path(tmp) / "web"
            shutil.copytree(WEB, work, ignore=shutil.ignore_patterns(".git"))
            recipe = recipe_files(work)[0]
            recipe.write_text(read(recipe).replace("US1-AS1", "US9-AS9", 1), encoding="utf-8")
            result = subprocess.run([VENOM_BIN, "recipe", "check", "--specs-dir", "specs", "tests/venom"], cwd=work,
                                    capture_output=True, text=True, timeout=120)
            self.assertEqual(result.returncode, 1, result.stdout + result.stderr)
            self.assertIn("US9-AS9", result.stdout)


if __name__ == "__main__":
    unittest.main()
