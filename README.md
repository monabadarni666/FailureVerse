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

Phase 1: Project Foundation

Implemented in this phase:

- Go HTTP server
- REST API foundation
- Health check endpoint
- JSON responses
- HTTP error handling
- Configurable server port
- Graceful shutdown
- Table-driven API tests

The simulation engine and frontend are not implemented yet.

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
- [ ] Phase 2 - Simulation Core
- [ ] Phase 3 - Service and Dependency Models
- [ ] Phase 4 - Failure Injection Engine
- [ ] Phase 5 - Metrics and Reports
- [ ] Phase 6 - Resilience Mechanisms
- [ ] Phase 7 - API and Database
- [ ] Phase 8 - Interactive Frontend
- [ ] Phase 9 - Real Microservices Experiment Lab
- [ ] Phase 10 - Observability and Analysis
- [ ] Phase 11 - Intelligent Recommendations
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
