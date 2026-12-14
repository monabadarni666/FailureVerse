# Phase 8 — Interactive Frontend

## Architecture

React / TypeScript / Vite, React Flow (@xyflow/react), Recharts, Lucide icons, modular CSS. Vite forwards same-origin `/health` and `/api` requests to the existing loopback Go platform API, port 8081. The browser does not receive PostgreSQL credentials. Both servers bind to loopback. There is no backend or schema migration in this phase.

## Local setup

Use a supported Node release satisfying the Vite engine range (Node 22.12+ recommended), npm, Go, Docker Desktop and Python 3. From the repository root, run `bash scripts/phase8-validate.sh` to install dependencies, test the frontend, type-check and build, run backend regression tests and PostgreSQL integration tests, and perform a real API smoke test through the Vite proxy. The test deliberately retains a labelled project, scenario and run. No existing database data is removed by the Phase 8 scripts. The existing integration test cleans its own created project. Both temporary API and Vite processes are stopped automatically; PostgreSQL remains running.

For normal development, start PostgreSQL and the existing platform as described in Phase 7, then in a separate terminal run `cd frontend && npm run dev` and open http://127.0.0.1:5173. Do not expose either local server to the internet. `npm run build` creates static assets in `frontend/dist`; `npm run preview` serves those assets locally with the same proxy. A production reverse proxy, authentication and deployment remain future work.

## Features and semantics

- Dashboard counts stored projects/scenarios/runs via cursor pagination; KPIs are explicitly scoped to a selected run, not a fabricated global aggregate.
- Projects are immutable. The architecture builder creates a new project version; it never overwrites a saved record. Node coordinates are temporary UI layout, not part of the existing API schema.
- Drag/drop, graph connection, service configuration, keyboard-accessible dependency selection and cycle checks. Dependency array order is preserved (sequential required calls). Backend validation remains authoritative.
- Scenario editor: workload, duration, budget, traffic spikes, outage/recovery, latency, partial failure (basis points), leaf replica groups. Retry, circuit breaker and fixed-window rate limit are per-service configuration. Retries require idempotent/safe calls. Seeds are safe JavaScript integers; use the same seed to reproduce a run.
- The run POST is synchronous. A saved run loads its immutable configuration, metrics, events and raw result. Timeline stepping, rewind, play/pause and speed operate on stored events in original order. Speed controls event steps per wall-clock second, not simulated milliseconds. Edge animation highlights a recorded dependency arrival, including physical replica routing; no fabricated packets or live streaming. Service indicators derive from logged events, not continuous sampling or real CPU metrics. Event-derived active/queue counts may lag internal transitions by a same-time event; final raw snapshots are authoritative.
- Analytics retains undefined metrics as an em dash; success/error rates use terminal business requests, with completion and success-of-arrived rates reported separately. Slot utilization is not CPU usage. Charts use real counts/metrics; comparisons are only causal when inputs are controlled. Compare up to four runs, choosing a baseline first; deltas are alternative minus baseline.
- History opens stored reports. JSON export includes configuration, metrics, raw result and recorded events.
- Light Modern Frutiger Aero/Aqua/Aurora styling, glass panels, ocean gradients, state colors, keyboard focus and reduced-motion CSS. The implementation is a first frontend version, not a pixel-perfect copy of the concept illustration.

## Tests and acceptance

`npm test`: graph validation, fault payloads, workload and replicas, null metrics, deterministic replay, request links, API payload/pagination/error handling. `npm run build`: strict TypeScript and production bundling. `bash scripts/phase8-validate.sh`: also runs backend unit/race/vet, tagged PostgreSQL integration and real proxy smoke.

Manual browser checklist:
1. Dashboard opens and shows database/engine ready; no fake values on an empty database.
2. Create a project with the explicitly labelled example topology or your own services. Drag a service, connect nodes, try a cycle (rejected), edit capacity, save. Reload and verify the stored project exists.
3. Create a scenario using the project, add an outage, run with seed 42. Verify real KPIs, outage/recovery, step forward/back, play/pause, timeline seek, filter events and trace a request.
4. Save a second architecture version with a resilience policy, run an equivalent scenario with the same seed and compare both. Verify deltas, null values, and JSON export.
5. Refresh the browser, open previous runs, check narrow layout and keyboard navigation. Stop the Go API and use Refresh; an error should appear instead of fake data.

Known limits: no auth/multi-tenancy, live streaming, persistent graph layout, server-side edits, automatic causal recommendations, or real-service experiments. Browser UI acceptance and full npm build must pass locally before marking Phase 8 complete.
