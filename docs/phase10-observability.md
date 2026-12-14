# Phase 10 — Observability and Analysis

The existing synthetic microservices are instrumented with opt-in OTLP/HTTP JSON spans, W3C traceparent propagation, bounded asynchronous export, trace-correlated JSON logs, and Prometheus counters and duration histograms. The implementation uses the OpenTelemetry wire protocol with Python's standard library, not the OpenTelemetry SDK. Jaeger acts as the OTLP receiver and trace store; no separate Collector is necessary for this lab. Grafana has provisioned Prometheus and Jaeger data sources and six dashboards panels. This does not instrument the Go simulator or expose fault-control endpoints in the React UI.

## Run locally

Stop the existing Vite and Go dev servers (ports 5173 and 8081). Keep Docker running. The three local monitor ports 3000, 9090 and 16686 must be free. From the root:

```sh
bash scripts/phase10-validate.sh
```

This executes six new unit tests, six Phase 9 tests, the full Phase 9 regression (including Phase 8, database integration, and real/nominal simulation comparisons), and a second set of real experiments with telemetry enabled. It uses a separate `failureverse-phase10` Compose project. The stack remains running after success for manual inspection. To repeat just the instrumented run, stop the stack first and run `bash scripts/phase10-run.sh`.

- Grafana: http://127.0.0.1:3000/d/failureverse-lab (anonymous Viewer, local only).
- Prometheus: http://127.0.0.1:9090 (three scrape targets).
- Jaeger: http://127.0.0.1:16686 (in-memory trace storage; select service `runner`).
- `lab/reports/phase10/analysis.html` is a local evidence report with links to example traces.
- `real.json`, `traces.json`, `analysis.json`, `logs.jsonl` and raw logs are archived locally in the same directory; generated files are ignored by Git. Rerunning overwrites these latest files. Copy them elsewhere first if needed.

Run `bash scripts/phase10-stop.sh` when finished; it stops only the Phase 10 Compose project. It does not delete PostgreSQL data or explicitly delete Docker volumes. Jaeger's in-memory traces disappear when stopped; JSON archives remain. Prometheus/Grafana are disposable lab instances, not durable production storage.

## Evidence and limitations

Every measured request has a unique trace ID. Server spans record HTTP status; order-service client spans record individual payment dependency attempts. A failed TCP attempt may have no downstream server span, which is expected. The analysis checks parent links, root case and request identity, observed attempt counts, and matching structured log records for archived spans. Prometheus verifies scrape health and gateway traffic; Grafana's provisioned dashboard is checked by API. Its visual layout is manually verified in a browser. The real experiment validates known fault scenarios, not arbitrary root-cause inference. The analysis attributes observed dependency errors to the payment path and contrasts payment client and server P95 durations; those differences include scheduling and HTTP overhead. Durations are inclusive, not additive. Prometheus histograms are approximate quantiles, and readiness calls are included in cumulative service metrics but not in the 96 measured business requests. Telemetry has overhead, and actual experiment results can vary. Export loss fails validation when expected traces/logs are missing. No generic telemetry SDK, cloud exporter, external fault target, or arbitrary service topology is supported.

The experiment services remain on the internal `labnet`; only Jaeger and Prometheus bridge to the monitor network. Grafana, Prometheus and Jaeger UI ports bind to loopback. The Grafana viewer is intentionally unauthenticated for local use; the administrator password is generated for each run, and login/basic auth are disabled. These are not production security controls. Do not expose or forward the ports publicly. Container image versions are pinned by tag but not digest; registry availability, architecture support and Docker behavior must be verified on the target machine. No container image vulnerability scan is included.

### Jaeger 2.23 native v3 trace read (Phase 10 correction)

The analyzer fetches each request trace using `GET /api/v3/traces/{traceId}`.
Jaeger responds with an OTLP-based JSON `result.resourceSpans` structure.
The adapter preserves actual typed span attributes, service identities, trace IDs,
parent links and nanosecond timing for the existing strict trace validator.
Missing or incorrect `http.response.status_code` values remain validation failures;
no synthetic tags or fallback HTTP statuses are introduced.
Regression tests: `python3 -m unittest discover -s lab -p 'test_*.py' -v`.
Full integration: `bash scripts/phase10-validate.sh`. Browser acceptance
of Jaeger, Prometheus, and Grafana is required before commit or push.

### Jaeger v3 composite attribute compatibility

The OTLP decoder recursively preserves arrays and key-value lists, including
`@jaeger@warnings`, in archived trace tags. Missing or conflicting observed
HTTP statuses remain failures; the deprecated `http.status_code` name is
accepted only when actually returned by Jaeger. All trace-tree and attempt
checks remain enabled. Failed responses are saved locally under
`lab/reports/phase10/trace-debug/` before automatic cleanup for investigation.
These diagnostics are not committed. Regression: `python3 -m unittest discover -s lab -p 'test_*.py' -v`.
