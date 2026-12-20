# Career materials — review before use

English drafts for a backend/software/Cloud/DevOps portfolio. Use the wording that accurately reflects your responsibilities. Do not present the recorded public portfolio as a deployed live backend.

## CV project entry

**FailureVerse — Distributed Systems Resilience & Observability Platform**
Go · React/TypeScript · PostgreSQL · Docker Compose · Python · Jaeger · Prometheus · Grafana · GitHub Actions

- Built a seeded discrete-event simulation and interactive workspace to model service dependencies, failure scenarios, queues and recovery strategies; retained immutable baseline runs for reproducible comparisons.
- Integrated a controlled three-service HTTP fault-injection lab with OTLP traces, Prometheus/Grafana metrics and structured log correlation; validated 96 correlated request traces and 577 spans in one recorded experiment suite.
- Implemented explainable, bounded what-if evaluation for resilience hypotheses; an independent replica improved the seeded payment-outage example from 9/12 to 12/12 successful requests while preserving the baseline.
- Packaged the application with Docker and PostgreSQL, validated API authorization and UI behavior through automated tests and CI, and created a static public portfolio using GitHub Pages.

**Short version (two bullets):**

- Developed a Go/React resilience platform with seeded simulation, immutable what-if analysis, PostgreSQL persistence and automated API/browser validation.
- Built an instrumented synthetic HTTP lab using Python, Toxiproxy, OTLP, Jaeger and Prometheus; correlated 96 request traces and 577 spans in one documented suite.

Links: [GitHub repository](https://github.com/monabadarni666/FailureVerse) · [Public portfolio](https://monabadarni666.github.io/FailureVerse/)

## LinkedIn project description

FailureVerse explores distributed-system failures through deterministic simulation, controlled local HTTP experiments and explainable resilience recommendations. It brings together Go, React/TypeScript, PostgreSQL, Docker, Python and observability tools to examine dependency outages, latency, retries and independent replicas.

One measured synthetic lab suite produced 96 correlated request traces and 577 spans. A separate seeded what-if experiment improved successful requests from 9/12 to 12/12 with an independent replica, keeping the original baseline unchanged. The public GitHub Pages portfolio replays archived evidence and screenshots; the real simulation and experiments run locally.

## LinkedIn post draft (publish only after checking final links)

I built **FailureVerse**, a systems resilience engineering project that combines a seeded simulator, a controlled HTTP experiment lab, and explainable what-if analysis.

The project helped me explore how dependency failures and latency propagate through services, how to correlate traces with logs and metrics, and how to evaluate resilience changes without modifying an existing baseline.

Highlights from the documented experiments:
- 96 correlated HTTP request traces and 577 spans in one real synthetic lab suite.
- Four measured cases: baseline, outage, latency and outage with retry.
- A separate seeded simulation where an independent replica went from 9/12 to 12/12 successful requests.

Tech stack: Go, React/TypeScript, PostgreSQL, Python, Docker, Toxiproxy, Jaeger, Prometheus, Grafana and GitHub Actions.

Public portfolio: https://monabadarni666.github.io/FailureVerse/

GitHub: https://github.com/monabadarni666/FailureVerse

#SoftwareEngineering #BackendDevelopment #DistributedSystems #Observability #Go #Docker

## Interview preparation

| Question | Points to explain |
| --- | --- |
| Why simulate and also run a real lab? | Virtual time enables bounded, repeatable hypotheses; real HTTP measures actual behavior in a small synthetic topology. Neither alone proves production behavior. |
| Why immutable baseline? | Comparing one change requires preserving input configuration and original report. What-if returns an ephemeral variant. |
| How does the intelligence engine work? | Dependency reachability and evidence-based heuristics propose bounded hypotheses. Not a trained ML model or a production root-cause oracle. |
| Why can outage P95 be lower? | Successful-request P95 excludes failures; assess outcome counts and latency together. |
| Why separate the public site and backend? | Public showcase includes approved static evidence only; private local demo and raw lab data remain separate. |
| What is the next improvement? | Larger controlled suites, resource-normalized replicas, richer fault models, stronger quota/identity boundaries and further validated instrumentation. |

Only claim final release status or link a recording after it is verified and approved.
