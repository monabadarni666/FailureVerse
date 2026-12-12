# Phase 5 — Metrics and Reports

The metrics package consumes the original service configuration and a successful
`system.Result`. It does not change the simulation engine, calls, or event log.
The report is versioned (`schema_version: 1`) and uses virtual milliseconds.

## Measurement definitions

- Observation interval: from virtual time zero to the requested final horizon.
- Arrived: the `REQUEST_ARRIVED` event was dispatched. Calls planned after the
  horizon or cancelled before arrival are separately counted as `not_arrived`.
- Business outcomes count root calls only (`parent_id` absent). Service outcomes
  count individual arrived service calls. A failed dependency is not another
  failed business request.
- `failed`, `timed_out`, and `cancelled` are disjoint terminal statuses;
  `unsuccessful` is their sum. `incomplete` is arrived but not terminal.
- Success/error/timeout rates use terminal arrived calls as denominator. A
  timeout is direct, not inferred from a downstream dependency failure. The
  `completion_rate` and `success_of_arrived_rate` use all arrived calls as
  denominator, including incomplete ones. Rates are fractions from 0 to 1.
- Throughput is successful terminal calls / observation seconds, not wall time
  and not the instantaneous peak arrival rate.
- Successful latency is end minus arrival for successful calls only; terminal
  latency includes all terminal arrived calls. Percentiles are nearest-rank:
  sorted values at one-based rank ceil(p*n). Empty distributions and undefined
  ratios use JSON null, never zero. At horizon zero all time-based ratios are null.
- Queue wait distribution uses start minus arrival for started calls (including
  zero waits). Queue area includes all queued calls, even if timed out or still
  waiting at the horizon. Average depth = queue area / horizon.
- Busy slot time sums start-to-end intervals, clipped to the horizon for active
  calls. This includes time waiting for synchronous downstream dependencies.
  Slot utilization = busy-slot milliseconds / (configured capacity * horizon).
  It is not CPU utilization and uses total configured capacity even during outages.
- Availability = (horizon - observed outage milliseconds) / horizon. It measures
  explicit service outage state, not success rate or production SLA. Latency and
  partial failures do not count as outage time.
- Recovery is reported per outage. Restore time comes from SERVICE_RECOVERED;
  first success is the first completed successful call arriving at or after that
  restoration and completing before the next observed outage for that service.
  Restore-to-success and outage-to-success are measured separately. Missing
  observations are null, not proof that recovery failed. No traffic means no
  observed recovery success. An ongoing outage is clipped at the horizon.
- `event_counts` counts dispatched events; raw event order is preserved in the
  full report. Cancelled pending events are not counted as dispatched events.
- Retry attempts are not modeled until Phase 6. Do not infer retry counts from
  service calls. No confidence intervals or production guarantees are implied.

## CLI

From `backend`:

    go run ./cmd/faultdemo -scenario outage -seed 42 -report -summary
    go run ./cmd/faultdemo -scenario outage -seed 42 -report > tmp/outage-report.json

`-report -summary` includes configuration and computed metrics; `-report` also
includes the original result (calls, snapshots, events). Without `-report` the
Phase 4 CLI output remains unchanged. Create the `tmp` directory before exporting.

## Reference results (seed 42, horizon 2000 ms)

| Scenario | Successful | Unsuccessful | Success/s | Mean success latency ms | P95 ms |
|---|---:|---:|---:|---:|---:|
| baseline | 6 | 0 | 3 | 160 | 160 |
| outage | 3 | 3 | 1.5 | 160 | 160 |
| latency | 6 | 0 | 3 | 301.6667 | 410 |
| partial | 1 | 5 | 0.5 | 160 | 160 |
| timeout | 0 | 6 | 0 | null | null |
| spike | 12 | 6 | 6 | 285 | 460 |

Payment outage: starts at 150 ms, restores at 400 ms, next observed successful
payment completes at 530 ms. Availability is 87.5%; restore-to-success is 130 ms;
outage-to-success is 380 ms. These are model observations, not production SLAs.

## Tests

    go test -v ./internal/metrics
    go test -race ./...
    go vet ./...

Tests cover percentile definitions, queue and slot integration, horizon censoring,
timeouts, root/call accounting, recovery, zero horizons, deterministic replay and
non-mutation, invalid input, and pre-arrival cancellation accounting. The package
assumes trusted simulator output; it is not a general-purpose JSON validator.
