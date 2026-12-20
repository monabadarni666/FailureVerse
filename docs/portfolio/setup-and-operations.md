# Setup and operations

## A. Public portfolio

Visit [the GitHub Pages portfolio](https://monabadarni666.github.io/FailureVerse/). The page contains static screenshots and aggregate replay only. Verify the Pages deployment in repository settings and Actions before claiming its URL is available. Do not enter demo credentials on the public portfolio.

## B. Interactive isolated local demo (recommended for reviewers)

Prerequisites: Git, Python 3, current Docker Engine/Desktop and Compose v2; sufficient CPU, memory and disk for the images. Host port 8180 must be available. Use a fresh checkout or your existing repository; do not overwrite a working checkout or regenerate its database credentials.

For a fresh clone:

```bash
git clone https://github.com/monabadarni666/FailureVerse.git
cd FailureVerse
docker info >/dev/null
if [ ! -f .env.demo ]; then
    bash scripts/demo-init.sh
fi
bash scripts/demo-compose.sh config --quiet
bash scripts/demo-compose.sh up -d --build --wait
python3 -u scripts/demo-check.py
```

Visit `http://127.0.0.1:8180`. The username is `demo`; retrieve the generated demo password from your own private `.env.demo`. Never share the database credential or upload the environment file. On a Mac, you may copy the demo password to your clipboard without printing it:

```bash
awk -F= '$1 == "FV_DEMO_PASSWORD" {print substr($0,index($0,"=")+1)}' .env.demo | tr -d '\n' | pbcopy
```

Enter credentials in a private browser window. The smoke script uses the demo credential locally, seeds a labelled synthetic scenario, verifies authorization, body and origin limits, immutable baseline and what-if analysis, and writes a bounded health benchmark to ignored local reports.

Browser smoke, optional local setup:

```bash
python3 -m venv /tmp/fv-demo-browser
/tmp/fv-demo-browser/bin/python -m pip install playwright==1.66.0
/tmp/fv-demo-browser/bin/python -m playwright install chromium
/tmp/fv-demo-browser/bin/python scripts/demo-browser.py
```

If using Linux and Chromium system libraries are missing, use Playwright's supported `install --with-deps chromium` procedure. On the operator Mac, the above virtual environment was previously used successfully.

Inspect service state and stop only the isolated demo:

```bash
bash scripts/demo-compose.sh ps
bash scripts/demo-compose.sh logs --tail 40
bash scripts/demo-compose.sh down
```

Do not use `down -v` or Docker volume pruning. Preserve the demo DB credential across restarts.

## C. Full local development and real experiment workspace

The development workspace requires a previously initialized Phase 7 setup, including private `.env.phase7`, Go, Node/npm, Python, Docker and the original PostgreSQL Compose configuration. Do **not** copy the demo credentials to it. For initial development database provisioning, read the existing [historical setup and development record](../../PROJECT_HISTORY.md). The isolated demo in section B is the supported fresh-reviewer path.

Stop only previous FailureVerse dev servers listening on 5173/8081, if present, and use the existing launcher:

```bash
bash scripts/phase12-1-start.sh
```

Keep the launcher terminal open. Visit `http://127.0.0.1:5173`. Use Experiment Lab for new real experiments, archive history and compare; use Observability Center for archived traces/logs and current monitoring. The workspace starts Go and the token-protected Python bridge on loopback and does not expose a public lab API.

A second terminal can run the existing smoke check against the latest approved complete reports:

```bash
python3 -u scripts/phase12-1-smoke.py
```

To deliberately execute a **new** synthetic lab suite (not necessary for ordinary demo/review), run the following instead, only when no experiment or CLI run is active:

```bash
python3 -u scripts/phase12-1-smoke.py --run
```

A real suite restarts the Phase 10 lab project and old in-memory Jaeger traces may disappear. Completed archive reports are preserved locally. Finish active jobs before exiting the launcher. Stop explicitly using `bash scripts/phase10-stop.sh` when the Phase 10 monitoring stack is no longer needed. Do not run the standalone lab scripts concurrently with a workspace job. Do not remove unrelated Docker projects or volumes.

More detail: [local application integration](../phase12-1-application-integration.md) and [observability lab](../phase10-observability.md).

## D. Checks and troubleshooting

| Symptom | Safe next step |
| --- | --- |
| Docker API unavailable | Start Docker Desktop; wait for `docker info` to succeed. |
| 401 at demo | Check correct demo vs development port, username `demo`, and existing private credentials. Use a private window. Do not reset the DB password. |
| 403 on demo lab routes | Expected security behavior. Live experiments are development-only. |
| 429 | Respect shared gateway quotas; wait for minute window or investigate the process-level write budget. Do not bypass limits in deployment. |
| Local ports occupied | Inspect the specific process and stop only the intended FailureVerse dev process. |
| No live monitoring | Start/run the local lab in the supported workflow; static portfolio and isolated demo use archived data. |
| Pages asset missing | Validate the portfolio allowlist and run the browser smoke at the actual project subpath. Review Pages Actions. |

Retain sensitive reports privately. Inspect only the relevant FailureVerse service logs; do not paste credentials or raw private data in issues. The public demo/VM profile in the earlier documentation is optional; this selected deployment uses free static hosting, not a public API.
