#!/usr/bin/env python3
"""Check the feature specs in a docs folder. Exit 1 on any error.

Usage:
  python3 check_spec.py DOCS [--tests DIR ...] [--contract-cmd "CMD {}"]
  python3 check_spec.py --selftest

A feature is docs/specs/<feature>/spec.md (with scenarios.feature when it exists), or a
`### <feature>` under `## Specs` in docs/README.md at level 1. Per feature:
  - it has criteria (ORDER-001); their ids are unique across all features, and invariant ids (INV1)
    within one;
  - every criterion has a `Check:` line under it: a type from CHECK_TYPES with the command
    that proves it in backticks, or `sign-off:` with what a person judges;
  - every scenario has a tag, every criterion tag names a defined criterion, scenario names are unique;
  - every criterion of type test has at least one scenario;
  - every relative link resolves;
  - with --tests: every scenario name and every INV id appears in a test file under DIR
    (names compared case-insensitively, any run of non-letters and non-digits read as one separator).
Contracts in docs/specs/contracts/ must name openapi, asyncapi or arazzo at the top; with
--contract-cmd each is run through the project's validator ({} is the path) and must exit 0.
"""
import argparse
import re
import shlex
import subprocess
import sys
import tempfile
from pathlib import Path

REQ_DEF_RE = re.compile(r"^\s*[-*]\s+\**([A-Z][A-Z0-9]+-\d{3})\**(?:\s*\([^)\n]*\))?\**:(.*(?:\n(?!\s*(?:[-*]\s|\d+\.\s|#|$)).*)*)", re.M)
CHECK_RE = re.compile(r"^\s+Check:[ \t]*([\w-]*)(.*)$", re.M)
CHECK_TYPES = ("test", "property", "contract", "schema", "budget", "scan")
INV_DEF_RE = re.compile(r"^\s*(?:[-*]|\d+\.|\|)?\s*\**(INV\d+)\b", re.M)
FENCE_RE = re.compile(r"^```(?:gherkin|feature)\s*\n(.*?)^```", re.M | re.S)
LINK_RE = re.compile(r"\]\(([^)\s#]+)(?:#[^)\s]*)?\)|`([^`\s]+/[^`\s]+\.(?:md|feature|ya?ml|json))`")
SCENARIO_RE = re.compile(r"^\s*(Scenario(?: Outline| Template)?|Example):\s*(.+?)\s*$")
CONTRACT_KEY_RE = re.compile(r'^\s*"?(openapi|asyncapi|arazzo)"?\s*:', re.M)
TEST_SUFFIXES = {".py", ".go", ".ts", ".tsx", ".js", ".jsx", ".mjs", ".php", ".java", ".kt", ".rb", ".rs", ".cs", ".feature"}


def norm(s):
    return "_" + re.sub(r"[^a-z0-9]+", "_", s.lower()).strip("_") + "_"


def scenarios(gherkin):
    """Yield (name, tags) for each scenario; Feature and Rule tags are inherited."""
    inherited, pending = {"feature": set(), "rule": set()}, set()
    for line in gherkin.splitlines():
        s = line.strip()
        if s.startswith("@"):
            pending |= set(re.findall(r"@[^\s@]+", s))
        elif s.startswith("Feature:"):
            inherited = {"feature": pending, "rule": set()}
            pending = set()
        elif s.startswith("Rule:"):
            inherited["rule"] = pending
            pending = set()
        elif s.startswith("Examples:") or s.startswith("Scenarios:"):
            pending = set()
        else:
            m = SCENARIO_RE.match(line)
            if m:
                yield m.group(2), pending | inherited["feature"] | inherited["rule"]
                pending = set()


def features(docs):
    """Yield (name, files, text) for each feature spec."""
    specs = docs / "specs"
    for spec in sorted(specs.glob("*/spec.md")) if specs.is_dir() else []:
        files = [spec] + [f for f in [spec.parent / "scenarios.feature"] if f.is_file()]
        yield spec.parent.name, files, files
    readme = docs / "README.md"
    if readme.is_file():
        m = re.search(r"^## Specs\s*$(.*?)(?=^## |\Z)", readme.read_text(), re.M | re.S)
        for part in re.split(r"^### ", m.group(1), flags=re.M)[1:] if m else []:
            name, _, body = part.partition("\n")
            yield name.strip(), [readme], body


def check_line(body):
    """Return (type, error) for the text of one criterion."""
    found = CHECK_RE.findall(body)
    if len(found) != 1:
        return None, "has more than one `Check:` line" if found else "has no `Check:` line"
    kind, rest = found[0]
    if kind == "sign-off":
        return kind, None if re.match(r":\s*\S", rest) else "sign-off does not say what a person judges"
    if kind not in CHECK_TYPES:
        return kind, f"unknown check type `{kind}`, use {', '.join(CHECK_TYPES)} or sign-off"
    return kind, None if re.fullmatch(r"\s*`[^`]*[^`\s][^`]*`\s*", rest) else f"check `{kind}` names no command in backticks"


def check_feature(name, files, source, tests_text, root):
    errs, where = [], f"{name}"
    if isinstance(source, str):
        texts = {files[0]: source}
    else:
        texts = {f: f.read_text() for f in source}
    gherkin, prose = "", ""
    for f, t in texts.items():
        if f.suffix == ".feature":
            gherkin += t + "\n"
        else:
            gherkin += "\n".join(FENCE_RE.findall(t)) + "\n"
            prose += FENCE_RE.sub("", t)
    reqs = REQ_DEF_RE.findall(prose)
    invariants = INV_DEF_RE.findall(prose)
    if not reqs:
        errs.append(f"{where}: has no criterion such as `- ORDER-001: ...`")
    for label, ids in (("criterion", [i for i, _ in reqs]), ("invariant", invariants)):
        for d in sorted({i for i in ids if ids.count(i) > 1}):
            errs.append(f"{where}: {label} {d} is defined more than once")
    criteria, need_scenario = {i for i, _ in reqs}, set()
    for i, body in reqs:
        kind, err = check_line(body)
        if err:
            errs.append(f"{where}: {i} {err}")
        if kind == "test":
            need_scenario.add(i)
    covered, names = set(), []
    for sname, tags in scenarios(gherkin):
        names.append(sname)
        if not tags:
            errs.append(f"{where}: scenario \"{sname}\" has no tag")
        for t in tags:
            m = re.fullmatch(r"@([A-Z][A-Z0-9]+-\d{3})", t)
            if m and m.group(1) not in criteria:
                errs.append(f"{where}: scenario \"{sname}\" is tagged {t}, but no {m.group(1)} is defined")
            elif m:
                covered.add(m.group(1))
        if tests_text is not None and norm(sname) not in tests_text:
            errs.append(f"{where}: scenario \"{sname}\" has no test with its name")
    for d in sorted({n for n in names if names.count(n) > 1}):
        errs.append(f"{where}: scenario name \"{d}\" is used more than once")
    for a in sorted(need_scenario - covered):
        errs.append(f"{where}: {a} has no scenario tagged @{a}")
    if tests_text is not None:
        for i in sorted(set(invariants), key=lambda x: int(x[3:])):
            if norm(i) not in tests_text:
                errs.append(f"{where}: {i} has no test that names it")
    for f, t in texts.items():
        for a, b in LINK_RE.findall(t):
            target = a or b
            if re.match(r"^[a-z]+:", target) or "<" in target:
                continue
            if not any((base / target).exists() for base in (f.parent, root)):
                errs.append(f"{where}: link {target} in {f.name} does not resolve")
    return errs, criteria


def check_contracts(docs, cmd):
    errs, warns = [], []
    folder = docs / "specs" / "contracts"
    files = sorted(p for p in folder.rglob("*") if p.suffix in {".yaml", ".yml", ".json"}) if folder.is_dir() else []
    for p in files:
        rel = p.relative_to(docs)
        if not CONTRACT_KEY_RE.search(p.read_text()):
            errs.append(f"contract {rel}: names no openapi, asyncapi or arazzo version")
        if cmd:
            r = subprocess.run(shlex.split(cmd.replace("{}", shlex.quote(str(p)))), capture_output=True, text=True)
            if r.returncode:
                tail = (r.stdout + r.stderr).strip().splitlines()[-1:] or [""]
                errs.append(f"contract {rel}: validator exited {r.returncode}: {tail[0]}")
    if files and not cmd:
        warns.append(f"{len(files)} contracts not validated: pass --contract-cmd with the project's validator")
    return errs, warns


def read_tests(dirs):
    if not dirs:
        return None
    parts = [p.read_text(errors="ignore") for d in dirs for p in Path(d).rglob("*")
             if p.is_file() and p.suffix in TEST_SUFFIXES]
    return "".join(norm(t) for t in parts)


def check(docs, tests=None, cmd=None):
    errs, n_feat, n_crit, owner = [], 0, 0, {}
    tests_text = read_tests(tests)
    for name, files, source in features(docs):
        e, ids = check_feature(name, files, source, tests_text, docs.parent)
        errs += e
        for i in sorted(ids):
            if owner.setdefault(i, name) != name:
                errs.append(f"{i} is defined in {owner[i]} and {name}")
        n_feat += 1
        n_crit += len(ids)
    ce, warns = check_contracts(docs, cmd)
    return errs + ce, warns, n_feat, n_crit


SPEC = """---
type: Feature Spec
title: Import
---

# Import

- ORDER-001: An order from the shop is imported once.
  Check: test `pytest -k imported`
- ORDER-002: A duplicate order is rejected.
  Check: test `pytest -k duplicate`
- INV1: An order is never imported twice.

Contract: [orders](../contracts/orders.yaml), also `docs/specs/contracts/orders.yaml`.

```gherkin
Feature: Import
  @ORDER-001
  Scenario: An order is imported
    Given an order
  @ORDER-002
  Scenario: A duplicate order is rejected
    Given an imported order
```
"""
TESTS = """def test_an_order_is_imported(): ...
def test_a_duplicate_order_is_rejected(): ...
@given(orders())  # INV1
def test_never_twice(o): ...
"""


def selftest():
    def run(spec=SPEC, tests=TESTS, feature=None, contract="openapi: 3.1.0\n", cmd=None, readme=None):
        with tempfile.TemporaryDirectory() as d:
            docs = Path(d) / "docs"
            (docs / "specs/import").mkdir(parents=True)
            (docs / "specs/contracts").mkdir()
            (docs / "specs/contracts/orders.yaml").write_text(contract)
            (docs / "specs/import/spec.md").write_text(spec)
            if feature:
                (docs / "specs/import/scenarios.feature").write_text(feature)
            if readme:
                (docs / "README.md").write_text(readme)
            (Path(d) / "tests").mkdir()
            (Path(d) / "tests/test_import.py").write_text(tests or "")
            return check(docs, [Path(d) / "tests"] if tests is not None else None, cmd)

    errs, warns, n, k = run()
    assert (errs, n, k) == ([], 1, 2), errs
    assert any("not validated" in w for w in warns), warns
    cases = [
        (dict(spec=SPEC.replace("  @ORDER-002\n", "")), "has no tag"),
        (dict(spec=SPEC.replace("  @ORDER-002\n", "  @ORDER-009\n")), "no ORDER-009 is defined"),
        (dict(spec=SPEC.replace("  @ORDER-002\n", "  @smoke\n")), "ORDER-002 has no scenario"),
        (dict(spec=SPEC.replace("A duplicate order is rejected\n    Given", "An order is imported\n    Given")),
         "used more than once"),
        (dict(spec=SPEC.replace("- ORDER-002:", "- ORDER-001:")), "ORDER-001 is defined more than once"),
        (dict(spec=SPEC.replace("orders.yaml", "missing.yaml")), "does not resolve"),
        (dict(spec=SPEC + "See `docs/specs/contracts/gone.yaml`.\n"), "docs/specs/contracts/gone.yaml"),
        (dict(tests="def test_an_order_is_imported(): ...\n# INV1"), "has no test with its name"),
        (dict(tests=TESTS.replace("INV1", "")), "INV1 has no test"),
        (dict(spec="# Import\n\n- The import works.\n"), "has no criterion"),
        (dict(contract="title: orders\n"), "names no openapi"),
        (dict(cmd="false {}"), "validator exited 1"),
    ]
    for kw, expect in cases:
        errs, _, _, _ = run(**kw)
        assert any(expect in e for e in errs), (expect, errs)
    errs, warns, _, _ = run(cmd="true {}")
    assert errs == [] and warns == [], (errs, warns)
    errs, _, _, _ = run(tests=None)
    assert errs == [], errs
    feature = "@ORDER-002\nFeature: Import\n  Scenario: A duplicate order is rejected\n    Given x\n"
    errs, _, _, _ = run(spec=SPEC.split("```gherkin")[0], feature=feature)
    assert errs == ["import: ORDER-001 has no scenario tagged @ORDER-001"], errs
    no_scenario = "- ORDER-003 (BR1): The list loads fast.\n  Check: {}\n- INV1:"
    for check_line in ("budget `make budget`", "sign-off: the owner compares it with the design"):
        errs, _, _, _ = run(spec=SPEC.replace("- INV1:", no_scenario.format(check_line)))
        assert errs == [], errs
    for check_line, expect in [
        ("test `pytest -k fast`", "ORDER-003 has no scenario"),
        ("magic `x`", "unknown check type `magic`"),
        ("budget", "names no command"),
        ("budget ` `", "names no command"),
        ("sign-off", "does not say what a person judges"),
    ]:
        errs, _, _, _ = run(spec=SPEC.replace("- INV1:", no_scenario.format(check_line)))
        assert any(expect in e for e in errs), (expect, errs)
    errs, _, _, _ = run(spec=SPEC.replace("  Check: test `pytest -k imported`\n", ""))
    assert errs == ["import: ORDER-001 has no `Check:` line"], errs
    errs, _, _, _ = run(spec=SPEC.replace("@ORDER-002", "@ORDER-009"))
    assert any("no ORDER-009 is defined" in e for e in errs), errs
    other = "# P\n\n## Specs\n\n### Other\n\n- ORDER-001: x.\n  Check: sign-off: the owner reads it\n"
    errs, _, _, _ = run(spec=SPEC, readme=other)
    assert errs == ["ORDER-001 is defined in import and Other"], errs
    errs, _, _, _ = run(spec=SPEC + "\n- G-001: who pays?\n- SHA-256 is the hash.\n")
    assert errs == [], errs
    readme = "# P\n\n## Specs\n\n### Login\n\n- LOGIN-001: Logs in.\n  Check: test `pytest -k login`\n\n## Open questions\n"
    errs, _, n, _ = run(readme=readme)
    assert n == 2 and errs == ["Login: LOGIN-001 has no scenario tagged @LOGIN-001"], (n, errs)
    print("selftest passed")


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("docs", nargs="?")
    ap.add_argument("--tests", action="append")
    ap.add_argument("--contract-cmd")
    ap.add_argument("--selftest", action="store_true")
    a = ap.parse_args()
    if a.selftest:
        return selftest()
    if not a.docs or not Path(a.docs).is_dir():
        ap.error("DOCS must be a folder")
    errs, warns, n, k = check(Path(a.docs).resolve(), a.tests, a.contract_cmd)
    for e in errs:
        print("ERROR", e)
    for w in warns:
        print("warn ", w)
    print(f"{n} features, {k} criteria, {len(errs)} errors, {len(warns)} warnings")
    return 1 if errs else 0


if __name__ == "__main__":
    sys.exit(main())
