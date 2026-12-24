"""Run: python3 test_check_report.py"""
import re
import subprocess
import sys
import tempfile
from pathlib import Path

from build_report import SCENE_RE, BuildError, build, split_page
from check_report import TEMPLATE, check_contract

good = TEMPLATE.read_text(encoding="utf-8")
assert check_contract(good) == []


def rejects(old: str, new: str, message: str, count: int = -1) -> None:
    """Changing the template this way must be reported with this message."""
    assert old in good, f"the template no longer holds {old!r}"
    errors = check_contract(good.replace(old, new, count))
    assert any(message in error for error in errors), (message, errors)


# Cases and references.
rejects('data-case="happy"', 'data-case="hapy"', "no data-case-pick", 1)
rejects('data-case="happy timeout"', 'data-case="happy declined timeout"', "names every case", 1)
rejects('class="dot" data-tone="gold"', 'class="dot" data-tone="red"', 'tone "red" keys 2 cases', 1)
rejects('<span class="dot" data-tone="mint" aria-hidden="true"></span>Happy', "Happy", "needs a .dot", 1)
rejects('id="detail-api"', 'id="detail-x"', "matches no id")
rejects('id="st-title"', 'id="ctx-title"', "appears 2 times")
rejects('<details open id="detail-api">', '<div id="detail-api">', "it must name a <details>")
rejects("<figure data-scene ", "<figure ", "one data-scene element and one scene")
rejects("const smallestLabel = 10;", "const smallestLabel = 9;", "scene engine differs")
rejects("cases: { timeout:", "cases: { slow:", "the scene draws slow")
rejects("<script data-report-scene>", '<script data-report-scene src="x">', "may hold only")
rejects('data-fault="timeout"', 'data-fault="slow"', "data-fault")
rejects("<g data-legend>", "<g>", "data-legend", 1)
rejects('viewBox="0 0 960 340"', 'viewBox="0 0 1200 340"', "min-width: 1200px")

# Hooks the runtime needs.
rejects(" data-casebar", "", "needs one element with data-casebar")
rejects("<select data-case-compare>", "<select>", "data-case-compare")
rejects('data-case-pick=""', "", "All cases button")
rejects('<div class="diagram-scroll">', "<div>", "diagram-scroll", 1)
rejects('<figure class="diagram">', "<figure>", 'figure class="diagram"', 1)
rejects('<g data-case="declined">', '<g data-case="declined" transform="translate(4 0)">', "moved by a transform", 1)
rejects("<g data-detail=", '<g transform="translate(4 0)"><g data-detail=', "moved by a transform", 1)
rejects('data-tone="pink" style', 'data-tone="orange" style', "is not one of")
rejects('<div class="shell">', '<style>p { color: red }</style><div class="shell">', "adds a <style>")
rejects('<span class="trace-name">POST /checkout</span>', "", "needs a .trace-name")
rejects('<span class="trace-time" data-outcome="pending">3.2 s</span>', "", "needs a .trace-time")
rejects('<li><span class="trace-name">POST', '<li data-case="timeout"><span class="trace-name">POST', "put it on the <figure>")
rejects('<ol class="trace"', '<ol data-case="timeout" class="trace"', "put it on the <figure>")
assert check_contract(good.replace('<figure>\n            <ol class="trace"', '<figure data-case="timeout">\n            <ol class="trace"')) == []

# Layout and diagram text.
two_rails = good.replace('<div class="rail">', '<div class="rail"></div><div class="rail">', 1)
assert any("one for each section" in error for error in check_contract(two_rails))
# A section with two rails must not hide one with none.
head, _, tail = two_rails.rpartition('<div class="rail">')
assert any("one for each section" in error for error in check_contract(f"{head}<div>{tail}"))
rejects('<div class="rail">', "<div>", "in a .rail", 1)
rejects('<section class="section"', '<section class="flow"', "in a .rail", 1)
rejects('font-size="12"', 'font-size="11"', "the smallest is 12px", 1)
rejects('font-size="12"', 'style="font-size: 9px"', "the smallest is 12px", 1)
rejects('font-size="12"', 'font-size="small"', "write a number", 1)

# Weights.

# Ticking numbers.
BAR = "--value: 3.2; --budget: 3; --scale: 4"
TICK = 'data-tick="happy:0.4 declined:0.3 timeout:3.2">3.2<'
rejects('data-tick="happy:0.4', 'data-tick="happy:fast', "case:number")
rejects('data-tick="happy:0.4', 'data-tick="slow:0.4', '"slow"')
rejects(TICK, TICK.replace(">3.2<", ">~3.2<"), "cannot tick")
rejects(TICK, TICK.replace(">3.2<", ">48,00<"), "cannot tick")
for written in ("48", "48,000", "1,250.5"):
    plain = written.replace(",", "")
    page = good.replace(TICK, f'data-tick="happy:1.2 timeout:{written}">{written}<')
    page = page.replace(BAR, f"--value: {plain}; --budget: 3; --scale: {plain}")
    assert check_contract(page) == [], written

# Stat bars.
rejects(BAR, "--value: 3.2; --budget: 3", "plain numbers")
rejects(BAR, "--value: 3; --budget: 3; --scale: 4", 'says "3.2"')
rejects(BAR, "--value: 3.2; --budget: 5; --scale: 4", "draws 5, outside")
rejects(BAR, "--value: 3.2; --budget: 3; --scale: 3.1", "draws 3.2, outside")
rejects("timeout:3.2", "timeout:9", "draws 9, outside")

# Traces.
LIST = 'class="trace" style="--total: 4000"'
rejects("--from: 0; --len: 3200", "--from: 0; --len: 4200", "must lie between 0 and --total")
rejects('<span style="--at: 1000">', "<span>", "needs --at")
rejects(LIST, 'class="trace"', "needs --total")
rejects(LIST, 'class="trace" style="--total: 4000; --unit: minutes"', "--unit")
rejects(LIST, 'class="trace" style="--total: 4000; --budget: 3000"', "both --budget")
rejects("compressed to 3 seconds", "at its real speed", "real speed")
rejects(' data-outcome="timed out"', "", "needs data-outcome")
rejects('data-outcome="timed out"', 'data-outcome="gave up after three seconds"', "1 to 16 characters")
BUDGET_ROW = '<li aria-hidden="true"><span></span><span class="trace-budget">3 s budget</span><span></span></li>'
page = re.sub(rf'<ol {LIST}([^>]*)>', rf'<ol class="trace" style="--total: 4000; --budget: 3000"\1>{BUDGET_ROW}', good)
assert check_contract(page) == []
for unit, allowed in (("0.5ms", True), ("0.1ms", False)):
    page = good.replace(LIST, f'class="trace" style="--total: 4000; --unit: {unit}"').replace("compressed to 3 seconds", "at its real speed")
    assert (check_contract(page) == []) == allowed, unit

# Everything around the body comes from the template.
rejects("read();", "read(); fetch('/x');", "verbatim")
rejects("font-display: swap; }", "font-display: block; }", "data-architect-fonts", 1)
rejects("--dim: 0.3;", "--dim: 0.5;", "data-architect-report")
rejects("data-inspector-body", "data-inspector-text", "inspector is missing")
rejects("<!-- report:end -->", "", "must stand between")

# A remark hides outside its case; a table cell and a figure stay.
hide = re.search(r":not\(svg \*, th, td, figure\)\.is-off \{([^}]*)\}", good)
assert hide and "display: none !important" in hide[1]
print("ok")

# components.html is built from the same template.
gallery = (TEMPLATE.parent / "components.html").read_text(encoding="utf-8")
assert build(gallery, good) == gallery, "rebuild components.html with build_report.py"
print("ok gallery")

# build_report.py
_, body, _ = split_page(good)
assert build(good, good) == good
scene = SCENE_RE.search(good)[1]
assert build(body, good, title="Checkout payment flow: architecture report", scene=scene) == good
assert "<title>Only a timeout leaves work behind</title>" in build(body, good, scene=scene)
assert "<title>Mine &amp; yours</title>" in build(f"<title>Mine &amp; yours</title>\n{body}", good, scene=scene)
assert "<title>a &lt; b</title>" in build(body, good, title="a < b", scene=scene)
assert '<html lang="vi">' in build(good.replace('<html lang="en">', '<html lang="vi">'), good)
for written in ("lang='vi'", "lang=vi", 'class="x" lang="vi"'):
    assert '<html lang="vi">' in build(good.replace('lang="en"', written), good), written
assert '<html lang="vi">' in build(body, good, lang="vi", scene=scene)
assert '<html lang="en">' in build(good.replace('lang="en"', 'lang="vi"'), good, lang="en")
assert "<title>Two lines here</title>" in build("<h1>Two lines<br>here</h1>", good)
plain = build("<h1>No picture</h1>", good)
assert "data-report-scene" not in plain and "data-scene-engine" not in plain
assert "ink.label" in build(good, plain)
for page, art in ((body, None), ("<h1>No host</h1>", scene), (body, "</script>")):
    try:
        build(page, good, scene=art)
    except BuildError:
        continue
    raise AssertionError(f"built {page[:40]!r} with scene {art and art[:20]!r}")
scene_css = (TEMPLATE.parents[2] / "scene-art" / "scene.css").read_text(encoding="utf-8")
assert scene_css in good, "paste scene-art/scene.css into the stylesheet of report.html"
stale = good.replace("--dim: 0.3;", "--dim: 0.5;").replace("read();", "read(1);")
assert build(stale, good) == good
for lang in ('vi" onload="x', "english please"):
    try:
        build(body, good, lang=lang, scene=scene)
    except BuildError:
        continue
    raise AssertionError(f"built with lang {lang!r}")
for broken in (good.replace("<!-- report:start -->", ""), f"{body}<script>1</script>", "<p>No heading</p>", ""):
    try:
        build(broken, good)
    except BuildError:
        continue
    raise AssertionError(f"built from {broken[:40]!r}")

with tempfile.TemporaryDirectory() as folder:
    out = Path(folder) / "out.html"
    command = [sys.executable, str(Path(__file__).with_name("build_report.py")), str(TEMPLATE), str(out)]
    assert subprocess.run(command, capture_output=True, check=False).returncode == 0
    out.write_text("mine", encoding="utf-8")
    assert subprocess.run(command, capture_output=True, check=False).returncode == 1
    assert out.read_text(encoding="utf-8") == "mine"
    assert subprocess.run([*command, "--force"], capture_output=True, check=False).returncode == 0
    assert out.read_text(encoding="utf-8") == good

    marked = Path(folder) / "marked.html"
    marked.write_text("<h1>A title</h1>", encoding="utf-8-sig")
    command[2:] = [str(marked), str(out), "--force", "--lang", "vi"]
    assert subprocess.run(command, capture_output=True, check=False).returncode == 0
    assert "\ufeff" not in out.read_text(encoding="utf-8")
    assert '<html lang="vi">' in out.read_text(encoding="utf-8")
    latin = Path(folder) / "latin.html"
    latin.write_bytes("<h1>Café</h1>".encode("latin-1"))
    for source, output in ((latin, out), (marked, Path(folder) / "missing" / "out.html")):
        command[2:] = [str(source), str(output), "--force"]
        result = subprocess.run(command, capture_output=True, text=True, check=False)
        assert result.returncode == 1 and result.stdout.startswith("FAIL ") and not result.stderr, result
print("ok build")
