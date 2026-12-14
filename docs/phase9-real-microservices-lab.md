# Phase 9 — Real Microservices Experiment Lab

The isolated Compose project `failureverse-phase9` executes synthetic, read-only
HTTP operations against gateway → order → payment. Only the order-to-payment
link passes through Toxiproxy. No host ports are published; all participants
share an internal network. There are no host mounts, Docker socket mounts,
external targets, secrets, privileged containers, or real payments. The runner
uses fixed endpoints, fixed cases and at most eight client worker threads.
The Python standard library is used for the lab, separate from the Go platform.
The Toxiproxy version is pinned to 2.13.0; Python uses the moving 3.13-slim tag.

## Run and validate

With Docker Desktop running, stop the existing Phase 8 dev servers (ports
8081 and 5173) and run `bash scripts/phase9-validate.sh` from the repo root.
This runs local lab tests, Phase 8 regression, the actual container experiments
and a comparison using the existing REST API with the PostgreSQL database.
The lab is torn down after each run; the Phase 7 PostgreSQL volume is untouched.
`bash scripts/phase9-run.sh` reruns only the real lab, without the simulator.

## Experimental design

Each case issues 24 synthetic requests at nominal 100 ms intervals, with a
4-second observation window, 10 ms processing per service and 16 service slots.
The fault window is nominally 600–1600 ms. The four cases are baseline, disabled
payment proxy, downstream 120 ms latency, and disabled proxy with up to three
order-to-payment attempts (50/100 ms backoff). The runner records monotonic
actual start times, request durations, HTTP outcome, observed payment attempts,
and acknowledged fault-control times. A failed HTTP call is not a real payment.
Baseline, fault detection, recovery and actual retry attempts are checked;
retry need not improve success. The comparison uses simulation seed 42 and
creates retained, labelled Phase 9 projects, scenarios and runs via Phase 7 API.
The report distinguishes real observations from virtual metrics.

## Output and interpretation

`lab/reports/real-latest.json` contains actual measurements; `comparison-latest.json`
combines them with simulator metrics and run identifiers; `comparison-latest.html`
is a standalone light-mode report. Reports are ignored by Git. Simulator rows
remain in PostgreSQL and can be opened via the existing Frontend history.
The simulator uses nominal times, not the exact measured arrivals. TCP connection
failure versus service outage, network latency versus processing latency, HTTP
socket timeouts, OS scheduling, and lack of an explicit service queue in the
lab prevent exact parity. Throughput uses a common configured four-second
window, or actual elapsed time for a longer real run. No performance guarantees.

## Scope and limits

The lab is a local CLI/report workflow, not an arbitrary-topology lab builder
or public chaos API. Existing React and Go code remain unchanged. Phase 10 will
extend observability and analysis; Phase 12 covers public simulation deployment.
If a run is interrupted and the lab remains active, use only
`docker compose -p failureverse-phase9 -f compose.phase9.yaml down --remove-orphans`.
Remove `lab/.run-lock` only after confirming the previous run is no longer active.
Do not use `down -v` on the Phase 7 database.
