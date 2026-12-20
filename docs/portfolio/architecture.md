# Architecture

The diagrams show logical components and deployment boundaries, not a cloud deployment that has been provisioned. The public page and both local environments are separate.

## 1. Deployment and trust boundaries

![Logical deployment boundaries and data flow](diagrams/system-architecture.png)

- **GitHub Pages:** uploads only approved `portfolio/` assets. No live API or database calls, credentials, analytics code or real lab execution.
- **Isolated demo:** the gateway binds host loopback 8180, serves built React assets and authenticates all allowed API/static requests. Backend and dedicated PostgreSQL have no public host port. Local experiment endpoints are denied.
- **Developer workspace:** Vite on loopback 5173 proxies to the Go platform on loopback 8081. The optional Go lab API reaches a Python loopback bridge on 8092 using a launcher-generated token not passed to React. The bridge accepts fixed local actions, not arbitrary shell commands.
- **Experiment lab and monitoring:** separate Docker Compose projects/networks for controlled synthetic HTTP traffic, Toxiproxy, Jaeger, Prometheus and Grafana. The developer and demo databases are separate.

The optional Caddy public profile exists in source for a separately provisioned HTTPS host; it is **not used** by the free GitHub Pages deployment. See [the original demo design](../phase12-production-demo.md) and [current Pages design](../phase12-7-github-pages.md). The older VM path remains historical/optional.

## 2. Simulation and what-if

![Discrete-event simulation, persisted baseline and ephemeral what-if](diagrams/simulation-flow.png)

A project captures service dependencies and capacity-related settings; a scenario captures workload and fault controls. Validation precedes execution. The simulator advances virtual time, producing a bounded event timeline and a report with outcomes and latency metrics. Stored run snapshots retain the configuration used.

The intelligence engine examines reverse dependency reachability, replica exposure, saturation, timeouts, queues and dependency failures. A recommendation is a heuristic candidate for an experiment, not a trained model or proof of causality. What-if evaluation copies the stored configuration and applies one permitted change; it retains the seed, workload, limits and existing controls unless the requested change explicitly modifies them. A new variant is computed and returned with `persisted:false`; the original snapshot remains intact.

Same seed does not guarantee identical random draws if paths diverge. Independent replication adds compute and assumes suitable replica semantics; common-cause failures and replicated state are not modeled. Retrying requires an idempotency assumption. See [Phase 11 algorithms](../phase11-intelligence.md).

## 3. Real experiment and observability

![Synthetic HTTP service chain, failure injection, traces, logs and metrics](diagrams/observability-flow.png)

The experiment runner sends requests through Gateway → Order → Toxiproxy → Payment. Controlled payment failure or added latency is introduced at the proxy; retry behavior is bounded. Services propagate trace context and produce OTLP spans, structured logs and scrapeable metrics. Jaeger supplies trace trees, Prometheus scrapes operation metrics, and Grafana presents dashboards. The analyzer validates normalized traces, span relationships and observed request/log correlation. The archive binds the comparison to an exact completed real report.

A monitoring dashboard may show newer data than a selected historical archive. The trace view reconstructs hierarchy and inclusive duration, not a true absolute-timestamp waterfall. The archived reports remain local. See [Phase 10 observability](../phase10-observability.md) and [Phase 12.1 integration](../phase12-1-application-integration.md).

## Diagram source

The PNG files are pre-rendered for convenient viewing in GitHub. Each has editable Graphviz DOT source: [deployment](diagrams/system-architecture.dot), [simulation](diagrams/simulation-flow.dot) and [observability](diagrams/observability-flow.dot). Graphviz is optional for editing; the PNGs are already included. To regenerate one after editing, run `dot -Tpng docs/portfolio/diagrams/system-architecture.dot -o docs/portfolio/diagrams/system-architecture.png` from the repository root.
