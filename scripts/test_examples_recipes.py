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

    def test_fr_005_the_readme_states_the_platforms_and_the_date_of_the_proof_and_that_it_was_not_rerun(self):
        text = read(MOBILE / "README.md")
        for needle in ("iOS 26.5", "Android 14", "2026-11-18"):
            self.assertIn(needle, text)
        self.assertRegex(text, r"(?i)not (re-?run|run again|repeated)")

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
