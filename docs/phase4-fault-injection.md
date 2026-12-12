# Phase 4: Failure Injection Engine

## API and model semantics

`system.Simulate` remains the backward-compatible baseline entry point.
`system.SimulateScenario(config, scenario, seed, horizon, maxEvents)` accepts a base workload, scheduled faults, and additional workloads (`TrafficSpikes`). Time is virtual integer milliseconds. The engine is single-threaded and all experiments are simulated, never sent to live services.

Fault intervals are half-open: `[StartMS, StartMS + DurationMS)`. Control events are scheduled before workload arrivals; at a common timestamp, end controls precede start controls, and other ties use the engine's stable scheduling ID order. Overlapping faults of the same kind on the same service are rejected; different fault kinds may overlap. Simultaneous faults on different services are applied in stable scenario order (which can affect attribution).

- `OUTAGE`: immediately marks the service unavailable, fails its admitted and queued calls, and rejects new arrivals with `SERVICE_UNAVAILABLE`. Recovery permits new arrivals; it does not resurrect failed calls. Calls already terminal are unaffected. Scheduled future arrivals are evaluated when they arrive.
- `LATENCY`: adds `ExtraLatencyMS` to local processing time sampled at `REQUEST_STARTED`. Work that has already begun is not retroactively changed. This models extra service processing delay, not packet-level networking.
- `PARTIAL_FAILURE`: at local processing completion, the current failure probability (`FailureBPS / 10000`) is evaluated with the engine's seeded PRNG. `5000` means 50%, not a guarantee that exactly half of a finite sample fail. `10000` means every eligible call fails. Zero is represented by no fault. Affected calls fail before invoking further dependencies.
- `TimeoutMS`: optional per-service deadline counted from arrival, including queueing and synchronous dependency waits. Zero disables the deadline. A deadline wins a tie with a successful completion. The deadline event is followed by a terminal `REQUEST_TIMED_OUT` event. A timed-out child fails its waiting parent; a timed-out parent cancels its outstanding descendants.
- `TrafficSpikes`: each additional workload creates extra root arrivals at its configured start and interval, with unique request and call IDs. `TRAFFIC_SPIKE_STARTED` records its start. It does not change service capacity.

## Cancellation and capacity

`Engine.Cancel(id)` physically removes a pending event from the heap. It returns false for unknown or already dispatched IDs. Cancellation scans the heap in O(n) and then removes the item in O(log n); this deliberately trades cancellation performance for implementation simplicity. Remaining events retain their original ordering. Call cancellation removes pending arrival/start/processing/deadline events, removes queued calls from FIFO, and releases held capacity when the terminal event is dispatched. A cancelled child does not advance a parent that is already finishing. `CANCELLED` represents a child aborted because its caller is no longer waiting. Cancellation assumes cooperative simulated service work, not a guarantee about real-world cancellation or rollback.

Root `FAILED`, `TIMED_OUT`, and `CANCELLED` are counted as failed logical requests, while individual service-call states remain visible. A run horizon may leave calls incomplete. Local `Rejected` still means queue-full rejection; `OutageRejected` counts new arrivals rejected because of an outage. `Available`, `ExtraLatencyMS`, and `FailureBPS` are service state at the horizon. The event log records dispatched events, and cancelled pending events do not appear as completed work.

The engine uses a shared PRNG for jitter and partial failure. Same seed/configuration/engine version and operation order reproduce the same results; different scenarios can consume draws differently. This is not a paired common-random-number experiment guarantee. No automatic retries, circuit breakers, asynchronous dependencies, replicas, persistence, production-grade resource quotas, network-level fault models, or real fault injection are implemented here. Fault controls and root arrivals are bounded by the event budget at initialization; subsequent dispatch and call counts are also bounded. These are not complete CPU/memory limits.

## Run and verify

From `backend/`:

```sh
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
go run ./cmd/faultdemo -scenario outage -seed 42
go run ./cmd/faultdemo -scenario outage -seed 42 -summary
```

Modes: `baseline`, `outage`, `latency`, `partial`, `timeout`, `spike`. The fault demo intentionally uses a different workload and capacities than the Phase 3 system demo, to provide a baseline without overload. Compare fault demo modes with each other, not with Phase 3. At seed 42 and a 2000 ms horizon, the reference counts are:

| Mode | Success | Failed | Incomplete | Calls | Events |
| --- | ---: | ---: | ---: | ---: | ---: |
| baseline | 6 | 0 | 0 | 24 | 96 |
| outage | 3 | 3 | 0 | 21 | 81 |
| latency | 6 | 0 | 0 | 24 | 102 |
| partial | 1 | 5 | 0 | 19 | 78 |
| timeout | 0 | 6 | 0 | 18 | 72 |
| spike | 12 | 6 | 0 | 54 | 222 |

The spike adds 12 requests, so its denominator is 18 rather than 6. These are sample simulation outcomes, not measured production behavior. Phase 5 will implement rigorous metrics and reporting.
