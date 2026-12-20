# Phase 12.7 — Free public portfolio via GitHub Pages

## Scope

This is a static portfolio, not a publicly hosted copy of the simulator.
It contains only HTML, CSS, JavaScript, archived aggregate evidence and five
locally generated screenshots reviewed by the owner. The real Go/React/Python
application, PostgreSQL, experiment services and observability stack remain local.
No AWS resources, paid hosting, custom domain, login form or public backend are
required.

The existing demo's GitHub Actions validation succeeded for commit `eb7e741`
(run 50665864765), as reported by the owner. The four case records are from
the 14 December 2026 experiment output (96 correlated traces, 577 spans,
3 healthy scrape targets, 6 Grafana panels). Successful request counts:
24/24 baseline, 14/24 outage, 24/24 latency, 15/24 outage-with-retry.
P95 is measured among successful requests, not end-to-end throughput.
The seed-42 what-if case is 9/12 vs 12/12 with an independent replica.
The displayed colored request tiles portray counts, not actual event ordering.

## Installation and publication

Review all five files in `lab/reports/demo/screenshots/` before installation.
Only screenshots from the synthetic, isolated demo may be published. Regenerate
with the existing `scripts/demo-browser.py` if necessary. Do not publish
screenshots containing credentials, personal or private project data.

The installer copies only new repository files and reviewed screenshots.
It refuses dirty worktrees, existing destination paths and unapproved
screenshots. It never changes Docker, databases, environment files, app
source or existing CI workflow.

Run:

    python3 scripts/phase12-7-pages-validate.py
    /tmp/fv-demo-browser/bin/python scripts/phase12-7-pages-browser.py

The browser test runs a loopback server under the `/FailureVerse/` path to
match the GitHub Pages project URL. Output screenshots are generated in ignored
`lab/reports/demo/pages/` (verify ignore rules before Git operations).

In GitHub repository Settings → Pages, choose GitHub Actions as the Build and
deployment source. Confirm the repository is already public (GitHub Free
supports Pages on public repositories); do not change visibility if it contains
material not intended for public access. The Pages workflow validates the
allowlist and browser behavior, then uploads only the `portfolio/` directory.
Its deploy job requires the main branch and the github-pages environment.

Publish after reviewing changes:

    git add portfolio .github/workflows/failureverse-pages.yml \
        scripts/phase12-7-pages-validate.py \
        scripts/phase12-7-pages-browser.py \
        docs/phase12-7-github-pages.md
    git diff --cached --check
    git commit -m "feat: publish free FailureVerse portfolio via GitHub Pages"
    git push origin main

Verify GitHub Actions for both the existing CI and the Pages workflow. The
expected default Pages project URL is
`https://monabadarni666.github.io/FailureVerse/`. Do not claim the URL is live
until Pages settings and the actual deployed site confirm it.

Run external browser smoke after successful deployment:

    /tmp/fv-demo-browser/bin/python scripts/phase12-7-pages-browser.py \
        --url https://monabadarni666.github.io/FailureVerse/

Review desktop and mobile appearance, keyboard navigation, screenshot privacy,
and test in a second browser. Accessibility smoke checks are not WCAG certification.
After verification add the actual public portfolio link to the main README.
The free public GitHub Pages URL is the deliverable; no custom domain is needed.

## Boundaries

Static replay is an educational visualization of archived aggregates and not
a live simulation engine or live telemetry. The page includes no analytics or collection code, and no runtime backend requests are made. GitHub may process hosting access logs. Code and evidence are available locally.
Hosting quota and repository visibility depend on GitHub's terms. Workflows use
official GitHub Actions major versions and a pinned Playwright Python version;
for stricter supply-chain reproducibility review and pin actions to commit SHAs.
