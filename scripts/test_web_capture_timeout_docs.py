"""Spec 028: the web README and its five translations say that a capture never uses the time of the step's own timeout.

Scenarios: US2-AS1 (each text says it), US2-AS2 (the trace rules of the section are the same)."""
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent

SENTENCES = {
    "executors/web/README.md": "never uses the time of the step's own `timeout:`",
    "site/i18n/fr/web.md": "n'utilise pas non plus le temps du `timeout:`",
    "site/i18n/de/web.md": "verbraucht auch nie die Zeit des eigenen `timeout:`",
    "site/i18n/it/web.md": "non usa mai nemmeno il tempo del `timeout:`",
    "site/i18n/es/web.md": "tampoco usa nunca el tiempo del `timeout:`",
    "site/i18n/zh/web.md": "绝不会占用步骤自身 `timeout:` 的时间",
}


def read(rel: str) -> str:
    return (ROOT / rel).read_text(encoding="utf-8")


class WebCaptureTimeoutDocs(unittest.TestCase):
    def test_us2_as1_each_text_says_a_capture_never_uses_the_steps_timeout(self):
        for rel, sentence in SENTENCES.items():
            self.assertIn(sentence, read(rel), rel)

    def test_us2_as2_the_trace_rules_of_the_section_are_unchanged(self):
        for rel in SENTENCES:
            text = read(rel)
            self.assertIn("report: [snapshot, screenshot, trace]", text, rel)
            self.assertIn("page.trace.zip", text, rel)


if __name__ == "__main__":
    unittest.main()
