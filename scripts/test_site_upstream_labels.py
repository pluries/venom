#!/usr/bin/env python3
"""Tests of the README wording of the publish stage (spec 012, tasks T019 and T022).
UpstreamLabels pins two scenarios on the README and the site sources:
  US2-AS3  no reference to upstream's releases or image is left unlabelled (`ovh/venom/releases`, `ovhcom/venom`);
  US2-AS4  the Docker section says the image runs as root and why (the bind-mounted folders; the reason of the Dockerfile header).
Offline, standard library only. Run: python scripts/test_site_upstream_labels.py
"""
import re
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from test_build_site import ROOT  # noqa: E402

UPSTREAM_ADDRESSES = ("ovh/venom/releases", "ovhcom/venom")
WORK_ITEM_ID = re.compile(r"(?<![\w&])#\d{3,}\b")


def public_sources() -> list[Path]:
    """The README and the Markdown and HTML sources of the site (not the translations, which follow the English page)."""
    found = [ROOT / "README.md"]
    for folder in (ROOT / "site" / "pages", ROOT / "site"):
        found += sorted(p for p in folder.glob("*") if p.suffix in (".md", ".html") and p.is_file())
    return list(dict.fromkeys(found))


def docker_section(readme: str) -> str:
    match = re.search(r"(?m)^# Docker image\s*$(.*?)(?=^# )", readme, re.S)
    return match.group(1) if match else ""


class UpstreamLabels(unittest.TestCase):
    def test_every_reference_to_upstream_releases_or_the_upstream_image_names_upstream_on_its_line(self):
        """US2-AS3: a labelled reference names upstream in its own text; the module path of go.mod and Go import paths are not searched."""
        unlabelled = []
        for path in public_sources():
            for number, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
                if any(address in line for address in UPSTREAM_ADDRESSES) and "upstream" not in line.lower():
                    unlabelled.append(f"{path.relative_to(ROOT).as_posix()}:{number}")
        self.assertEqual(unlabelled, [], "an upstream release or image address without the word upstream on its line")

    def test_the_readme_docker_section_says_the_image_runs_as_root_and_why(self):
        """US2-AS4: root, and the reason: the tests and results folders are bind-mounted from the host."""
        section = docker_section((ROOT / "README.md").read_text(encoding="utf-8"))
        self.assertTrue(section, "the README has no Docker image section")
        flat = " ".join(section.split())
        self.assertRegex(flat, r"(?i)\bas root\b", "the Docker section does not say the image runs as root")
        self.assertRegex(flat, r"(?i)bind-mounted|mounted folders?|mounted from", "the Docker section does not give the reason")

    def test_the_public_docker_text_names_no_work_item(self):
        """US2-AS4: the reason is written in words; a work item id means nothing to a reader of the public page."""
        section = docker_section((ROOT / "README.md").read_text(encoding="utf-8"))
        self.assertEqual(WORK_ITEM_ID.findall(section), [])


if __name__ == "__main__":
    unittest.main()
