"""Run: python3 test_check_report.py"""
from check_report import TEMPLATE, check_contract

good = TEMPLATE.read_text(encoding="utf-8")
assert check_contract(good) == []
assert any("no data-case-pick" in e for e in check_contract(good.replace('data-case="happy"', 'data-case="hapy"', 1)))
assert any("matches no id" in e for e in check_contract(good.replace('id="detail-api"', 'id="detail-x"')))
assert any("appears 2 times" in e for e in check_contract(good.replace('id="st-title"', 'id="ctx-title"')))
assert any("verbatim" in e for e in check_contract(good.replace("read();", "read(); fetch('/x');")))
assert any("fonts" in e for e in check_contract(good.replace('font-display: swap; }', 'font-display: block; }', 1)))
assert any("names no diagram" in e for e in check_contract(good.replace('data-plate="ctx-diagram"', 'data-plate="ctx"')))
assert any("data-fault" in e for e in check_contract(good.replace('data-fault="declined timeout"', 'data-fault="declined slow"')))
assert any("case:number" in e for e in check_contract(good.replace('data-tick="happy:0.4', 'data-tick="happy:fast')))
assert any('"slow"' in e for e in check_contract(good.replace('data-tick="happy:0.4', 'data-tick="slow:0.4')))
print("ok")

# components.html must carry the same stylesheet, fonts and runtime as report.html.
import re
gallery = (TEMPLATE.parent / "components.html").read_text(encoding="utf-8")
for tag, name in (("style", "data-architect-report"), ("style", "data-architect-fonts"), ("script", "data-architect-report")):
    block = re.compile(rf"<{tag} {name}>.*?</{tag}>", re.DOTALL)
    assert block.search(good).group() == block.search(gallery).group(), f"{tag} {name} blocks differ"
print("ok gallery")
