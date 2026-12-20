#!/usr/bin/env python3
"""Playwright smoke against a local project-subpath or the actual HTTPS Pages URL."""
import argparse
import contextlib
import functools
import http.server
import os
import re
import shutil
import tempfile
import threading
from pathlib import Path
from urllib.parse import urlsplit
from playwright.sync_api import sync_playwright, expect

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "lab/reports/demo/pages"


class QuietHandler(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *args):
        pass


@contextlib.contextmanager
def test_url(url):
    if url:
        parts = urlsplit(url)
        if parts.scheme != "https" or parts.hostname != "monabadarni666.github.io" or parts.path.rstrip("/") != "/FailureVerse" or parts.query or parts.fragment or parts.username or parts.password or parts.port not in (None,443):
            raise SystemExit("Use the actual expected HTTPS project Pages URL")
        yield url.rstrip("/") + "/"
        return
    with tempfile.TemporaryDirectory() as tmp:
        shutil.copytree(ROOT / "portfolio", Path(tmp) / "FailureVerse")
        handler = functools.partial(QuietHandler, directory=tmp)
        with http.server.ThreadingHTTPServer(("127.0.0.1", 0), handler) as server:
            thread = threading.Thread(target=server.serve_forever, daemon=True)
            thread.start()
            try:
                yield f"http://127.0.0.1:{server.server_port}/FailureVerse/"
            finally:
                server.shutdown()
                thread.join()


def run(url, executable):
    OUT.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as p:
        kwargs = {"headless": True}
        if executable:
            kwargs["executable_path"] = executable
        browser = p.chromium.launch(**kwargs)
        desktop = browser.new_context(viewport={"width": 1440, "height": 900}, device_scale_factor=1, reduced_motion="reduce")
        page = desktop.new_page()
        errors, failed, remote = [], [], []
        allowed = urlsplit(url)
        page.on("pageerror", lambda error: errors.append(str(error)))
        page.on("requestfailed", lambda req: failed.append(req.url))
        page.on("response", lambda res: failed.append(f"{res.status} {res.url}") if res.status >= 400 else None)
        page.on("request", lambda req: remote.append(req.url) if (urlsplit(req.url).scheme, urlsplit(req.url).netloc) != (allowed.scheme, allowed.netloc) else None)
        page.goto(url, wait_until="networkidle")
        expect(page.get_by_role("heading", name=re.compile(r"Break systems safely"))).to_be_visible()
        page.get_by_role("navigation", name="Portfolio navigation").get_by_role("link", name="Experiment replay").click()
        expect(page).to_have_url(re.compile(r"#experience$"))
        for case, count, p95, spans in (("baseline", "24/24", "47.562 ms", "144"), ("outage", "14/24", "43.563 ms", "134"), ("latency", "24/24", "170.583 ms", "144"), ("outage_retry", "15/24", "203.480 ms", "155")):
            button = page.locator(f'[data-case="{case}"]')
            button.click()
            expect(button).to_have_attribute("aria-pressed", "true")
            expect(page.locator('[data-case][aria-pressed="true"]')).to_have_count(1)
            expect(page.locator("#success-count")).to_have_text(count)
            expect(page.locator("#p95")).to_have_text(p95)
            expect(page.locator("#span-count")).to_have_text(spans)
            expect(page.locator(".request-tile")).to_have_count(24)
            expect(page.locator(".request-tile.good")).to_have_count(int(count.split("/")[0]))
        page.locator('[data-case="baseline"]').click()
        page.locator("#screens").scroll_into_view_if_needed()
        for image in page.locator("img").all():
            image.scroll_into_view_if_needed()
            expect(image).to_be_visible()
            image.evaluate("(el) => el.decode()")
            assert image.evaluate("(el) => el.naturalWidth > 0"), "broken image"
        page.locator("#run").scroll_into_view_if_needed()
        page.locator("#copy-command").click()
        expect(page.locator("#copy-status")).to_have_text(re.compile(r"Commands (copied|selected)"))
        assert not page.evaluate("document.documentElement.scrollWidth > innerWidth"), "desktop horizontal overflow"
        page.evaluate("window.scrollTo(0,0)")
        page.screenshot(path=str(OUT / "portfolio-desktop.png"), full_page=True, animations="disabled")
        desktop.close()

        mobile = browser.new_context(viewport={"width": 390, "height": 844}, is_mobile=True, has_touch=True, device_scale_factor=1, reduced_motion="reduce")
        small = mobile.new_page()
        small.on("pageerror", lambda error: errors.append(str(error)))
        small.on("requestfailed", lambda req: failed.append(req.url))
        small.on("request", lambda req: remote.append(req.url) if (urlsplit(req.url).scheme, urlsplit(req.url).netloc) != (allowed.scheme, allowed.netloc) else None)
        small.on("response", lambda res: failed.append(f"{res.status} {res.url}") if res.status >= 400 else None)
        small.goto(url, wait_until="networkidle")
        small.locator('[data-case="outage"]').click()
        expect(small.locator("#success-count")).to_have_text("14/24")
        assert not small.evaluate("document.documentElement.scrollWidth > innerWidth"), "mobile horizontal overflow"
        for image in small.locator("img").all():
            image.scroll_into_view_if_needed()
            image.evaluate("(el) => el.decode()")
        small.evaluate("window.scrollTo(0,0)")
        small.screenshot(path=str(OUT / "portfolio-mobile.png"), full_page=True, animations="disabled")
        mobile.close()
        browser.close()
        assert not errors, f"page errors: {errors}"
        assert not failed, f"failed assets: {failed}"
        assert not remote, f"unexpected runtime external requests: {remote}"
    print("PASS: four evidence cases, five screenshots, copied/selected commands, mobile layout and project subpath")
    print("PASS: no page exceptions or failed assets")
    print("===== PHASE 12.7 BROWSER VALIDATION PASSED =====")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--url", help="actual public HTTPS GitHub Pages project site")
    parser.add_argument("--browser-executable", default=os.environ.get("FV_PAGES_CHROMIUM"))
    args = parser.parse_args()
    with test_url(args.url) as address:
        run(address, args.browser_executable)
