"""The home page lists its sections as cards: a link and a sentence after it. The source sentence starts with a separator (": " in
English, " :" in French, a full-width colon in Chinese) that reads well in Markdown, but on the card the link is a block and the
separator would stand alone at the start of the second line. The build turns the text after the link into the card's description
and drops the separator. Story #4121 follow-up; the source pages and their translations are not edited."""
import re
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import build_site as bs  # noqa: E402


class HomeCardDescriptions(unittest.TestCase):
    def test_the_english_separator_is_dropped_and_the_sentence_is_the_description(self):
        out = bs.home_card_descriptions('<ul><li><a href="quickstart.html">Quickstart</a>: install venom, write a suite and run it.</li></ul>')
        self.assertEqual(out, '<ul><li><a href="quickstart.html">Quickstart</a><em>install venom, write a suite and run it.</em></li></ul>')

    def test_the_french_space_before_the_colon_is_dropped_too(self):
        out = bs.home_card_descriptions('<li><a href="q.html">Quickstart</a> : installez venom.</li>')
        self.assertEqual(out, '<li><a href="q.html">Quickstart</a><em>installez venom.</em></li>')

    def test_the_full_width_chinese_colon_is_dropped(self):
        out = bs.home_card_descriptions('<li><a href="q.html">快速入门</a>：安装 venom。</li>')
        self.assertEqual(out, '<li><a href="q.html">快速入门</a><em>安装 venom。</em></li>')

    def test_a_list_item_without_a_separator_is_left_alone(self):
        text = '<li><a href="q.html">Quickstart</a> and more</li><li>no link: here</li><p>See <a href="x.html">x</a>: a sentence.</p>'
        self.assertEqual(bs.home_card_descriptions(text), text)

    def test_the_real_home_page_has_no_card_that_starts_with_a_separator(self):
        root = Path(__file__).resolve().parent.parent
        for source in [root / "site" / "pages" / "index.md", *sorted((root / "site" / "i18n").glob("*/index.md"))]:
            if not source.is_file():
                continue
            lines = [l for l in source.read_text(encoding="utf-8").splitlines() if l.startswith("- [")]
            self.assertGreaterEqual(len(lines), 6, str(source))
            items = [re.match(r"- \[(.*?)\]\((.*?)\)(.*)", l) for l in lines]
            html = "".join('<li><a href="%s">%s</a>%s</li>' % (m.group(2), m.group(1), m.group(3)) for m in items)
            out = bs.home_card_descriptions(html)
            self.assertNotRegex(out, r"</a>\s*[:：]", str(source))
            self.assertEqual(out.count("<em>"), len(lines), str(source))


if __name__ == "__main__":
    unittest.main()
