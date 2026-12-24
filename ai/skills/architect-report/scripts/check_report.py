#!/usr/bin/env python3
"""Check an architect-report HTML file. Standard library only.

    python3 check_report.py my-report.html

Checks the case contract (every data-case names a declared case, every case is
drawn and has its own tone, every data-detail names a <details>, ids are unique,
the fault and tick attributes name real cases, the scene draws the same cases,
legends are marked, ticking numbers parse, stat bars and trace values lie on
their scale, every trace row ends in a status word), the hooks the runtime needs
(the case bar and its parts, the boxes around a diagram, the parts of a trace
row), the layout (each section has one rail, no diagram text is under 12px),
that the tones are known, that everything around the body is the
current assets/report.html, and then runs Diagram Design's own self_check.py
and verify_geometry.py on each diagram with the script and the fonts removed.
"""

from __future__ import annotations

import re
import subprocess
import sys
import tempfile
from collections import Counter
from dataclasses import dataclass, field
from html.parser import HTMLParser
from pathlib import Path

SKILL_DIR = Path(__file__).resolve().parent.parent
TEMPLATE = SKILL_DIR / "assets" / "report.html"
SCENE_ENGINE = SKILL_DIR.parent / "scene-art" / "engine.js"
VENDOR = Path.home() / ".dotfiles/ai/vendor/diagram-design/skills/diagram-design"
SCRIPT_RE = re.compile(r"<script\b([^>]*)>(.*?)</script>", re.DOTALL | re.IGNORECASE)
STYLE_TAG_RE = re.compile(r"<style\b", re.IGNORECASE)
STYLE_RE = re.compile(r"<style data-architect-report>.*?</style>", re.DOTALL)
# The fonts are base64 data: URLs, which the vendored gate rejects as CSS loaders.
FONTS_RE = re.compile(r"<style\b[^>]*\bdata-architect-fonts\b[^>]*>.*?</style>", re.DOTALL | re.IGNORECASE)
INSPECTOR_RE = re.compile(r"<aside\b[^>]*\bdata-inspector\b.*?</aside>", re.DOTALL)
SVG_RE = re.compile(r"<svg\b.*?</svg>", re.DOTALL | re.IGNORECASE)
FIGURE_RE = re.compile(r"<figure\b.*?</figure>", re.DOTALL)
# The same numbers as the runtime's numberPattern: commas only between thousands.
NUMBER = r"-?(?:\d+|\d{1,3}(?:,\d{3})+)(?:\.\d+)?"
NUMBER_RE = re.compile(rf"^{NUMBER}$")
TICK_RE = re.compile(rf"^[^\s:]+:{NUMBER}$")
FONT_SIZE_RE = re.compile(r"(?:^|;)\s*font-size:\s*([^;]+)")
PROPERTY_RE = re.compile(r"--([a-z-]+)\s*:\s*([^;\"]+)")
MIN_WIDTH_RE = re.compile(r"min-width:\s*([\d.]+)px")
UNIT_RE = re.compile(r"^(\d+(?:\.\d+)?)(ms|s)$")
REAL_SPEED_RE = re.compile(r"\breal[- ](?:speed|time)\b", re.IGNORECASE)
MARKERS = ("<!-- report:start -->", "<!-- report:end -->")
RUNTIME = "data-architect-report"
ENGINE = "data-scene-engine"
SCENE = "data-report-scene"
SCENE_CASES_RE = re.compile(r"\bcases:\s*\{(.*?)\}", re.DOTALL)
SCENE_CASE_RE = re.compile(r"""(?:^|,)\s*['"]?([\w-]+)['"]?\s*:""")
REBUILD = "rebuild the page with scripts/build_report.py"
# The runtime plays an axis of this length at real speed; it slows a shorter one and compresses a longer one.
REAL_SPEED_MS = (1800, 3000)
SVG_MIN_WIDTH = 960
MIN_DIAGRAM_TEXT = 12
OUTCOME_LENGTH = 16
TONES = ("mint", "red", "gold", "sky", "pink", "paper")
TRACE_ROW_PARTS = {"trace-name", "trace-span", "trace-time"}
VOID_TAGS = {"area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "source", "track", "wbr"}


def blank(match: re.Match[str]) -> str:
    """Remove a block but keep its line count, so reported line numbers stay true."""
    return "\n" * match.group().count("\n")


def scripts(source: str) -> dict[str, list[str]]:
    """Bodies of every <script> by its attributes, whitespace-normalised."""
    found: dict[str, list[str]] = {}
    for name, body in SCRIPT_RE.findall(source):
        found.setdefault(name.strip(), []).append(" ".join(body.split()))
    return found


def properties(style: str) -> dict[str, str]:
    """The custom properties set in a style attribute."""
    return {name: value.strip() for name, value in PROPERTY_RE.findall(style)}


def number(value: str | None) -> float | None:
    """The number a CSS value holds, or None."""
    try:
        return float(value or "")
    except ValueError:
        return None


@dataclass
class Trace:
    """The custom properties of an ol.trace, its spans and its axis labels."""

    values: dict[str, str]
    spans: list[dict[str, str]] = field(default_factory=list)
    labels: list[dict[str, str]] = field(default_factory=list)
    budget_labelled: bool = False
    outcomes: list[str] = field(default_factory=list)
    rows: list[set[str]] = field(default_factory=list)  # the TRACE_ROW_PARTS each row holds


@dataclass
class StatBar:
    """The custom properties of a .stat-bar and the .stat-value it draws."""

    values: dict[str, str]
    authored: str
    tick: str


@dataclass
class Element:
    tag: str
    attrs: dict[str, str]
    text: str = ""  # its own text, without the text of its children

    @property
    def classes(self) -> list[str]:
        return self.attrs.get("class", "").split()

    @property
    def font_size(self) -> str | None:
        inline = FONT_SIZE_RE.search(self.attrs.get("style", ""))
        return inline[1].strip() if inline else self.attrs.get("font-size")


class Report(HTMLParser):
    def __init__(self) -> None:
        super().__init__()
        self.open: list[Element] = []
        self.declared: list[str] = []
        self.tones: dict[str, str] = {}  # case id: tone of the dot in its button
        self.used: list[tuple[str, bool]] = []  # (case id, inside an svg)
        self.svg_tags: list[str] = []  # each data-case value inside an svg
        self.details: list[str] = []
        self.ids: dict[str, list[str]] = {}  # id: the tag of each element that has it
        self.unscrolled_svgs = 0
        self.bars = 0
        self.bar_parts: Counter[str] = Counter()
        self.unknown_tones: set[str] = set()
        self.moved_groups = 0
        self.cases_in_traces = 0
        self.svg_ids: list[str] = []
        self.svg_widths: list[tuple[str, float, float]] = []  # (id, viewBox width, min-width)
        self.unmarked_legends = 0
        self.scenes = 0
        self.faults: list[str] = []
        self.ticks: list[tuple[str, str]] = []  # (data-tick, authored text)
        self.traces: list[Trace] = []
        self.stat: tuple[str, str] | None = None  # (authored text, data-tick) of the stat being read
        self.stat_bars: list[StatBar] = []
        self.svg_text: list[tuple[str, str]] = []  # (text, its font size)
        self.section_rails: list[int] = []  # the rails in each section of <main>

    def inside(self, *, tag: str = "", attr: str = "", css_class: str = "") -> Element | None:
        """The nearest open element with this tag, attribute or class."""
        for element in reversed(self.open):
            if element.tag == tag or attr in element.attrs or css_class in element.classes:
                return element
        return None

    def handle_starttag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        element = Element(tag, {name: value or "" for name, value in attrs})
        values = element.attrs
        if tag == "svg" and not self.inside(tag="svg"):
            self.read_svg(values)
        if "id" in values:
            self.ids.setdefault(values["id"], []).append(tag)
        self.scenes += "data-scene" in values
        if "data-fault" in values:
            self.faults += values["data-fault"].split()
        if values.get("data-case-pick"):
            self.declared.append(values["data-case-pick"])
        if "data-case" in values:
            in_svg = self.inside(tag="svg") is not None
            self.used += [(case, in_svg) for case in values["data-case"].split()]
            if in_svg:
                self.svg_tags.append(values["data-case"])
            if "trace" in element.classes or self.inside(css_class="trace"):
                self.cases_in_traces += 1
        if "data-detail" in values:
            self.details.append(values["data-detail"])
        if "stat-label" in element.classes:
            self.stat = None
        if "stat-bar" in element.classes:
            self.stat_bars.append(StatBar(properties(values.get("style", "")), *(self.stat or ("", ""))))
        if values.get("data-tone", "paper") not in TONES:
            self.unknown_tones.add(values["data-tone"])
        self.read_case_bar(element)
        self.read_transform(element)
        self.read_section(element)
        button = self.inside(attr="data-case-pick")
        if button and "dot" in element.classes:
            self.tones[button.attrs["data-case-pick"]] = values.get("data-tone", "")
        self.read_trace(element)
        if tag not in VOID_TAGS:
            self.open.append(element)

    def read_case_bar(self, element: Element) -> None:
        if "data-casebar" in element.attrs:
            self.bars += 1
        if not self.inside(attr="data-casebar"):
            return
        if "data-case-compare" in element.attrs:
            self.bar_parts["compare"] += 1
        if "data-case-pick" in element.attrs:
            self.bar_parts["case" if element.attrs["data-case-pick"] else "all"] += 1

    def read_transform(self, element: Element) -> None:
        """Count the tagged groups whose raw coordinates a transform moves."""
        tagged = any(name in element.attrs for name in ("data-case", "data-detail", "data-fault"))
        if tagged and self.inside(tag="svg"):
            self.moved_groups += "transform" in element.attrs or self.inside(attr="transform") is not None

    def read_section(self, element: Element) -> None:
        parent = self.open[-1] if self.open else None
        if element.tag == "section" and parent and parent.tag == "main" and "hero" not in element.classes:
            self.section_rails.append(0)
        if "rail" in element.classes and parent and "section" in parent.classes and self.section_rails:
            self.section_rails[-1] += 1

    def read_svg(self, values: dict[str, str]) -> None:
        figure = self.inside(tag="figure")
        parent = self.open[-1] if self.open else None
        if not (figure and "diagram" in figure.classes and parent and "diagram-scroll" in parent.classes):
            self.unscrolled_svgs += 1
        name = values.get("id", "")
        if name:
            self.svg_ids.append(name)
        box = values.get("viewbox", "").split()
        inline = MIN_WIDTH_RE.search(values.get("style", ""))
        if len(box) == 4:
            self.svg_widths.append((name, float(box[2]), float(inline[1]) if inline else SVG_MIN_WIDTH))

    def read_trace(self, element: Element) -> None:
        style = properties(element.attrs.get("style", ""))
        if "trace" in element.classes:
            self.traces.append(Trace(style))
        elif self.inside(css_class="trace"):
            if element.tag == "li":
                self.traces[-1].rows.append(set())
            elif self.traces[-1].rows:
                self.traces[-1].rows[-1] |= TRACE_ROW_PARTS & set(element.classes)
            if "trace-span" in element.classes:
                self.traces[-1].spans.append(style)
            elif "trace-time" in element.classes:
                self.traces[-1].outcomes.append(element.attrs.get("data-outcome", "").strip())
            elif "trace-budget" in element.classes:
                self.traces[-1].budget_labelled = True
            elif self.inside(css_class="trace-axis"):
                self.traces[-1].labels.append(style)

    def handle_startendtag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        self.handle_starttag(tag, attrs)
        if tag not in VOID_TAGS:
            self.handle_endtag(tag)

    def handle_data(self, data: str) -> None:
        if self.open:
            self.open[-1].text += data
        if data.strip() and self.inside(tag="text"):
            size = next((element.font_size for element in reversed(self.open) if element.font_size), "16")
            self.svg_text.append((data.strip(), size))
        if data.strip() == "LEGEND" and self.inside(tag="svg") and not self.inside(attr="data-legend"):
            self.unmarked_legends += 1

    def handle_endtag(self, tag: str) -> None:
        if not self.inside(tag=tag):
            return
        # A browser closes an open child, such as an li, together with its parent.
        while True:
            element = self.open.pop()
            if "data-tick" in element.attrs:
                self.ticks.append((element.attrs["data-tick"], element.text.strip()))
            if "stat-value" in element.classes:
                self.stat = (element.text.strip(), element.attrs.get("data-tick", ""))
            if element.tag == tag:
                return


def check_cases(report: Report) -> list[str]:
    errors = []
    if len(report.declared) < 2:
        errors.append("declare at least two cases with data-case-pick; one case needs no switcher")
    for case, count in Counter(report.declared).items():
        if count > 1:
            errors.append(f'case "{case}" is declared {count} times')
    for case in sorted({case for case, _ in report.used} - set(report.declared)):
        errors.append(f'data-case="{case}" has no data-case-pick button')
    drawn = {case for case, in_svg in report.used if in_svg}
    for case in report.declared:
        if case not in drawn:
            errors.append(f'case "{case}" tags nothing inside a diagram')
        if not report.tones.get(case):
            errors.append(f'the button of case "{case}" needs a .dot with a data-tone')
    for tone, count in Counter(filter(None, report.tones.values())).items():
        if count > 1:
            errors.append(f'tone "{tone}" keys {count} cases; give each case its own')
    for tag in sorted(set(report.svg_tags)):
        if len(report.declared) > 1 and set(tag.split()) >= set(report.declared):
            errors.append(f'data-case="{tag}" in a diagram names every case; leave a shared part untagged')
    for case in sorted(set(report.faults) - set(report.declared)):
        errors.append(f'data-fault="{case}" has no data-case-pick button')
    if report.cases_in_traces:
        errors.append("data-case on a trace row or list would show a part of a run; put it on the <figure> around the trace")
    return errors


def check_hooks(report: Report) -> list[str]:
    """The elements the runtime looks for."""
    errors = []
    if report.bars != 1:
        errors.append(f"the page needs one element with data-casebar, not {report.bars}")
    if report.bar_parts["compare"] != 1:
        errors.append("the case bar needs one <select data-case-compare>")
    if report.bar_parts["all"] != 1:
        errors.append('the case bar needs one All cases button with data-case-pick=""')
    if report.bar_parts["case"] != len(report.declared):
        errors.append("every data-case-pick button belongs in the element with data-casebar")
    if report.unscrolled_svgs:
        errors.append(f'{report.unscrolled_svgs} <svg> not directly in a <div class="diagram-scroll"> in a <figure class="diagram">')
    if report.moved_groups:
        errors.append(f"{report.moved_groups} tagged group(s) moved by a transform; write the final coordinates")
    for tone in sorted(report.unknown_tones):
        errors.append(f'data-tone="{tone}" is not one of {", ".join(TONES)}')
    return errors


def check_references(report: Report) -> list[str]:
    errors = []
    for target in report.details:
        if target not in report.ids:
            errors.append(f'data-detail="{target}" matches no id')
        elif report.ids[target][0] != "details":
            errors.append(f'data-detail="{target}" names a <{report.ids[target][0]}>; it must name a <details>')
    for name, tags in report.ids.items():
        if len(tags) > 1:
            errors.append(f'id "{name}" appears {len(tags)} times; prefix ids with the diagram slug')
    if report.unmarked_legends:
        errors.append(f"{report.unmarked_legends} legend(s) outside a <g data-legend>; their arrows would join every case's route")
    for name, width, shown in report.svg_widths:
        if width != shown:
            errors.append(f'svg "{name}" is {width:g} wide but shown from {shown:g}px; set style="min-width: {width:g}px" on it')
    return errors


def check_ticks(report: Report) -> list[str]:
    errors = []
    for tick, authored in report.ticks:
        pairs = tick.split()
        if not pairs or not all(TICK_RE.match(pair) for pair in pairs):
            errors.append(f'data-tick="{tick}" must be case:number pairs, such as "happy:0.4 timeout:3.2"')
        for case in sorted({pair.split(":")[0] for pair in pairs} - set(report.declared)):
            errors.append(f'data-tick names "{case}", which has no data-case-pick button')
        if not NUMBER_RE.match(authored):
            errors.append(f'"{authored}" cannot tick; write a plain number, such as 48, 3.2 or 48,000, and put the unit in <small>')
    return errors


def check_layout(report: Report) -> list[str]:
    errors = []
    wrong = sum(rails != 1 for rails in report.section_rails)
    if wrong:
        errors.append(f"{wrong} section(s) of <main> are not a .section with its heading in a .rail, one for each section")
    for text, size in report.svg_text:
        value = number(size.removesuffix("px"))
        if value is None:
            errors.append(f'diagram text "{text}" has font-size "{size}"; write a number')
        elif value < MIN_DIAGRAM_TEXT:
            errors.append(f'diagram text "{text}" is {value:g}px; the smallest is {MIN_DIAGRAM_TEXT}px')
    return errors


def check_scene(source: str, report: Report) -> list[str]:
    """One scene for one host, on the current engine, with the report's cases."""
    own = scripts(source)
    scenes = own.get(SCENE, [])
    if not report.scenes and not scenes and ENGINE not in own:
        return []
    if report.scenes != 1 or len(scenes) != 1:
        return [f"a report has one data-scene element and one scene, not {report.scenes} and {len(scenes)}; {REBUILD}"]
    errors = []
    if own.get(ENGINE) != [" ".join(SCENE_ENGINE.read_text(encoding="utf-8").split())]:
        errors.append(f"the scene engine differs from scene-art/engine.js; {REBUILD}")
    cases = SCENE_CASES_RE.search(scenes[0])
    drawn = SCENE_CASE_RE.findall(cases[1]) if cases else []
    if sorted(drawn) != sorted(report.declared):
        errors.append(f"the scene draws {', '.join(drawn) or 'no case'}; the case bar has {', '.join(report.declared)}")
    return errors


def check_stat_bar(bar: StatBar) -> list[str]:
    value, budget, scale = (number(bar.values.get(name)) for name in ("value", "budget", "scale"))
    if value is None or budget is None or not scale or scale <= 0:
        return ["a .stat-bar needs --value, --budget and --scale as plain numbers"]
    errors = []
    if number(bar.authored.replace(",", "")) != value:
        errors.append(f'the .stat-bar shows {value:g} but the .stat-value before it says "{bar.authored}"')
    ticks = [number(pair.split(":")[-1].replace(",", "")) for pair in bar.tick.split()]
    for shown in (value, budget, *ticks):
        if shown is not None and not 0 <= shown <= scale:
            errors.append(f"the .stat-bar draws {shown:g}, outside its --scale of 0 to {scale:g}")
    return errors


def check_trace(trace: Trace) -> list[str]:
    total = number(trace.values.get("total"))
    if not total or total <= 0:
        return ["a .trace needs --total, the length of its axis"]
    errors = []
    if "unit" in trace.values and not UNIT_RE.match(trace.values["unit"]):
        errors.append(f'trace --unit "{trace.values["unit"]}" must be a time, such as 1ms, 1s or 60s')
    for span in trace.spans:
        start = number(span.get("from"))
        length = number(span.get("len"))
        if start is None or length is None or start < 0 or length < 0 or start + length > total:
            errors.append(f"trace span --from: {span.get('from')}; --len: {span.get('len')} must lie between 0 and --total {total:g}")
    for outcome in trace.outcomes:
        if not 0 < len(outcome) <= OUTCOME_LENGTH:
            errors.append(f'every .trace-time needs data-outcome, a status word of 1 to {OUTCOME_LENGTH} characters, not "{outcome}"')
    for row in trace.rows:
        missing = TRACE_ROW_PARTS - row
        if "trace-span" in row and missing:
            errors.append(f"a trace row with a .trace-span needs a .{' and a .'.join(sorted(missing))}")
    for label in trace.labels:
        at = number(label.get("at"))
        if at is None or not 0 <= at <= total:
            errors.append(f"every .trace-axis label needs --at, its value between 0 and --total {total:g}")
            break
    budget = number(trace.values.get("budget"))
    if "budget" in trace.values and (budget is None or not 0 <= budget <= total):
        errors.append(f"trace --budget must lie between 0 and --total {total:g}")
    if ("budget" in trace.values) != trace.budget_labelled:
        errors.append("a trace budget needs both --budget on the list and a first row with a .trace-budget label")
    return errors


def check_replay_caption(figure: str) -> list[str]:
    """Only an axis the reader can follow replays at real speed."""
    report = Report()
    report.feed(figure)
    if not REAL_SPEED_RE.search(figure):
        return []
    for trace in report.traces:
        total = number(trace.values.get("total"))
        unit = UNIT_RE.match(trace.values.get("unit", "1ms"))
        if not total or not unit:
            continue
        length = total * float(unit[1]) * (1000 if unit[2] == "s" else 1)
        if not REAL_SPEED_MS[0] <= length <= REAL_SPEED_MS[1]:
            return ["only a trace with an axis of 1.8 to 3 s replays at real speed; do not caption this one so"]
    return []


def check_page(source: str) -> list[str]:
    """Everything around the body belongs to the template."""
    errors = []
    template = TEMPLATE.read_text(encoding="utf-8")
    positions = [source.find(marker) for marker in MARKERS]
    if [source.count(marker) for marker in MARKERS] != [1, 1] or positions[0] > positions[1]:
        errors.append(f"the body must stand between {MARKERS[0]} and {MARKERS[1]}")
    own = scripts(source)
    if own.get(RUNTIME) != scripts(template)[RUNTIME]:
        errors.append(f"the runtime must be copied verbatim from assets/report.html; {REBUILD}")
    if set(own) - {RUNTIME, ENGINE, SCENE}:
        errors.append("the page may hold only the runtime, the scene engine and one scene as scripts")
    if STYLE_RE.findall(source) != STYLE_RE.findall(template):
        errors.append(f"the <style data-architect-report> block differs from assets/report.html; {REBUILD}")
    if len(STYLE_TAG_RE.findall(source)) != len(STYLE_TAG_RE.findall(template)):
        errors.append("the body adds a <style>; use the template's components and the values in skin.md")
    if FONTS_RE.findall(source) != FONTS_RE.findall(template):
        errors.append(f"the <style data-architect-fonts> block must be copied verbatim from assets/report.html; {REBUILD}")
    if INSPECTOR_RE.findall(source) != INSPECTOR_RE.findall(template):
        errors.append(f"the inspector is missing or changed; {REBUILD}")
    return errors


def check_contract(source: str) -> list[str]:
    report = Report()
    report.feed(source)
    errors = check_cases(report) + check_hooks(report) + check_references(report) + check_layout(report)
    errors += check_ticks(report) + check_scene(source, report)
    for bar in report.stat_bars:
        errors += check_stat_bar(bar)
    for trace in report.traces:
        errors += check_trace(trace)
    for figure in FIGURE_RE.findall(source):
        errors += check_replay_caption(figure)
    return errors + check_page(source)


def check_diagrams(source: str) -> bool:
    """Run the vendored Diagram Design gates, which allow no script of ours."""
    if not VENDOR.is_dir():
        print(f"FAIL Diagram Design is not vendored at {VENDOR}")
        return False
    source = FONTS_RE.sub(blank, SCRIPT_RE.sub(blank, source))
    diagrams = list(SVG_RE.finditer(source))
    ok = bool(diagrams)
    if not diagrams:
        print("FAIL the report has no diagram")
    with tempfile.TemporaryDirectory() as folder:
        # The gates read a file as one canvas, so each diagram is checked alone.
        for number, diagram in enumerate(diagrams, start=1):
            alone = SVG_RE.sub(lambda other: other.group() if other.start() == diagram.start() else blank(other), source)
            page = Path(folder) / f"diagram-{number}.html"
            page.write_text(alone, encoding="utf-8")
            for gate in ("self_check.py", "verify_geometry.py"):
                result = subprocess.run(
                    [sys.executable, "-I", str(VENDOR / "scripts" / gate), str(page)],
                    capture_output=True, text=True, check=False,
                )
                print(f"--- diagram {number}, {gate}\n{(result.stdout + result.stderr).strip()}")
                ok = ok and result.returncode == 0
    return ok


def main() -> int:
    if len(sys.argv) != 2:
        print(__doc__)
        return 2
    source = Path(sys.argv[1]).read_text(encoding="utf-8")
    errors = check_contract(source)
    for error in errors:
        print(f"FAIL {error}")
    diagrams_ok = check_diagrams(source)
    if errors or not diagrams_ok:
        return 1
    print("OK case contract and diagram gates pass")
    return 0


if __name__ == "__main__":
    sys.exit(main())
