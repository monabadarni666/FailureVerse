# Production-style hosted demo (Phase 12.3–12.8)

The public-facing demo is intentionally a separate, password-gated workspace. It contains synthetic simulation data in its own PostgreSQL volume, and no developer database or local experiment logs. The local lab, Docker bridge, Toxiproxy and monitoring admin APIs are not part of the hosted deployment. Experiment and Observability pages show a clearly labelled aggregate snapshot of the actual 14 Dec 2026 local run, not live hosted measurements. The simulator and what-if engine are real and interactive.

## 12.3 Security model

All static pages and allowed API routes require one strong demo credential; there are no individual accounts, per-user data isolation or anonymous access. Share credentials privately only with trusted reviewers. The gateway rejects unlisted routes, lab routes, non-JSON mutations, wrong Origin and oversized requests; applies headers, a global 300 requests/minute allowance, 24 POST/minute and 500 POST attempts per gateway process, with a four-request API concurrency cap. Limits are shared by reviewers, reset on process restart, and are not distributed rate limiting or a durable storage quota. Do not treat the demo as hardened multi-tenant SaaS. The database and backend have no host port; credentials are generated into ignored `.env.demo` mode 600. Local HTTP is loopback only. Use HTTPS on the internet. No Docker socket is mounted. Container image tags and CI major action tags should be reviewed/pinned by digest/SHA for stronger supply-chain reproducibility.

## 12.4–12.6 local validation

Stop the previous development workspace using Ctrl+C in its own terminal. Keep Docker Desktop on. From the repo:

```sh
bash scripts/phase12-final-validate.sh
python3 -m venv /tmp/fv-demo-browser
/tmp/fv-demo-browser/bin/python -m pip install playwright==1.66.0
/tmp/fv-demo-browser/bin/python -m playwright install chromium
/tmp/fv-demo-browser/bin/python scripts/demo-browser.py
```

Open http://127.0.0.1:8180 with credentials from `.env.demo`. Browser screenshots and a measured health endpoint benchmark are saved under ignored `lab/reports/demo/`. They are not simulation throughput benchmarks or proof of WCAG compliance. Review screenshots, test keyboard focus and contrast manually, and test an interactive what-if. `bash scripts/demo-compose.sh down` stops only this separate demo project, preserving its named database volume. Do not use `down -v`. The existing Phase 12.1 local workspace remains usable via its original start script.

The GitHub Actions workflow runs Go, Python, frontend tests, audit, builds the demo and executes API and Chromium smoke checks. It does not deploy automatically. Verify the actual Actions run after push.

## 12.7 hosted deployment (manual, after tests and approval)

Prerequisites: Linux VM with Docker Engine + Compose v2 and Git/Python 3; public DNS hostname you control pointing to the VM; inbound TCP 80/443, SSH restricted to your IP; no 8080/8081/5432/8180 or lab ports opened. A VM and DNS may cost money. No provider/account is chosen or provisioned here. Use a fresh repo and database, never copy `.env.phase7` or local data. On VM:

```sh
git clone https://github.com/monabadarni666/FailureVerse.git
cd FailureVerse
bash scripts/demo-init.sh YOUR_REAL_DNS_HOSTNAME
bash scripts/demo-compose.sh --profile public up -d --build --wait
python3 -u scripts/demo-check.py
```

Caddy obtains and renews TLS certificates when public DNS/ports are correct. `YOUR_REAL_DNS_HOSTNAME` is a placeholder, not an existing URL. Wait for actual HTTPS availability and run the smoke check, then verify unauthenticated requests get 401, lab routes return 403, and the UI works on a second device. Share URL and demo credentials separately. No passwords in README, screenshots, issue reports, shell transcripts or Git. VM logs: `bash scripts/demo-compose.sh --profile public logs --tail 50`. Keep VM OS/images patched and review disk usage. Do not publish until tests and risk review pass.

Back up demo database (optional; contains synthetic data): `bash scripts/demo-compose.sh exec -T db pg_dump -U fv_demo -d fv_demo -Fc > demo-backup.dump`. Stop public demo with `bash scripts/demo-compose.sh --profile public down` (without -v). Update via reviewed Git commit, rebuild and rerun checks; no auto deployment. Backup real local PostgreSQL separately before deleting local data.

## 12.8 portfolio evidence

Verified on the original Mac: 96 real HTTP request traces, 577 spans, 3 healthy scrape targets, six Grafana panels; the measured experiment cases produced 24/24, 14/24, 24/24 and 15/24 successes. The corresponding nominal simulations matched those counts; timing is not equivalent. A deterministic seed-42 payment outage simulation went from 9/12 to 12/12 successes with independent replica. These results apply to the specific experiments only.

After the cloud check succeeds, add the real HTTPS URL (no credentials) and screenshots approved for sharing to the main README. Add the measured benchmark with hardware/location and test scope. Record a short demo: dashboard → architecture → failure scenario → simulation replay → what-if → archived experiment evidence. Preserve reports locally or in a private backup. Do not claim live cloud lab, production-grade multi-tenancy or full accessibility certification. Mark Phase 12 complete only after CI, browser, public deployment and portfolio checks actually pass.
