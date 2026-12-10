#!/usr/bin/env python3
"""Check an under-the-hood book folder. Standard library only.

    python3 check_book.py <book-dir>

Checks that the book is complete (cover, preface, chapters, cheatsheet, glossary), that
every chapter has its parts, that every link, term and step reference resolves,
that book.css and book.js are the shipped ones, and that the word budgets hold.
The budgets are the point of the skill: a page over budget fails.
"""

from __future__ import annotations

import re
import sys
from html.parser import HTMLParser
from pathlib import Path

TEMPLATE = Path(__file__).resolve().parent.parent / "assets" / "book"

# Word budgets. references/book.md states the same numbers; change both together.
CHAPTERS = (2, 12)
CHAPTER_WORDS = 800
BLOCK_WORDS = 45
EXPLAIN_WORDS = 80
SENTENCE_WORDS = 30
ANSWER_WORDS = 45
STEP_WORDS = 36
STEPS = (3, 8)
SUMMARY_ITEMS = (2, 4)
GLOSSARY_WORDS = 30
CHEATSHEET_WORDS = 350
PREFACE_WORDS = 250

CHAPTER_PARTS = ("question", "scene", "answer", "explain", "predict", "summary", "sources")
# Small illustrations inside the prose; a chapter needs at least one.
AIDS = {"strip", "compare", "notes"}
# Their cells are labels of a drawing, not prose.
LABELLED = {"strip", "compare"}
VOID = {"meta", "link", "br", "img", "hr", "input", "source", "wbr", "col"}
BLOCKS = {"p", "li", "dd", "dt", "summary", "h1", "h2", "h3", "figcaption", "td", "th"}
# Not prose: drawings, code, the source list and the navigation.
SKIPPED_TAGS = {"svg", "pre", "script", "style", "header", "nav"}
SENTENCE_END = re.compile(r"[.!?:](?:\s+|$)")


# Vietnamese separates syllables, not words, with spaces: a sentence counts about half again as many.
SYLLABLES_PER_WORD = {"vi": 1.5}
scale = 1.0


def words(text: str) -> int:
    return round(len(re.findall(r"[^\W_]+(?:['’.\-/][^\W_]+)*", text)) / scale)


class Page(HTMLParser):
    """One page reduced to what the checks need."""

    def __init__(self) -> None:
        super().__init__()
        self.stack: list[tuple[str, dict[str, str]]] = []
        self.ids: list[str] = []
        self.hrefs: list[tuple[str, dict[str, str]]] = []
        self.assets: list[str] = []
        self.scripts: list[dict[str, str]] = []
        self.book = ""
        self.is_chapter = False
        self.parts: set[str] = set()
        self.blocks: list[dict] = []  # {tag, part, step, text}
        self.traces: list[dict] = []  # {steps: [[id, ...]], ids: set, named: bool}
        self.details = 0
        self.aids = 0
        self.summary_items = 0
        self.source_links = 0

    def inside(self, test) -> bool:
        return any(test(tag, attrs) for tag, attrs in self.stack)

    def part(self) -> str:
        for _, attrs in reversed(self.stack):
            if "data-part" in attrs:
                return attrs["data-part"]
        return ""

    def handle_starttag(self, tag: str, raw: list[tuple[str, str | None]]) -> None:
        attrs = {name: value or "" for name, value in raw}
        in_main = self.inside(lambda t, _: t == "main")
        if tag == "html":
            self.book = attrs.get("data-book", "")
        if tag == "body":
            self.is_chapter = "data-chapter" in attrs
        if "id" in attrs:
            self.ids.append(attrs["id"])
            if self.traces and self.inside(lambda t, _: t == "svg"):
                self.traces[-1]["ids"].add(attrs["id"])
        if "data-part" in attrs:
            self.parts.add(attrs["data-part"])
        if tag == "a" and "href" in attrs:
            self.hrefs.append((attrs["href"], attrs))
            if self.part() == "sources" and attrs["href"].startswith(("http://", "https://")):
                self.source_links += 1
        if tag == "link" and attrs.get("rel") == "stylesheet":
            self.assets.append(attrs.get("href", ""))
        if tag == "script":
            self.scripts.append(attrs)
        if tag == "figure" and "trace" in attrs.get("class", "").split():
            self.traces.append({"steps": [], "ids": set(), "named": False, "stepped": "data-trace" in attrs})
        if tag == "svg" and self.traces:
            self.traces[-1]["named"] = attrs.get("role") == "img" and bool(attrs.get("aria-labelledby"))
        if AIDS & set(attrs.get("class", "").split()):
            self.aids += 1
        if tag == "details" and in_main:
            self.details += 1
        if tag == "li" and self.part() == "summary":
            self.summary_items += 1
        is_step = tag == "li" and bool(self.stack) and "steps" in self.stack[-1][1].get("class", "").split()
        if is_step and self.traces:
            self.traces[-1]["steps"].append(attrs.get("data-on", "").split())
        if tag in VOID:
            return
        self.stack.append((tag, attrs))
        if tag in BLOCKS and in_main and not self.skipped():
            self.blocks.append({"tag": tag, "part": self.part(), "step": is_step, "text": ""})

    def handle_endtag(self, tag: str) -> None:
        for depth in range(len(self.stack) - 1, -1, -1):
            if self.stack[depth][0] == tag:
                del self.stack[depth:]
                return

    def skipped(self) -> bool:
        return self.inside(lambda t, a: t in SKIPPED_TAGS or a.get("data-part") == "sources" or LABELLED & set(a.get("class", "").split()))

    def handle_data(self, data: str) -> None:
        if not self.blocks or self.skipped() or not self.inside(lambda t, _: t in BLOCKS):
            return
        self.blocks[-1]["text"] += data


def parse(path: Path) -> Page:
    page = Page()
    page.feed(path.read_text(encoding="utf-8"))
    return page


def check_prose(name: str, page: Page, total_budget: int | None) -> list[str]:
    errors = []
    total = 0
    for block in page.blocks:
        text = " ".join(block["text"].split())
        count = words(text)
        total += count
        short = text[:48] + ("…" if len(text) > 48 else "")
        limit = STEP_WORDS if block["step"] else {"answer": ANSWER_WORDS, "explain": EXPLAIN_WORDS}.get(block["part"], BLOCK_WORDS)
        if count > limit:
            errors.append(f'{name}: {count} words in one <{block["tag"]}>, budget {limit}: "{short}"')
        for sentence in SENTENCE_END.split(text):
            if words(sentence) > SENTENCE_WORDS:
                errors.append(f'{name}: sentence of {words(sentence)} words, budget {SENTENCE_WORDS}: "{sentence[:48]}…"')
    if total_budget is not None and total > total_budget:
        errors.append(f"{name}: {total} words of prose, budget {total_budget}. Cut, or split the chapter.")
    return errors


def check_book(book: Path) -> list[str]:
    global scale
    errors: list[str] = []
    cover = book / "index.html"
    lang = re.search(r'<html[^>]*\blang="([\w-]+)"', cover.read_text(encoding="utf-8")) if cover.is_file() else None
    scale = SYLLABLES_PER_WORD.get(lang.group(1), 1.0) if lang else 1.0
    chapters = sorted(p.name for p in book.glob("[0-9][0-9]-*.html"))
    required = ["index.html", "preface.html", "cheatsheet.html", "glossary.html"]
    for name in required + ["book.css", "book.js"]:
        if not (book / name).is_file():
            errors.append(f"{name}: missing")
    if errors:
        return errors

    for name in ("book.css", "book.js"):
        if (book / name).read_bytes() != (TEMPLATE / name).read_bytes():
            errors.append(f"{name}: differs from the shipped file; copy it verbatim from {TEMPLATE}")
    if not CHAPTERS[0] <= len(chapters) <= CHAPTERS[1]:
        errors.append(f"{len(chapters)} chapters; a book has {CHAPTERS[0]} to {CHAPTERS[1]}")
    for position, name in enumerate(chapters, start=1):
        if not name.startswith(f"{position:02d}-"):
            errors.append(f"{name}: chapter numbers must run 01, 02, … with no gap")

    pages = {name: parse(book / name) for name in required + chapters}
    slugs = {page.book for page in pages.values()}
    if len(slugs) != 1 or "" in slugs:
        errors.append(f"every page needs the same <html data-book>; found {sorted(slugs)}")

    for name, page in pages.items():
        if page.assets.count("book.css") != 1:
            errors.append(f"{name}: must link book.css once")
        if [s.get("src") for s in page.scripts] != ["book.js"]:
            errors.append(f"{name}: the only script allowed is <script src=\"book.js\"> in <head>, without defer")
        for dup in sorted({i for i in page.ids if page.ids.count(i) > 1}):
            errors.append(f'{name}: id "{dup}" appears {page.ids.count(dup)} times')
        for href, attrs in page.hrefs:
            if re.match(r"[a-z][a-z0-9+.-]*:", href, re.IGNORECASE):
                continue
            target, _, fragment = href.partition("#")
            target = target or name
            if target not in pages:
                errors.append(f'{name}: link "{href}" matches no page of this book')
            elif fragment and fragment not in pages[target].ids:
                errors.append(f'{name}: link "{href}" matches no id in {target}')
            if "term" in attrs.get("class", "").split():
                if not href.startswith("glossary.html#"):
                    errors.append(f'{name}: term link "{href}" must point into glossary.html')
                if not attrs.get("title"):
                    errors.append(f'{name}: term link "{href}" needs a title with the short definition')
        for number, trace in enumerate(page.traces, start=1):
            label = f"{name}: figure {number}"
            if not trace["named"]:
                errors.append(f'{label}: its <svg> needs role="img" and aria-labelledby')
            if not trace["stepped"]:
                continue
            if not STEPS[0] <= len(trace["steps"]) <= STEPS[1]:
                errors.append(f'{label}: {len(trace["steps"])} steps; a trace has {STEPS[0]} to {STEPS[1]}')
            for step, on in enumerate(trace["steps"], start=1):
                if not on:
                    errors.append(f"{label}: step {step} has no data-on")
                for ref in on:
                    if ref not in trace["ids"]:
                        errors.append(f'{label}: step {step} names "{ref}", which is no id in its <svg>')

    index = pages["index.html"]
    linked = {href.partition("#")[0] for href, _ in index.hrefs}
    for name in ["preface.html"] + chapters + ["cheatsheet.html", "glossary.html"]:
        if name not in linked:
            errors.append(f"index.html: no link to {name}")
    if "thesis" not in index.parts:
        errors.append('index.html: missing data-part="thesis"')
    errors += check_prose("index.html", index, None)

    for name in chapters:
        page = pages[name]
        if not page.is_chapter:
            errors.append(f"{name}: <body> needs data-chapter")
        for part in CHAPTER_PARTS:
            if part not in page.parts:
                errors.append(f'{name}: missing data-part="{part}"')
        if not any(trace["stepped"] for trace in page.traces):
            errors.append(f"{name}: needs one stepped figure (<figure class=\"trace\" data-trace>)")
        if page.aids < 1:
            errors.append(f'{name}: needs one aid in the prose (class "strip", "compare" or "notes"); see illustration.md')
        if page.details < 1:
            errors.append(f"{name}: the predict part needs a <details> question")
        if not SUMMARY_ITEMS[0] <= page.summary_items <= SUMMARY_ITEMS[1]:
            errors.append(f"{name}: {page.summary_items} summary items; write {SUMMARY_ITEMS[0]} to {SUMMARY_ITEMS[1]}")
        if page.source_links < 1:
            errors.append(f"{name}: the sources part needs at least one http(s) link")
        errors += check_prose(name, page, CHAPTER_WORDS)
    if chapters and not any("decision" in pages[name].parts for name in chapters):
        errors.append('no chapter has data-part="decision"; the book must show at least one design decision')

    glossary = pages["glossary.html"]
    for block in glossary.blocks:
        if block["tag"] == "dd" and words(block["text"]) > GLOSSARY_WORDS:
            errors.append(f'glossary.html: definition of {words(block["text"])} words, budget {GLOSSARY_WORDS}: "{block["text"].strip()[:48]}…"')
    if not any(block["tag"] == "dt" for block in glossary.blocks):
        errors.append("glossary.html: no terms")
    errors += check_prose("cheatsheet.html", pages["cheatsheet.html"], CHEATSHEET_WORDS)
    errors += check_prose("preface.html", pages["preface.html"], PREFACE_WORDS)
    return errors


def main() -> int:
    if len(sys.argv) != 2 or not Path(sys.argv[1]).is_dir():
        print(__doc__)
        return 2
    errors = check_book(Path(sys.argv[1]))
    for error in errors:
        print("FAIL", error)
    if not errors:
        print("ok: book is complete and inside every word budget")
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main())
