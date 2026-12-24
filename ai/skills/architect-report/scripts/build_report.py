#!/usr/bin/env python3
"""Build a report page from its body. Standard library only.

    python3 build_report.py --scene scene.js body.html my-report.html
    python3 build_report.py --force my-report.html my-report.html

The first argument is a body fragment, or an existing report whose body stands
between <!-- report:start --> and <!-- report:end -->. The output is that body
inside the current assets/report.html: its head, stylesheet, fonts, inspector
and runtime. So one command also refreshes an old report.

--scene is the scene-art file for the element with data-scene. A report given as
the source keeps the scene it has.

The page title is the first of: --title, a <title> on the first line of the
fragment or in the head of the report, and the text of the h1. The language is
--lang, or that of the report given as the source, or en. An existing output is
kept unless --force is given.
"""

from __future__ import annotations

import argparse
import html
import re
import sys
from pathlib import Path

TEMPLATE = Path(__file__).resolve().parent.parent / "assets" / "report.html"
SCENE_ENGINE = TEMPLATE.parents[2] / "scene-art" / "engine.js"
START = "<!-- report:start -->"
END = "<!-- report:end -->"
TITLE_RE = re.compile(r"<title>(.*?)</title>", re.DOTALL | re.IGNORECASE)
LEADING_TITLE_RE = re.compile(r"\A\s*<title>(.*?)</title>\s*", re.DOTALL | re.IGNORECASE)
BREAK_RE = re.compile(r"<br\b[^>]*>", re.IGNORECASE)
H1_RE = re.compile(r"<h1\b[^>]*>(.*?)</h1>", re.DOTALL | re.IGNORECASE)
TAG_RE = re.compile(r"<[^>]+>")
LANG_RE = re.compile(r"""(<html\b[^>]*?\slang\s*=\s*)(?:"([^"]*)"|'([^']*)'|([^\s"'>]+))""", re.IGNORECASE)
LANG_TAG_RE = re.compile(r"[A-Za-z]{2,3}(?:-[A-Za-z0-9]{1,8})*")
# The template supplies these, so a body that holds one was cut at the wrong place.
PAGE_PART_RE = re.compile(r"<(?:!doctype|html|head|body|script|style)\b|\bdata-inspector\b", re.IGNORECASE)
SCENE_HOST_RE = re.compile(r"<[^>]*\sdata-scene(?=[\s=>])", re.IGNORECASE)
SCENE_RE = re.compile(r"<script data-report-scene>\n(.*?)</script>", re.DOTALL)
SCENE_BLOCK_RE = re.compile(r"  <script data-scene-engine>.*?</script>\n  <script data-report-scene>.*?</script>\n", re.DOTALL)
RUNTIME_TAG = "  <script data-architect-report>"


class BuildError(Exception):
    """The input cannot become a report."""


def split_page(page: str) -> tuple[str, str, str]:
    """The text before, between and after the report markers."""
    if page.count(START) != 1 or page.count(END) != 1 or page.index(START) > page.index(END):
        raise BuildError(f"needs {START} and then {END}, once each, around the body")
    before, rest = page.split(START)
    body, after = rest.split(END)
    return before, body, after


def read_source(source: str) -> tuple[str, str | None, str | None]:
    """The body of a fragment or a report, its title and its language."""
    if START in source or END in source or PAGE_PART_RE.search(source):
        head, body, _ = split_page(source)
        title = TITLE_RE.search(head)
        lang = LANG_RE.search(head)
    else:
        body = source
        title = None
        lang = None
    leading = LEADING_TITLE_RE.match(body)
    if leading:
        body = body[leading.end():]
        title = leading
    part = PAGE_PART_RE.search(body)
    if part:
        raise BuildError(f'the body holds "{part.group()}", which the template supplies')
    if not body.strip():
        raise BuildError("the body is empty")
    return body, title and title[1].strip(), lang and (lang[2] or lang[3] or lang[4])


def title_from_h1(body: str) -> str:
    heading = H1_RE.search(body)
    text = " ".join(TAG_RE.sub("", BREAK_RE.sub(" ", heading[1])).split()) if heading else ""
    if not text:
        raise BuildError("no title: add an h1, start the fragment with <title>, or pass --title")
    return text


def scene_block(scene: str) -> str:
    """The two scripts that draw the scene: the shared engine, then the scene."""
    if "</script" in scene.lower():
        raise BuildError("the scene holds </script, which would end its script early")
    engine = SCENE_ENGINE.read_text(encoding="utf-8")
    return f"  <script data-scene-engine>\n{engine}</script>\n  <script data-report-scene>\n{scene.rstrip()}\n</script>\n"


def build(source: str, template: str, title: str | None = None, lang: str | None = None, scene: str | None = None) -> str:
    """The template with the body, title, language and scene of the source."""
    body, own_title, own_lang = read_source(source)
    own_scene = SCENE_RE.search(source)
    if scene is None and own_scene:
        scene = own_scene[1]
    if bool(scene) != bool(SCENE_HOST_RE.search(body)):
        raise BuildError("a data-scene element and a scene go together: pass --scene, or fix the body")
    lang = lang or own_lang
    if lang and not LANG_TAG_RE.fullmatch(lang):
        raise BuildError(f'"{lang}" is not a language tag, such as en or vi')
    head, _, tail = split_page(template)
    tail = SCENE_BLOCK_RE.sub("", tail, count=1)
    if scene:
        tail = tail.replace(RUNTIME_TAG, scene_block(scene) + RUNTIME_TAG, 1)
    page_title = html.escape(title, quote=False) if title else own_title or title_from_h1(body)
    head = TITLE_RE.sub(lambda _: f"<title>{page_title}</title>", head, count=1)
    if lang:
        head = LANG_RE.sub(lambda match: f'{match[1]}"{lang}"', head, count=1)
    return f"{head}{START}\n{body.strip(chr(10)).rstrip()}\n  {END}{tail}"


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("source", type=Path, help="a body fragment or a report with markers")
    parser.add_argument("output", type=Path, help="the page to write")
    parser.add_argument("--title", help="the page title, as plain text")
    parser.add_argument("--lang", help="the page language, such as vi")
    parser.add_argument("--scene", type=Path, help="the scene-art file for the data-scene element")
    parser.add_argument("--force", action="store_true", help="overwrite the output")
    options = parser.parse_args()

    if options.output.exists() and not options.force:
        print(f"FAIL {options.output} exists; pass --force to overwrite it")
        return 1
    try:
        # utf-8-sig also drops the byte-order mark that some editors write.
        source = options.source.read_text(encoding="utf-8-sig")
        scene = options.scene.read_text(encoding="utf-8") if options.scene else None
        page = build(source, TEMPLATE.read_text(encoding="utf-8"), options.title, options.lang, scene)
    except (BuildError, OSError, UnicodeDecodeError) as error:
        print(f"FAIL {options.source}: {error}")
        return 1
    try:
        options.output.write_text(page, encoding="utf-8")
    except OSError as error:
        print(f"FAIL {options.output}: {error}")
        return 1
    title = TITLE_RE.search(page)
    print(f"OK wrote {options.output}, titled \"{html.unescape(title[1])}\"")
    return 0


if __name__ == "__main__":
    sys.exit(main())
