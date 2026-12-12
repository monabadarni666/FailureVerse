# Phase 7 — API and Database

The platform server (`cmd/platform`) is a local, PostgreSQL-backed HTTP API.
The original development server and the simulation CLIs remain unchanged.

## Architecture

HTTP handler → validation → PostgreSQL repository → simulation core → metrics.
Projects hold immutable service topology; scenarios reference a project and hold
workload, faults, replica groups, horizon and event budget. Each simulation
creates a distinct run ID and stores an engine-version marker, exact input
snapshot, calculated metrics and raw result as JSONB. Database timestamps and
IDs are metadata and are not expected to be deterministic. Results and metrics
are deterministic for the same engine version, configuration and seed.

## Local startup

Run `bash scripts/phase7-validate.sh` from the repository root once after
installation. The script generates an ignored `.env.phase7` file, starts
PostgreSQL 16 using Docker Compose, installs the pinned Go dependency, runs
unit and integration tests, checks regressions, and exercises live HTTP.
It restarts the API and verifies persistence. The database is left running.
Do not commit the environment file. Never use these local settings in production.

To start the platform afterwards:

```sh
# From repository root
set -a
source .env.phase7
set +a
docker compose --env-file .env.phase7 -f compose.phase7.yaml up -d --wait
cd backend
go run ./cmd/platform
```

Platform: http://127.0.0.1:8081. Existing development API: port 8080.
Database: 127.0.0.1:5433 (container port 5432). The named volume persists
across `docker compose down`; `down -v` deletes database contents.

## API v1

| Method | Path | Purpose |
|---|---|---|
| GET | /health | DB-aware health |
| POST | /api/v1/projects | Create project including service configuration |
| GET | /api/v1/projects | List projects |
| GET | /api/v1/projects/{id} | Get project |
| GET | /api/v1/projects/{id}/services | Get topology |
| POST | /api/v1/scenarios | Create scenario referencing project |
| GET | /api/v1/scenarios | List scenarios |
| GET | /api/v1/scenarios/{id} | Get scenario |
| POST | /api/v1/simulations | Execute and store a run |
| GET | /api/v1/simulations | Run history (metadata only) |
| GET | /api/v1/simulations/{id} | Run, metrics and input snapshot |
| GET | /api/v1/simulations/{id}/metrics | Metrics |
| GET | /api/v1/simulations/{id}/events | Event log |
| GET | /api/v1/simulations/{id}/result | Raw result |

Collection GET supports `after_id` (default 0) and `limit` (1..50, default 20).
Use the last returned ID as the next `after_id`. POST returns 201 and Location.
Errors return JSON `{"error":"..."}` with 400, 404, 405, 413, 422, 429, 500 or 503.
Projects/scenarios are immutable in v1. Create a new version instead of editing.
There is no public authentication, tenant isolation or delete/update API yet.

### Example project

```json
{"name":"Example","description":"Local demo","services":[{"id":"gateway","capacity":2,"queue_capacity":2,"processing_ms":10,"dependencies":["payment"]},{"id":"payment","capacity":1,"queue_capacity":1,"processing_ms":100}]}
```

### Example scenario

Replace project_id with the returned project ID.

```json
{"project_id":1,"name":"Outage","horizon_ms":2000,"max_events":1000,"configuration":{"workload":{"entry_service":"gateway","count":6,"interval_ms":100},"faults":[{"service_id":"payment","kind":"OUTAGE","start_ms":150,"duration_ms":250}]}}
```

### Execute

Replace scenario_id with the returned scenario ID.

```json
{"scenario_id":1,"seed":42}
```

### Resilience configuration

Use service `retry`, `circuit` and `rate_limit` objects from Phase 6, and
scenario `replica_groups` as documented in `phase6-resilience.md`.
Compare two stored runs using their metrics; the existing `resiliencedemo`
CLI still provides the paired scenarios. A dedicated saved comparison API
and editable service endpoints are not part of this MVP.

## Database and migrations

`schema_migrations` records version 1. The embedded migration creates projects,
scenarios, and simulations with foreign keys, indexes and basic constraints.
An advisory transaction lock serializes migrations. The migration is atomic
and repeated startup does not recreate the schema. The application refuses
newer unknown schema versions. Stored input snapshots make later investigation
possible without relying on the current project configuration.

## Bounds and limitations

The server binds to loopback only. The DB connection pool is bounded. The API
accepts at most 256 KiB of input JSON, 64 services, 1,000 total workload
requests, 10,000 processed events, a horizon up to 24 simulated hours, and one
concurrent simulation. Requests are synchronous. An event-budget failure is
returned as 422, not saved as a successful run. The engine is not yet
context-interruptible; the event limit bounds work but is not a hard CPU or
memory quota. Requests and reports contain no real network fault injection.
The API is for local development, not exposure to the public internet.

## Validation

- `go test ./...`, `go test -race ./...`, `go vet ./...`.
- `go test -tags postgres_integration -v ./internal/platform` with DATABASE_URL.
- `bash scripts/phase7-validate.sh` checks the previous six fault reports and
  combined resilience output byte-for-byte against pre-installation captures.
- HTTP smoke creates a four-service project, baseline and outage scenarios,
  runs both, checks metrics/events/history and verifies persistence after restart.
- Baseline: 6/6 successes. Payment outage: 3/6 successes, 81 processed events.
- Re-running the smoke creates new demo records; it does not remove them.

The database driver is pinned to github.com/lib/pq v1.10.9. The dependency
must be downloaded and the live PostgreSQL integration executed locally.
