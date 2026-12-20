# Experimental evidence and interpretation

All values here are from recorded project experiments supplied in the original local workflow. They are deliberately frozen and not presented as current cloud measurements.

## 1. Archived real HTTP experiment (14 December 2026)

The selected archived local experiment used a synthetic Gateway → Order → Payment topology with Toxiproxy fault control. Four cases sent 24 requests each. The validation reported 96 unique correlated request traces and 577 spans, three healthy scrape targets, six Grafana panels and structured logs correlated with archived traces. These totals describe one complete recorded suite.

| Case | Requests | Successful | Failed | Success rate | P95 success (ms) | Spans |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Baseline | 24 | 24 | 0 | 100.00% | 47.562 | 144 |
| Outage | 24 | 14 | 10 | 58.33% | 43.563 | 134 |
| Latency | 24 | 24 | 0 | 100.00% | 170.583 | 144 |
| Outage + retry | 24 | 15 | 9 | 62.50% | 203.480 | 155 |
| Total | 96 | 77 | 19 | — | — | 577 |

The success counts of the paired nominal simulations matched each recorded case (24/24, 14/24, 24/24, 15/24). This is a comparison of success outcomes on one small synthetic experiment suite. It does **not** validate simulation latency accuracy, prove causality, or establish production generalization. The real and virtual clocks differ.

**Interpretation:**
- Baseline completed all requests.
- Outage had ten failed requests. Since failed requests are excluded from successful P95, the shorter P95 is not an improvement in overall service quality.
- Latency retained 24 successes but P95 rose from 47.562 ms to 170.583 ms.
- Outage + retry recovered one additional success relative to the recorded outage, but nine still failed and successful P95 rose to 203.480 ms. This illustrates a trade-off in this run, not a general claim that retry always improves availability.

The results are preserved in the static [portfolio evidence source](../../portfolio/assets/evidence.js) and this [machine-readable summary](evidence.json). Raw experiment archives, logs and trace IDs remain ignored and local. Do not mix results from a newer run or earlier failed validation attempt with this evidence.

## 2. Separate deterministic what-if example

A seeded payment-outage model (seed 42, 12 workload requests) produces the following observed result:

| Variant | Successful | Success rate |
| --- | ---: | ---: |
| Original immutable baseline | 9/12 | 75% |
| Independent replica | 12/12 | 100% |

Three additional requests succeeded, an increase of 25 percentage points in this example. The evaluator recomputes a variant under the same seed and bounds, returns `persisted:false` and leaves the baseline report unchanged. It adds independent capacity; it does not replicate state or simulate common-cause failures. The two scenarios are not resource-normalized.

This example is **separate** from the 96-request real lab measurements.

## 3. Local health-endpoint benchmark

An operator-reported demo smoke run on the MacBook Air M1 environment on 20 December 2026 measured 30 authenticated `GET /health` requests at concurrency 2. Reported values:

| Endpoint | Requests | Concurrency | Median | P95 | Observed completion rate |
| --- | ---: | ---: | ---: | ---: | ---: |
| GET /health, local demo | 30 | 2 | 1.876395 ms | 5.246750 ms | 846.834677 requests/s |

This lightweight loopback health check is not simulator throughput, an external network load test, a saturation benchmark, or a production capacity claim. The measured response includes this specific local client, gateway, backend and database health path. Subsequent runs will vary. The source was the user-supplied `scripts/demo-check.py` terminal output, not independently measured here.

## Reproducing and reviewing

- Use [setup and operations](setup-and-operations.md) for the isolated demo and optional full local lab.
- A new real run produces new timing values; compare only its own archive to corresponding nominal simulations.
- The public portfolio replays archived aggregate counts, not request event order or live telemetry.
- Preserve evidence privately; never upload `.env.demo`, developer DB contents, raw logs or arbitrary traces to the public site.
- See [validation and limitations](validation.md) for CI, smoke scope and remaining review.
