# Phase 3: Service and Dependency Models

## Model semantics

The system model builds on the discrete-event simulation engine. All times are virtual milliseconds. The engine remains single-threaded.

- Each service has a positive concurrency capacity, a bounded FIFO queue, a positive local processing time, and optional uniformly distributed integer jitter (0 through JitterMS inclusive, limited to 1,000,000,000 ms).
- Dependencies are required synchronous calls, executed sequentially in configuration order after local processing. The caller retains its concurrency slot while waiting for a child. A failed child fails its parent and prevents subsequent dependency calls.
- The dependency graph must be a DAG. Unknown dependencies, duplicate IDs and edges, cycles, invalid capacities and invalid workload configurations are rejected.
- Traffic is generated at StartMS + i * IntervalMS (zero interval represents a burst). All root arrivals are scheduled at initialization, including those beyond the run horizon.
- RequestID identifies one logical business request; CallID identifies one service invocation. ParentID links child calls to callers. A shared downstream service can receive multiple distinct calls for one logical request.
- At each arrival, the model reserves a free slot, queues the call, or rejects it with QUEUE_FULL. The earliest queued call is admitted when a slot is released. A slot is reserved before a REQUEST_STARTED event is dispatched; REQUEST_QUEUED records a transition already made at arrival. Terminal events apply final status and release slots. Same-time events follow engine insertion-ID order.
- Root requests alone are counted in successful, failed, and incomplete request totals. Incomplete includes scheduled future arrivals, queued calls, active calls, and calls waiting on dependencies. A finite horizon does not turn incomplete requests into failures.
- PeakActive, PeakQueue and Rejected are per-service counters, while Active and QueueDepth are snapshots at the horizon. Rejected counts local queue-full rejections, not propagated failures.
- The processed-event budget and call-count limit bound this model's execution but are not complete CPU/memory quotas. On validation or runtime error, Simulate returns an error instead of a successful result.

## Run

From backend/:

```sh
go run ./cmd/systemdemo -seed 42
go test -v ./internal/system ./internal/simulation
```

The example is gateway -> order -> payment, then inventory. It sends six logical requests at 10 ms intervals. It uses fixed processing times and therefore seed changes do not alter the demo's event timing; optional jitter and seeded replay are tested independently.

Expected reference run: 2 successful, 4 failed, 0 incomplete logical requests; 18 service calls; 67 events; 0 pending events at 1000 ms. Payment peaks at 1 active and 1 queued call, rejecting 3 calls. Gateway rejects 1 call. These are results of the sample model, not production measurements.

## Limitations

No network delay, asynchronous calls, parallel fan-out, external fault injection, request cancellation, timeouts, retries, replicas, or real service availability behavior yet. The model is a deliberately simplified request-level abstraction. Later phases will add fault behavior, metrics, and resilience mechanisms.
