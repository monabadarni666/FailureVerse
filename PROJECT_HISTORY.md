# FailureVerse

## Distributed Systems Failure Simulation & Resilience Engineering Platform

FailureVerse is a platform under development for simulating
failures in distributed software systems, analyzing cascading
outages, and evaluating resilience strategies.

## Project Overview

FailureVerse aims to help software engineers understand how
distributed systems behave under different failure conditions
through reproducible simulations and controlled experiments.

## Planned Features

- Distributed system architecture modeling
- Discrete-event simulation engine
- Deterministic simulation replay
- Service dependency graph
- Failure scenario configuration
- Cascading failure analysis
- Traffic and workload simulation
- Resilience strategy comparison
- Circuit breakers and retry policies
- Performance and reliability metrics
- Interactive visualization dashboard
- Controlled microservices experiments
- Automated weak-point discovery

## Current Development Status

Phase 9: Real Microservices Experiment Lab

Implemented foundation:

- Go HTTP server
- REST API foundation
- Health check endpoint
- JSON responses
- HTTP error handling
- Configurable server port
- Graceful shutdown
- Table-driven API tests

The simulation core, service models, fault injection, metrics, and resilience mechanisms are implemented. The interactive frontend is implemented in Phase 8. The isolated real-system experiment lab is implemented in Phase 9.

## Technology Stack

### Current

- Go
- Go Standard Library
- REST API
- JSON
- Git
- GitHub

### Planned

- React
- TypeScript
- PostgreSQL
- Docker
- Docker Compose
- GitHub Actions
- OpenTelemetry
- Prometheus
- Toxiproxy

## Repository Structure

    FailureVerse/
    ├── backend/
    │   ├── cmd/
    │   │   └── server/
    │   │       └── main.go
    │   ├── internal/
    │   │   └── api/
    │   │       ├── router.go
    │   │       └── router_test.go
    │   └── go.mod
    ├── .gitignore
    └── README.md

## Requirements

- Go 1.23 or later
- Git

A current supported Go release is recommended.

## Installation

    git clone https://github.com/monabadarni666/FailureVerse.git
    cd FailureVerse/backend

## Running Locally

    go run ./cmd/server

Default server address:

    http://127.0.0.1:8080

Custom port:

    PORT=8081 go run ./cmd/server

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | / | Project information |
| GET | /health | API health status |

## Testing

    go test -v ./...
    go test -race ./...
    go test -cover ./...
    go vet ./...

## Development Roadmap

- [x] Phase 1 - Project Foundation
- [x] Phase 2 - Simulation Core
- [x] Phase 3 - Service and Dependency Models
- [x] Phase 4 - Failure Injection Engine
- [x] Phase 5 - Metrics and Reports
- [x] Phase 6 - Resilience Mechanisms
- [x] Phase 7 - API and Database
- [x] Phase 8 - Interactive Frontend
- [x] Phase 9 - Real Microservices Experiment Lab
- [x] Phase 10 - Observability and Analysis
- [x] Phase 11 - Intelligent Recommendations
- [ ] Phase 12 - Production Readiness and Portfolio

## Security and Limitations

The current HTTP server is intended for local development.

Future real-system failure experiments will be restricted
to controlled and isolated environments.

Simulation results will not be presented as guarantees of
production system behavior.

## Author

Mona Badarni

GitHub: https://github.com/monabadarni666

## Simulation Core

The FailureVerse simulation engine uses discrete-event
simulation to process events in virtual time.

### Implemented Capabilities

- Integer-based virtual clock in milliseconds
- Event model with unique event identifiers
- Heap-based priority queue
- Stable ordering for events with identical timestamps
- Deterministic pseudo-random number generation
- Dynamic event scheduling during simulation
- Simulation horizon and resumable execution
- Event processing budget
- Event log isolation
- Input validation and error handling
- JSON-based simulation output

### Simulation Architecture

    Scenario / CLI
           |
           v
    Simulation Engine
           |
           +--> Virtual Clock
           |
           +--> Event Scheduler
           |       |
           |       +--> Min-Heap Priority Queue
           |
           +--> Event Handler
           |
           +--> Seeded Random Generator
           |
           +--> Event Log
                   |
                   v
               JSON Output

### Running a Simulation

From the backend directory:

    go run ./cmd/simulator -seed 42

To build the simulator:

    mkdir -p bin
    go build -o bin/failureverse-simulator ./cmd/simulator

To run the compiled simulator:

    ./bin/failureverse-simulator -seed 42

### Deterministic Replay

    mkdir -p tmp
    go run ./cmd/simulator -seed 42 > tmp/run1.json
    go run ./cmd/simulator -seed 42 > tmp/run2.json
    diff -u tmp/run1.json tmp/run2.json

The same engine version, seed, configuration, and sequence
of operations should produce identical results.

### Event Ordering

Events are ordered by virtual timestamp.

When timestamps are identical, events are processed
according to their scheduling identifiers.

### Algorithmic Complexity

- Peek next event: O(1)
- Schedule event: O(log n)
- Remove next event: O(log n)
- Event queue storage: O(n)

### Engine Limitations

The current engine is single-threaded.

Service capacity, dependency propagation, request queues,
and actual failure behavior will be implemented in later phases.

The current demonstration includes explicitly scheduled
fault events. It does not yet model cascading failures.

The event budget limits processed events per execution,
but does not impose a complete memory or CPU quota.

### Simulation Tests

    go test -v ./internal/simulation
    go test -race ./internal/simulation
    go test -cover ./internal/simulation


## Service and Dependency Models

Phase 3 introduces request-level simulation of distributed
service architectures.

### Implemented Features

- Configurable service capacity
- Bounded FIFO request queues
- Queue overflow rejection
- Directed dependency graph
- Cycle detection using DFS
- Synchronous sequential dependency calls
- Logical request and service call identifiers
- Request lifecycle management
- Fixed and seeded randomized processing times
- Configurable traffic generation
- Dependency failure propagation
- Service state and peak queue statistics
- Business request outcome tracking

### Running the System Demo

From the backend directory:

    go run ./cmd/systemdemo -seed 42

### Testing the System Model

    go test -v ./internal/system
    go test -race ./internal/system
    go test -cover ./internal/system

### Technical Documentation

See [Service and Dependency Models](docs/phase3-system-model.md)
for model semantics, validation rules, limitations,
and the example simulation.


## Failure Injection Engine

Phase 4 introduces scheduled fault injection into
the distributed system simulation model.

### Implemented Capabilities

- Scheduled service outages and recovery
- Service availability tracking
- Latency injection
- Probabilistic partial failures
- Configurable request deadlines and timeouts
- Traffic spike generation
- Cascading request failure propagation
- Pending event cancellation
- Dependency call cancellation
- Queue cleanup and resource release
- Fault scenario validation
- Deterministic fault scenario replay

### Running Fault Scenarios

From the backend directory:

    go run ./cmd/faultdemo -scenario baseline -seed 42 -summary
    go run ./cmd/faultdemo -scenario outage -seed 42 -summary
    go run ./cmd/faultdemo -scenario latency -seed 42 -summary
    go run ./cmd/faultdemo -scenario partial -seed 42 -summary
    go run ./cmd/faultdemo -scenario timeout -seed 42 -summary
    go run ./cmd/faultdemo -scenario spike -seed 42 -summary

Remove the -summary flag to inspect all calls,
service snapshots, and simulation events.

### Testing

    go test -v ./internal/system
    go test -v ./internal/simulation
    go test -race ./...
    go vet ./...

### Technical Documentation

See [Failure Injection Engine](docs/phase4-fault-injection.md)
for fault semantics, event ordering, cancellation,
validation rules, reference results, and limitations.

### Limitations

Fault injection currently operates only within
the virtual request-level simulation.

Real network fault injection, retries, circuit breakers,
replication, and production deployment are future phases.


## Metrics and Reports

Phase 5 introduces deterministic performance and
reliability analysis of simulation results.

### Implemented Metrics

- Successful request throughput
- Business request success and error rates
- Direct request timeout rate
- Request completion rate
- Average latency
- P50, P95 and P99 latency
- Queue waiting time
- Average and peak queue depth
- Service slot utilization
- Service availability and downtime
- Recovery time and first observed success
- Failure reason breakdown
- Event counts
- Per-service and business-level measurements
- Versioned JSON reports

### Running Metrics Reports

From the backend directory:

    go run ./cmd/faultdemo -scenario baseline -seed 42 -report -summary
    go run ./cmd/faultdemo -scenario outage -seed 42 -report -summary
    go run ./cmd/faultdemo -scenario latency -seed 42 -report -summary

### Exporting a Full Report

    mkdir -p tmp/reports
    go run ./cmd/faultdemo -scenario outage -seed 42 -report > tmp/reports/outage.json

Full reports include the original configuration,
scenario configuration, calculated metrics,
service calls, snapshots and event logs.

### Testing

    go test -v ./internal/metrics
    go test -race ./...
    go test -cover ./internal/metrics
    go vet ./...

### Technical Documentation

See [Metrics and Reports](docs/phase5-metrics.md)
for metric definitions, algorithms, reference
results, recovery semantics and limitations.

### Measurement Limitations

Metrics use virtual simulation time.

Slot utilization is not CPU utilization.

Undefined measurements are represented as null.
Incomplete and future requests are tracked separately.

Dependency retry behavior is supported in Phase 6.

Simulation measurements are not production guarantees.


## Failure Injection Engine

Phase 4 introduces scheduled fault injection into
the distributed system simulation model.

### Implemented Capabilities

- Scheduled service outages and recovery
- Service availability tracking
- Latency injection
- Probabilistic partial failures
- Configurable request deadlines and timeouts
- Traffic spike generation
- Cascading request failure propagation
- Pending event cancellation
- Dependency call cancellation
- Queue cleanup and resource release
- Fault scenario validation
- Deterministic fault scenario replay

### Running Fault Scenarios

From the backend directory:

    go run ./cmd/faultdemo -scenario baseline -seed 42 -summary
    go run ./cmd/faultdemo -scenario outage -seed 42 -summary
    go run ./cmd/faultdemo -scenario latency -seed 42 -summary
    go run ./cmd/faultdemo -scenario partial -seed 42 -summary
    go run ./cmd/faultdemo -scenario timeout -seed 42 -summary
    go run ./cmd/faultdemo -scenario spike -seed 42 -summary

Remove the -summary flag to inspect all calls,
service snapshots, and simulation events.

### Testing

    go test -v ./internal/system
    go test -v ./internal/simulation
    go test -race ./...
    go vet ./...

### Technical Documentation

See [Failure Injection Engine](docs/phase4-fault-injection.md)
for fault semantics, event ordering, cancellation,
validation rules, reference results, and limitations.

### Limitations

Fault injection currently operates only within
the virtual request-level simulation.

Real network fault injection, retries, circuit breakers,
replication, and production deployment are future phases.


## Resilience Mechanisms

Phase 6 introduces configurable resilience policies
and deterministic comparisons of distributed systems.

### Implemented Features

- Bounded dependency retries
- Exponential backoff
- Deterministic jitter
- Circuit breaker state machine
- Half-open probe handling
- Fixed-window rate limiting
- Independent service replicas
- Availability-aware round-robin load balancing
- Parent deadline and retry cancellation
- Separate business requests and call attempts
- Resilience metrics and rejection counters
- Baseline versus protected scenario comparisons

### Running Resilience Comparisons

From the backend directory:

    go run ./cmd/resiliencedemo -scenario all -seed 42 -summary

Available scenarios:

- retry
- circuit
- rate
- replica
- combined

Remove the -summary flag to inspect complete
configuration, metrics, service calls and event logs.

### Testing

    go test -v ./internal/system
    go test -v ./internal/metrics
    go test -v ./cmd/resiliencedemo
    go test -race ./...
    go vet ./...

### Technical Documentation

See [Resilience Mechanisms](docs/phase6-resilience.md).

### Limitations

Retries require operations that are safe to repeat.

Replication models independent service instances,
not database replication or distributed consensus.

Rate limiting uses fixed virtual-time windows.

Load balancing currently targets leaf-service
dependencies using round-robin routing.

All experiments run inside the virtual simulator.
Results are not production performance guarantees.



## API and Database

Phase 7 introduces a PostgreSQL-backed REST API
for managing distributed system simulations.

### Implemented Features

- PostgreSQL database
- Versioned database migrations
- Project creation and retrieval
- Service topology storage
- Scenario creation and retrieval
- HTTP-based simulation execution
- Persistent simulation history
- Configuration snapshots
- Metrics and event retrieval
- JSON input validation
- Pagination
- Resource limits
- Database-aware health checks
- Docker Compose development environment
- HTTP and PostgreSQL integration tests

### Local Setup and Validation

    bash scripts/phase7-validate.sh

### Running the Platform API

From the repository root:

    set -a
    source .env.phase7
    set +a

    docker compose --env-file .env.phase7 -f compose.phase7.yaml up -d --wait

    cd backend
    go run ./cmd/platform

Platform API:

    http://127.0.0.1:8081

Health endpoint:

    http://127.0.0.1:8081/health

### Technical Documentation

See [API and Database](docs/phase7-api-database.md)
for endpoints, database schema, example requests,
validation rules, migration behavior, and limitations.

### Security and Limitations

The platform is currently intended for local use.

Authentication, authorization, public deployment,
and production-grade isolation are not implemented.

Simulation execution is synchronous and bounded.

The interactive frontend will be introduced in Phase 8.


## Interactive Frontend (Phase 8)

The local React/TypeScript workspace connects to the existing Go platform API and PostgreSQL through Vite's same-origin proxy. It includes architecture and scenario builders, event replay, metrics, comparisons and persistent run history. It uses a light Frutiger Aero-inspired interface and actual simulation data.

### Setup and validation

    bash scripts/phase8-validate.sh

Start the Phase 7 platform API and PostgreSQL using the instructions above. In another terminal:

    cd frontend
    npm run dev

Open http://127.0.0.1:5173. The validation script runs frontend and backend tests, builds the frontend and verifies the real API through the Vite proxy. See [Interactive Frontend](docs/phase8-interactive-frontend.md) for architecture, test coverage, manual acceptance and limitations. Phase 8 passed local automated validation and browser acceptance.

<!-- phase8-ui-polish -->
### Phase 8 UI polish

The light-mode workspace includes real-metric KPI graphics, recorded fault markers, improved MiniMap handling and lazy-loaded workspace modules. Both dependency audits are part of validation. See [UI polish and optimization](docs/phase8-ui-polish.md).


## Real Microservices Experiment Lab (Phase 9)

Local isolated HTTP experiments with Toxiproxy; nominal comparison against the Go simulation engine.

Run `bash scripts/phase9-validate.sh` after stopping the Phase 8 dev servers. See [Phase 9 documentation](docs/phase9-real-microservices-lab.md).

Generated reports: `lab/reports/comparison-latest.html` and `.json`. Local Phase 9 validation passed.

## Observability and Analysis (Phase 10)

Opt-in OTLP traces, W3C context propagation, Prometheus metrics, provisioned Grafana dashboards, and trace-correlated logs for the isolated microservices lab. The evidence report contrasts actual dependency failures, latency, and retries. Local validation is pending.

Stop the Vite/Go development servers, then run `bash scripts/phase10-validate.sh`. Open `lab/reports/phase10/analysis.html`, Grafana at `http://127.0.0.1:3000/d/failureverse-lab`, or Jaeger at `http://127.0.0.1:16686`. Stop the monitoring stack using `bash scripts/phase10-stop.sh`. See [Phase 10 documentation](docs/phase10-observability.md).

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

## Intelligent Recommendations (Phase 11)

Phase 11 adds a deterministic, evidence-based recommendation engine, dependency reachability and potential single-point-of-failure analysis, a light Aero/Aqua/Aurora Intelligence Center, and real simulator-backed what-if comparisons. Stored baselines remain immutable; variants are not persisted and can be exported. Optional Phase 10 report import provides aggregate trace-derived observations. No trained ML model or production fault injection is claimed.

- `GET /api/v1/intelligence/{runID}` — analyze a stored run.
- `POST /api/v1/intelligence/{runID}/evaluate` — simulate one bounded alternative.
- `POST /api/v1/intelligence/lab` — analyze a projected Phase 10 report.
- `bash scripts/phase11-validate.sh` — automated regression and integration validation.

See [Phase 11 documentation](docs/phase11-intelligence.md) for assumptions, metrics, API behavior and limitations. Complete the roadmap checkbox only after local validation and browser acceptance.

## Local Application Integration (Phase 12.1)

Experiment Lab and Observability Center integrate the fixed local microservices experiments, archived trace/log evidence, nominal real-versus-simulated comparisons and Phase 11 recommendations into the existing web workspace. The optional loopback-only bridge does not accept arbitrary commands or targets and is disabled by default. Do not expose it publicly.

- `bash scripts/phase12-1-validate.sh` — regression tests.
- `bash scripts/phase12-1-start.sh` — start local development workspace.
- `python3 scripts/phase12-1-smoke.py --run` — live fixed lab and API integration (restarts Phase 10 monitoring after preserving reports).

See [Phase 12.1 documentation](docs/phase12-1-application-integration.md) for API, security boundaries, manual acceptance, and limitations. Phase 12 remains open until final design, production preparation, deployment and portfolio are complete.

### Phase 12.2 — Final Aero redesign

Shared light-mode Frutiger Aero / Aqua / Aurora styling across the workspace. See [design and acceptance notes](docs/phase12-2-aero.md). Production readiness remains in progress.

## Hosted demo (Phase 12)

A separate restricted demo stack, validation and deployment guide are available in [docs/phase12-production-demo.md](docs/phase12-production-demo.md). Live fault injection and raw observability data remain local. Public deployment and final acceptance must be verified before marking Phase 12 complete.

## Public Portfolio

[Explore FailureVerse](https://monabadarni666.github.io/FailureVerse/)

The public portfolio presents archived experiment evidence,
interactive comparisons, system architecture and screenshots.

The full simulation engine, PostgreSQL database and real
experiment lab run locally using Docker.

No public backend or paid cloud deployment is required.
