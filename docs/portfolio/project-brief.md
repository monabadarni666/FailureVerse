# FailureVerse — Project brief

**Author:** Mona Badarni | **Focus:** distributed systems, backend engineering, reliability, observability and experimentation.

## Problem and approach

Understanding a distributed failure requires more than observing a single failed request. A dependency outage, exhausted queue or latency increase can propagate through multiple services. FailureVerse is a local portfolio platform for designing a topology, testing faults in a repeatable model, comparing measured behavior against a real synthetic lab, and asking what would change if a bounded resilience pattern were introduced.

The project separates an experiment from its interpretation. A topology or congestion warning is a testable hypothesis, not proof of root cause; a simulated result is not a production prediction.

## Four distinct capabilities

1. **Design and simulation:** build a service topology and workload/fault scenario; use bounded, seeded discrete-event execution and compare recorded metrics and events.
2. **Real lab:** inject controlled payment failure or latency via Toxiproxy in a separate three-service synthetic HTTP topology. Record request outcomes and compare success counts to nominal simulations.
3. **Explainable intelligence:** analyze transitive callers, queue/timeout evidence and constrained resilience hypotheses; evaluate one alternative using a copied baseline.
4. **Operational packaging:** separate private development and isolated demo data, validate changes through CI, and publish a no-backend static portfolio.

## Engineering trade-offs

| Choice | Benefit | Limitation |
| --- | --- | --- |
| Virtual-time event simulation | Repeatable bounded scenario exploration | Not a production traffic or hardware model |
| PostgreSQL run snapshots | Comparable historical inputs and evidence | Storage and retention require operator management |
| Single-change what-if | Interpretability and immutable baseline | Not an optimizer; variants can consume more resources |
| Local experiment lab | Instrumented, controlled empirical evidence | Small synthetic topology; not production traffic |
| Static public portfolio | No public database, service credentials or paid VM | Cannot execute interactive backend simulations remotely |

## Demonstrated evidence

The recorded local run had 96 correlated request traces and 577 spans; the corresponding four nominal scenarios matched the observed success counts. A separate seed-42 example increased successful requests from 9/12 to 12/12 using an independent replica, with an unchanged baseline.

See [the full evidence report](experiments.md) for exact cases, latency values and scope. See [architecture](architecture.md) and [demo script](demo-script.md) for a technical walkthrough.
