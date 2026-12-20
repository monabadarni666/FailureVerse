#!/usr/bin/env python3
"""Documentation checks; does not start containers, modify data, or deploy."""
import hashlib
import json
import re
import struct
import subprocess
from pathlib import Path
from urllib.parse import unquote, urlsplit

ROOT = Path(__file__).resolve().parents[1]
DOCS = ROOT / "docs/portfolio"
TEXT = {
    "project-brief.md", "architecture.md", "experiments.md",
    "setup-and-operations.md", "api-reference.md", "validation.md",
    "demo-script.md", "career-materials.md",
}
DIAGRAMS = {"system-architecture", "simulation-flow", "observability-flow"}
EXPECTED = TEXT | {"evidence.json", "history-provenance.json"} | {
    f"diagrams/{name}.{ext}" for name in DIAGRAMS for ext in ("dot", "png")
}
LINK = re.compile(r"!?\[[^\]\n]+\]\(([^)\s]+)(?:\s+[\"'][^)]*[\"'])?\)")
SCREENSHOTS = {"dashboard.png", "intelligence-center.png", "experiment-lab.png", "observability-center.png", "mobile.png"}


def require(condition, message):
    if not condition:
        raise SystemExit(f"FAIL: {message}")


def sha256(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def git(*args):
    return subprocess.run(["git", *args], cwd=ROOT, text=True, capture_output=True)


def validate():
    require(DOCS.is_dir() and not DOCS.is_symlink(), "docs/portfolio must be a regular directory")
    paths = list(DOCS.rglob("*"))
    require(not any(p.is_symlink() for p in paths), "unexpected symlink in documentation")
    actual = {p.relative_to(DOCS).as_posix() for p in paths if p.is_file()}
    require(actual == EXPECTED, f"documentation set mismatch: missing={sorted(EXPECTED-actual)}, extra={sorted(actual-EXPECTED)}")
    require((ROOT / "docs/phase12-8-portfolio.md").is_file(), "phase guide missing")
    print("PASS: complete Phase 12.8 documentation inventory")

    history = ROOT / "PROJECT_HISTORY.md"
    provenance = json.loads((DOCS / "history-provenance.json").read_text())
    require(history.is_file() and not history.is_symlink(), "historical README missing")
    require(provenance.get("source_path") == "README.md" and provenance.get("archived_path") == "PROJECT_HISTORY.md", "history provenance paths")
    require(re.fullmatch(r"[0-9a-f]{40,64}", provenance["source_head"]) is not None, "source commit missing")
    require(sha256(history) == provenance["source_sha256"], "historical README differs from original bytes")
    result = subprocess.run(["git", "show", provenance["source_head"] + ":README.md"], cwd=ROOT, capture_output=True)
    require(result.returncode == 0 and hashlib.sha256(result.stdout).hexdigest() == provenance["source_sha256"], "original README not verified against recorded Git commit")
    print("PASS: exact previous README preserved and verified against Git history")

    docs_to_check = [ROOT / "README.md", ROOT / "docs/phase12-8-portfolio.md"] + [DOCS / name for name in sorted(TEXT)]
    link_count = 0
    for doc in docs_to_check:
        body = doc.read_text()
        require(not re.search(r"FV_DEMO_(?:PASSWORD|DB_PASSWORD)\s*=", body), f"credential assignment in {doc.name}")
        for ref in LINK.findall(body):
            parts = urlsplit(ref)
            if parts.scheme or parts.netloc or ref.startswith("#"):
                continue
            target = (doc.parent / unquote(parts.path)).resolve()
            require(target.is_relative_to(ROOT.resolve()) and target.exists(), f"broken/unsafe relative link {ref!r} in {doc.relative_to(ROOT)}")
            link_count += 1
        require(not any(line.endswith((" ", "\t")) for line in body.splitlines()), f"trailing whitespace in new doc: {doc.name}")
    print(f"PASS: {link_count} local documentation and image links resolve")

    for name in DIAGRAMS:
        png = DOCS / "diagrams" / f"{name}.png"
        header = png.read_bytes()[:24]
        require(len(header) == 24 and header[:8] == b"\x89PNG\r\n\x1a\n" and header[12:16] == b"IHDR", f"invalid PNG {png.name}")
        width, height = struct.unpack(">II", header[16:24])
        require(900 <= width <= 5000 and 600 <= height <= 5000, f"unexpected diagram dimensions {png.name}")
        require((DOCS / "diagrams" / f"{name}.dot").read_text().startswith("digraph FailureVerse"), f"missing editable diagram source {name}")
    for name in SCREENSHOTS:
        path = ROOT / "portfolio/assets/screenshots" / name
        require(path.is_file() and not path.is_symlink(), f"existing approved screenshot missing: {name}")
    print("PASS: three rendered architecture diagrams, editable sources and five existing screenshots")

    evidence = json.loads((DOCS / "evidence.json").read_text())
    src = (ROOT / "portfolio/assets/evidence.js").read_text().strip()
    prefix = "globalThis.FV_EVIDENCE = "
    require(src.startswith(prefix) and src.endswith(";"), "unexpected existing portfolio evidence format")
    current = json.loads(src[len(prefix):-1])
    require(evidence["archive"] == current, "documentation evidence differs from selected public archive")
    observed = [(c["id"], c["requests"], c["successful"], c["p95_ms"], c["spans"]) for c in current["cases"]]
    require(observed == [
        ("baseline", 24, 24, 47.562, 144),
        ("outage", 24, 14, 43.563, 134),
        ("latency", 24, 24, 170.583, 144),
        ("outage_retry", 24, 15, 203.48, 155),
    ], "recorded four-case results changed")
    require(sum(c["requests"] for c in current["cases"]) == current["trace_count"] == 96, "trace count")
    require(sum(c["spans"] for c in current["cases"]) == current["span_count"] == 577, "span count")
    require(current["scrape_targets"] == 3 and current["grafana_panels"] == 6, "monitoring evidence")
    require(current["replica_example"] == {"seed": 42, "baseline_successful": 9, "variant_successful": 12, "requests": 12}, "seeded example")
    benchmark = evidence["health_example"]
    require((benchmark["endpoint"], benchmark["requests"], benchmark["concurrency"]) == ("GET /health", 30, 2), "benchmark context")
    require("not simulation throughput" in benchmark["scope"], "benchmark limit")
    experiments = (DOCS / "experiments.md").read_text()
    for p95 in ("47.562", "43.563", "170.583", "203.480", "1.876395", "5.246750", "846.834677"):
        require(p95 in experiments, f"measurement missing from experiment narrative: {p95}")
    for info in ("96", "577", "9/12", "12/12"):
        require(info in (ROOT / "README.md").read_text(), f"README evidence missing: {info}")
    print("PASS: archive evidence matches public data; scoped benchmark and seeded what-if retained")

    required = [
        "backend/internal/intelligence/engine.go", "backend/cmd/demogateway/main.go",
        "lab/workspace.py", "deploy/compose.demo.yaml", "portfolio/index.html",
        ".github/workflows/failureverse-ci.yml", ".github/workflows/failureverse-pages.yml",
        "scripts/demo-check.py", "scripts/demo-browser.py",
        "scripts/phase12-7-pages-browser.py", "scripts/phase12-7-pages-validate.py",
    ]
    for name in required:
        require((ROOT / name).is_file(), f"previous implementation path missing: {name}")
    require(git("check-ignore", "-q", ".env.demo").returncode == 0, ".env.demo must be ignored")
    require(git("check-ignore", "-q", "lab/reports/demo/benchmark.json").returncode == 0, "demo reports must be ignored")
    require(not git("ls-files", "--", ".env.demo", ".env.phase7").stdout.strip(), "private env file is tracked")
    print("PASS: existing app/Pages file presence and ignored demo credentials/reports")
    print("===== PHASE 12.8 DOCUMENTATION VALIDATION PASSED =====")


if __name__ == "__main__":
    validate()
