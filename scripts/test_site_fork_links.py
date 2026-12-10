"""A link to a file of the repository goes to this fork, not to upstream. The README and the executor READMEs are published on the site and
on GitHub; the translations copy their links. A link to `github.com/ovh/venom/tree/master/<path>` sent the reader of the site to the
upstream repository for a file the fork also has (and may have changed). Links that credit upstream (its home page, discussions,
contributors) are not path links and stay. Story #4121 follow-up."""
import glob
import re
import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
UPSTREAM_PATH = re.compile(r"https://github\.com/ovh/venom/(?:tree|blob)/[^)\s\"<>`]*")
FORK_PATH = re.compile(r"https://github\.com/pluries/venom/(?:tree|blob)/master/([^)\s\"<>`#]*)")
PRIVATE = {"legacy", "analysis", "modernized", ".claude", "docs", ".githooks", ".azuredevops", ".sonarlint", ".vscode", "jenkins"}


def public_texts():
    files = ["README.md", *sorted(glob.glob("executors/*/README.md")), *sorted(glob.glob("executors/README.md")),
             *sorted(glob.glob("site/pages/*.md")), *sorted(glob.glob("site/i18n/*/*.md")), "site/template.html", "site/home.html"]
    for name in files:
        path = ROOT / name
        if path.is_file():
            yield name, path.read_text(encoding="utf-8")


class ForkLinks(unittest.TestCase):
    def test_the_pattern_finds_an_upstream_path_link(self):
        self.assertTrue(UPSTREAM_PATH.search("see [x](https://github.com/ovh/venom/tree/master/tests/assertions/ShouldEqual.yml)"))
        self.assertTrue(UPSTREAM_PATH.search("https://github.com/ovh/venom/blob/master/README.md"))
        self.assertFalse(UPSTREAM_PATH.search("an independent fork of [ovh/venom](https://github.com/ovh/venom)"))
        self.assertFalse(UPSTREAM_PATH.search("https://github.com/ovh/venom/discussions"))

    def test_no_public_text_links_a_path_of_upstream(self):
        found = [f"{name}: {m.group(0)}" for name, text in public_texts() for m in UPSTREAM_PATH.finditer(text)]
        self.assertEqual(found, [], f"{len(found)} path link(s) to upstream; point them at https://github.com/pluries/venom")

    def test_every_path_link_to_the_fork_names_a_file_of_the_repository_that_is_public(self):
        bad = []
        for name, text in public_texts():
            for m in FORK_PATH.finditer(text):
                path = m.group(1).rstrip("/")
                if path.split("/")[0] in PRIVATE or not (ROOT / path).exists():
                    bad.append(f"{name}: {path}")
        self.assertEqual(bad, [])


if __name__ == "__main__":
    unittest.main()
