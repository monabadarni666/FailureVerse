#!/usr/bin/env python3
"""Fail-closed validation for the public, static-only portfolio artifact."""
import json
import re
import struct
from html.parser import HTMLParser
from pathlib import Path, PurePosixPath
from urllib.parse import urlsplit

ROOT = Path(__file__).resolve().parents[1]
SITE = ROOT / "portfolio"
SCREENSHOTS = ("dashboard.png", "intelligence-center.png", "experiment-lab.png", "observability-center.png", "mobile.png")
EXPECTED = {".nojekyll", "index.html", "assets/styles.css", "assets/evidence.js", "assets/site.js", "assets/favicon.png"} | {f"assets/screenshots/{n}" for n in SCREENSHOTS}
GITHUB_LINKS = {"https://github.com/monabadarni666", "https://github.com/monabadarni666/FailureVerse"}


def require(condition, message):
    if not condition:
        raise SystemExit(f"FAIL: {message}")


def png_size(path):
    with path.open("rb") as stream:
        header = stream.read(24)
    require(header[:8] == b"\x89PNG\r\n\x1a\n" and header[12:16] == b"IHDR", f"invalid PNG: {path.name}")
    return struct.unpack(">II", header[16:24])


class PageParser(HTMLParser):
    def __init__(self):
        super().__init__()
        self.ids = set()
        self.references = []
        self.csp = ""
        self.alt_count = 0

    def handle_starttag(self, tag, attrs):
        attributes = dict(attrs)
        if "id" in attributes:
            require(attributes["id"] not in self.ids, f"duplicate ID: {attributes['id']}")
            self.ids.add(attributes["id"])
        require(not any(k.startswith("on") or k == "style" for k in attributes), "inline event handler or style")
        require(tag not in {"iframe", "form", "object", "embed", "input"}, f"unexpected public element: {tag}")
        if tag == "meta" and attributes.get("http-equiv", "").lower() == "content-security-policy":
            self.csp = attributes.get("content", "")
        if tag == "img":
            require(bool(attributes.get("alt")), "image without alt text")
            self.alt_count += 1
        if tag == "script":
            require("src" in attributes, "inline script")
        for key in ("href", "src"):
            if key in attributes:
                self.references.append((tag, attributes[key]))


def validate():
    require(SITE.is_dir() and not SITE.is_symlink(), "portfolio directory missing or symlink")
    paths = list(SITE.rglob("*"))
    require(not any(p.is_symlink() for p in paths), "symlinks forbidden in public artifact")
    actual = {p.relative_to(SITE).as_posix() for p in paths if p.is_file()}
    require(actual == EXPECTED, f"public artifact differs from allowlist: missing={sorted(EXPECTED-actual)}, extra={sorted(actual-EXPECTED)}")
    require(sum(p.stat().st_size for p in paths if p.is_file()) <= 60 * 1024 * 1024, "public artifact too large")
    print("PASS: exact static-only publication allowlist")
    for name in SCREENSHOTS:
        path = SITE / "assets" / "screenshots" / name
        width, height = png_size(path)
        require(320 <= width <= 5000 and 400 <= height <= 20000, f"unexpected screenshot dimensions: {name}")
        require(path.stat().st_size <= 12 * 1024 * 1024, f"screenshot too large: {name}")
    png_size(SITE / "assets/favicon.png")
    print("PASS: five reviewed screenshot files and favicon")
    html = (SITE / "index.html").read_text()
    parser = PageParser()
    parser.feed(html)
    for tag, ref in parser.references:
        if ref.startswith("#"):
            require(ref[1:] in parser.ids, f"broken section link {ref}")
            continue
        parts = urlsplit(ref)
        if parts.scheme or parts.netloc:
            require(tag == "a" and ref in GITHUB_LINKS, f"unexpected external URL: {ref}")
            continue
        require(ref.startswith("./") and ".." not in PurePosixPath(ref).parts and not parts.query and not parts.fragment, f"unsafe or non-relative asset URL: {ref}")
        require(ref[2:] in EXPECTED, f"unknown asset: {ref}")
    require(parser.alt_count == 5, "expected five accessible screenshots")
    require("connect-src 'none'" in parser.csp and "script-src 'self'" in parser.csp, "restrictive CSP required")
    require("does not execute the backend" in html and "Count visualization, not event order" in html, "missing limits disclosure")
    print("PASS: relative asset paths, anchor navigation, CSP and evidence disclosure")
    evidence = (SITE / "assets/evidence.js").read_text().strip()
    prefix = "globalThis.FV_EVIDENCE = "
    require(evidence.startswith(prefix) and evidence.endswith(";"), "evidence.js wrapper invalid")
    data = json.loads(evidence[len(prefix):-1])
    expected = [("baseline", 24, 47.562, 144), ("outage", 14, 43.563, 134), ("latency", 24, 170.583, 144), ("outage_retry", 15, 203.48, 155)]
    observed = [(c["id"], c["successful"], c["p95_ms"], c["spans"]) for c in data["cases"]]
    require(observed == expected and all(c["requests"] == 24 for c in data["cases"]), "archived case facts changed")
    require(data["trace_count"] == sum(c["requests"] for c in data["cases"]) == 96, "trace total")
    require(data["span_count"] == sum(c["spans"] for c in data["cases"]) == 577, "span total")
    require(data["replica_example"] == {"seed": 42, "baseline_successful": 9, "variant_successful": 12, "requests": 12}, "what-if example")
    require(data["scrape_targets"] == 3 and data["grafana_panels"] == 6, "monitoring facts")
    for rel in ("index.html", "assets/site.js", "assets/evidence.js", "assets/styles.css"):
        content = (SITE / rel).read_text()
        require(not re.search(r"FV_DEMO_(?:PASSWORD|DB_PASSWORD)\s*=", content), f"credential assignment in public artifact: {rel}")
    require(not re.search(r"\b(fetch\s*\(|XMLHttpRequest|WebSocket\s*\()", (SITE / "assets/site.js").read_text()), "unexpected network call")
    print("PASS: 96 requests, 577 spans, archived case counts and what-if facts")
    print("===== PHASE 12.7 STATIC PORTFOLIO VALIDATION PASSED =====")


if __name__ == "__main__":
    validate()
