# FailureVerse

**Distributed systems resilience simulator, controlled HTTP experiment lab, and evidence-based what-if analysis.**

[Visit the public portfolio](https://monabadarni666.github.io/FailureVerse/) · [Run the application locally](#run-the-local-demo) · [Architecture](docs/portfolio/architecture.md) · [Measured evidence](docs/portfolio/experiments.md)

![FailureVerse dashboard captured from the isolated local demo](portfolio/assets/screenshots/dashboard.png)

FailureVerse is a portfolio project by **Mona Badarni**. It connects three different approaches to resilience engineering: a seeded discrete-event simulation, real failure experiments against synthetic services, and explainable recommendations evaluated against an immutable baseline.

The simulation makes failure scenarios repeatable; the lab supplies measured HTTP and observability evidence; the intelligence engine proposes and tests bounded hypotheses. These are complementary tools, not an attempt to predict production availability.

## What you can do

- Model service dependencies, capacities, queues, workloads and fault scenarios.
- Execute reproducible seeded simulations, inspect metrics and replay events, and compare stored runs.
- Evaluate bounded what-if changes such as retries, circuit breakers or an independent replica.
- Run a separate local HTTP lab with controlled payment outages and injected latency, trace requests across services, and correlate structured logs and metrics.
- Explore recorded comparisons and approved screenshots in the public, static GitHub Pages portfolio.

## System architecture

![Three isolated environments: public static portfolio, local demo and full local development workspace](docs/portfolio/diagrams/system-architecture.png)

| Environment | Purpose | Entry point |
| --- | --- | --- |
| Public portfolio | Read-only static showcase and archived aggregate comparisons | [GitHub Pages](https://monabadarni666.github.io/FailureVerse/) |
| Local isolated demo | Interactive simulator, analysis and archived lab evidence; synthetic data; password-gated | `http://127.0.0.1:8180` |
| Full local workspace | Development, real HTTP experiments and monitoring | `http://127.0.0.1:5173` |

The public portfolio is static. It does **not** host the Go API, PostgreSQL, live experiment endpoints, or monitoring dashboards. The complete application runs locally, and the lab is opt-in and loopback-only. No paid cloud backend is required for the selected portfolio deployment.

## Evidence from the documented experiments

The archived synthetic HTTP experiment on 14 December 2026 yielded **96 correlated request traces**, **577 spans**, **3 healthy scrape targets**, and **6 Grafana panels**.

| Measured case | Successful requests | Success rate | Successful-request P95 |
| --- | ---: | ---: | ---: |
| Baseline | 24/24 | 100.00% | 47.562 ms |
| Payment outage | 14/24 | 58.33% | 43.563 ms |
| Injected latency | 24/24 | 100.00% | 170.583 ms |
| Outage + retry | 15/24 | 62.50% | 203.480 ms |

The P95 metric includes successful requests only. The lower outage P95 does not mean that outages improve performance. Corresponding nominal simulations matched the success counts for these four cases; virtual time and wall-clock latency are not equivalent.

In a separate seed-42 outage simulation, adding an independent leaf replica changed the outcome from **9/12 to 12/12** successful requests while preserving the baseline. This is one controlled example, not a universal guarantee. The recommendation engine is heuristic, not a trained ML predictor.

[Experiment methodology, measurements and limitations](docs/portfolio/experiments.md)

## Run the local demo

Prerequisites: Git, Python 3, Docker Desktop or Docker Engine, recent Docker Compose v2, and available loopback port 8180. The application images build the Go backend and React frontend; a separate PostgreSQL container stores synthetic data.

For a fresh clone:

```bash
git clone https://github.com/monabadarni666/FailureVerse.git
cd FailureVerse
if [ ! -f .env.demo ]; then
    bash scripts/demo-init.sh
fi
bash scripts/demo-compose.sh up -d --build --wait
python3 -u scripts/demo-check.py
```

Open `http://127.0.0.1:8180` using the username `demo` and the private generated password stored in ignored `.env.demo`. Keep the credential private; never commit it. The smoke test seeds the synthetic demo and checks authentication, lab-route denial, an immutable baseline and replica what-if.

Stop **only** the demo stack without deleting its database volume:

```bash
bash scripts/demo-compose.sh down
```

For the developer workspace, live lab, safe shutdown and troubleshooting, use the [setup and operations guide](docs/portfolio/setup-and-operations.md).

## Technology and engineering

| Layer | Stack |
| --- | --- |
| Frontend | React, TypeScript, Vite, responsive Aero/Aqua-inspired UI |
| Backend | Go HTTP API, discrete-event simulation and recommendation engine |
| Persistence | PostgreSQL, immutable simulation snapshots |
| Experiment lab | Python HTTP services, Toxiproxy, Docker Compose |
| Observability | OTLP, Jaeger, Prometheus, Grafana, structured correlated logs |
| Quality and delivery | Go test/vet/race, Python unittest, frontend tests/build, Playwright, GitHub Actions |
| Public showcase | Static HTML, CSS, JavaScript, GitHub Pages |

## Workspace previews

| Resilience intelligence | Experiment lab |
| --- | --- |
| ![Intelligence Center screenshot](portfolio/assets/screenshots/intelligence-center.png) | ![Experiment Lab screenshot](portfolio/assets/screenshots/experiment-lab.png) |

[Observability Center screenshot](portfolio/assets/screenshots/observability-center.png) · [Mobile layout screenshot](portfolio/assets/screenshots/mobile.png)

## Documentation

| Document | Contents |
| --- | --- |
| [Project brief](docs/portfolio/project-brief.md) | What the project solves and its engineering choices |
| [Architecture](docs/portfolio/architecture.md) | Deployment, simulation and telemetry diagrams |
| [Setup and operations](docs/portfolio/setup-and-operations.md) | Demo, full local workspace, verification and troubleshooting |
| [Evidence and evaluation](docs/portfolio/experiments.md) | Archived experiment results, what-if and health benchmark |
| [Selected API contract](docs/portfolio/api-reference.md) | Platform, intelligence and local-only lab endpoints |
| [Validation and limitations](docs/portfolio/validation.md) | Test coverage and interpretation of guarantees |
| [Demo recording guide](docs/portfolio/demo-script.md) | Four-minute presentation walkthrough |
| [Career materials](docs/portfolio/career-materials.md) | Accurate CV and LinkedIn drafts |

[Historical development README](PROJECT_HISTORY.md) · [Phase 11 details](docs/phase11-intelligence.md) · [Phase 12.1 integration](docs/phase12-1-application-integration.md) · [Phase 12.7 public portfolio](docs/phase12-7-github-pages.md)

The historical README is preserved as a record of earlier phases and may contain older commands. Use the current operations guide first.

**Project author:** Mona Badarni · [GitHub profile](https://github.com/monabadarni666)
