# Phase 6 — Resilience Mechanisms

FailureVerse now supports opt-in resilience policies inside the virtual
request-level simulator. No external systems are contacted. The original
Phase 5 report API and fault demos remain compatible when policies are absent.

## Dependency retries

`ServiceConfig.retry` applies to required sequential dependency calls made by
that service, not to the entire business request. The policy is an explicit
assumption that those operations are safe to repeat (for example, idempotent
requests). There is no application transaction or idempotency-key model yet.

- `max_attempts` includes the first call (2–10 when enabled).
- `base_delay_ms` is positive; `max_delay_ms` caps the backoff and jitter.
- `jitter_ms` is an inclusive upper bound on uniform nonnegative jitter.
- After a failed attempt k, delay = min(max_delay, base_delay * 2^(k-1) + jitter).
- Eligible outcomes are direct outage, unavailability, partial failure, queue
  overflow and timeout. Admission rejections, cancellation and propagated
  dependency errors are not retried.
- Each attempt gets a distinct call ID but retains the parent and request IDs.
  `attempt` is the ordinal for the current dependency of that parent call.
- Previously completed sibling dependencies are not repeated.
- Parent calls hold their service slot during backoff. Parent deadlines and
  outages cancel pending retry events or active child work. A retry never
  extends the parent deadline. Retry dispatch is an actual virtual event.

Example (on a caller service):

```json
{"max_attempts":4,"base_delay_ms":100,"max_delay_ms":250,"jitter_ms":20}
```

## Circuit breaker

`ServiceConfig.circuit` is a shared admission breaker per physical service
instance, rather than a separate breaker per client or dependency edge.

- CLOSED: admits traffic. Counts consecutive eligible terminal failures in
  completion order, resets on success; queue overflow and cancellation do not
  increment the closed failure counter. Propagated dependency errors count.
- OPEN: rejects new calls with `CIRCUIT_OPEN` until the cooldown has elapsed.
  Already admitted calls may complete. Their stale results cannot change a
  later breaker generation.
- HALF_OPEN: at the next eligible arrival after cooldown, allow one probe.
  Other arrivals are rejected; a successful probe closes the circuit and any
  unsuccessful probe (including cancellation or queue overflow) reopens it.
- Transitions are recorded with virtual timestamps. OPEN is retained in a
  snapshot until an arrival actually attempts a probe; there is no periodic
  health-check traffic.
- Circuit rejections do not consume a processing slot and do not change
  physical service availability. This model does not implement distributed
  breaker coordination.

Example: `{"failure_threshold":1,"open_ms":150}`.

## Fixed-window rate limiting

`ServiceConfig.rate_limit` limits admissions per physical instance in virtual
windows anchored at zero. A call is assigned to floor(now / window_ms).
Once the limit is reached it is rejected with `RATE_LIMITED`. The rate check
runs before the circuit check; a circuit-rejected call does not use quota.
An admitted arrival consumes quota even if it subsequently fails or queues.

Example: `{"max_calls":3,"window_ms":100}`.

This is intentionally not a token bucket or a sliding-window limiter. Bursts
at window boundaries are possible. Rate limiting can sacrifice successful
requests to bound work and latency.

## Replication and load balancing

`Scenario.replica_groups` maps a logical leaf-service dependency (primary ID)
to other configured physical leaf-service instances. Each has independent
capacity, queue, policies, and faults. Groups must be disjoint and include at
least one additional instance. Requiring leaves preserves the existing DAG.

```json
[{"primary":"payment","replicas":["payment-2"]}]
```

Dependency calls are dispatched round-robin among available instances. The
router skips known-down instances; if all are down, it still routes a call so
an explicit failed attempt is recorded. Selection occurs at actual dispatch,
including retry dispatch. It does not predict capacity, latency, partial
failure or circuit outcomes. Direct entry workloads are not load balanced.
`logical_service_id` identifies the original dependency; `service_id`
identifies the actual instance. This is compute redundancy only: there is no
state replication, consensus, shared storage or network health-check delay.

## Metrics and comparison

The Phase 5 `metrics.Build` continues to count only root calls as business
requests. Service metrics count physical call attempts. The additive optional
`retry_attempts` field counts arrived dependency calls whose attempt ordinal is
above 1. The per-service report includes policy rejection counters and breaker
state/transitions when configured or observed. Existing schema version 1 is
retained because fields are optional and existing fields retain their meanings.
The `resiliencedemo` summary additionally counts all arrived service calls and
sums occupied slot-milliseconds across physical services.

```sh
cd backend
go run ./cmd/resiliencedemo -scenario all -seed 42 -summary
go run ./cmd/resiliencedemo -scenario retry -seed 42
```

Each pair uses the same offered workload, injected faults, seed, and horizon
(2000 ms), changing only the specified policies or adding a physical replica.
Replica and combined comparisons deliberately add capacity, so they are not
resource-normalized. Jitter and probabilistic failures share the existing
seeded RNG; changed execution paths may consume random draws differently.
Use multiple seeds for statistical comparisons; this demo is one deterministic
reference run, not a production performance guarantee.

Reference summary (seed 42):

| Scenario | Arrived | Success without | Success with | Mean success latency without/with (ms) | P95 without/with (ms) |
|---|---:|---:|---:|---:|---:|
| retry | 6 | 3 | 6 | 160 / 316 | 160 / 560 |
| circuit | 6 | 3 | 3 | 160 / 160 | 160 / 160 |
| rate | 18 | 12 | 8 | 285 / 172.5 | 460 / 260 |
| replica | 6 | 3 | 6 | 160 / 160 | 160 / 160 |
| combined | 12 | 3 | 8 | 160 / 175.625 | 160 / 285 |

The circuit case has two breaker rejections and reduces total occupied slot
milliseconds from 2370 to 1770. Rate limiting eliminates six queue overflow
rejections but causes ten rate rejections. The retry case dispatches five
additional attempts, and successful latency grows. The combined case does
not necessarily exercise every enabled policy (e.g. zero breaker rejections).

## Testing and limitations

```sh
go test -v ./internal/system ./internal/metrics ./cmd/resiliencedemo
go test -race ./...
go vet ./...
```

Tests cover bounded backoff, jitter replay, parent deadline cancellation,
sequential dependency semantics, non-retryable admission rejection, single
half-open probes, stale breaker outcomes, rate windows, round-robin routing,
all-down routing, input validation, metrics identity and comparison replay.

The existing per-service slot limits and bounded FIFO queues provide basic
resource isolation, but dedicated per-client bulkhead pools are not implemented.
No real network requests, actual application retries, external fault injection,
database replication, adaptive policies or production deployment are performed.
