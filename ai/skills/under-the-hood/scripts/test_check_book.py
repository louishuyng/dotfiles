"""Run: python3 test_check_book.py"""
import shutil
import tempfile
from pathlib import Path

from check_book import TEMPLATE, check_book

assert check_book(TEMPLATE) == [], check_book(TEMPLATE)


def broken(name: str, old: str, new: str) -> list[str]:
    """Errors for a copy of the shipped book with one edit in one file."""
    with tempfile.TemporaryDirectory() as tmp:
        book = Path(tmp) / "book"
        shutil.copytree(TEMPLATE, book)
        source = (book / name).read_text(encoding="utf-8")
        assert old in source, old
        (book / name).write_text(source.replace(old, new, 1), encoding="utf-8")
        return check_book(book)


chapter = "01-git-add.html"
assert any("no id in its <svg>" in e for e in broken(chapter, 'data-on="c1-wd"', 'data-on="c1-nope"'))
assert any("matches no id in glossary.html" in e for e in broken(chapter, "glossary.html#blob", "glossary.html#blub"))
assert any("matches no page" in e for e in broken(chapter, 'href="02-commit.html"', 'href="03-gone.html"'))
assert any('missing data-part="summary"' in e for e in broken(chapter, 'data-part="summary"', ""))
assert any("words of prose" in e for e in broken(chapter, "<h2>Summary</h2>", "<h2>Summary</h2>" + "<p>word word word.</p>" * 250))
assert any("words in one <p>" in e for e in broken(chapter, "<h2>Summary</h2>", "<p>" + "word " * 50 + "</p>"))
assert any("sentence of" in e for e in broken(chapter, "<h2>Summary</h2>", "<p>" + "word " * 40 + "</p>"))
assert any("only script allowed" in e for e in broken(chapter, "</body>", "<script>fetch('/x')</script></body>"))
assert any("differs from the shipped file" in e for e in broken("book.js", "'use strict';", "'use strict'; fetch('/x');"))
assert any('missing data-part="explain"' in e for e in broken(chapter, 'data-part="explain"', 'data-x="explain"'))
assert any('missing data-part="scene"' in e for e in broken(chapter, 'data-part="scene"', ""))
assert any("needs one aid" in e for e in broken("02-commit.html", 'class="strip"', 'class="row"'))
print("ok")
