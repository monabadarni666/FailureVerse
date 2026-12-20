# Selected API contract

This is a concise guide to the paths exercised by stored-run, intelligence and local lab tests. It is not an exhaustive OpenAPI specification. Paths are served by the local platform and, where explicitly allowed, the isolated demo gateway. The GitHub Pages site has no API.

## Platform

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/health` | Backend/database health |
| GET / POST | `/api/v1/projects` | List / create modeled projects |
| GET / POST | `/api/v1/scenarios` | List / create workload and fault scenarios |
| GET / POST | `/api/v1/simulations` | List / submit seeded simulation |
| GET | `/api/v1/simulations/{runID}/metrics` | Stored run metrics |
| GET | `/api/v1/intelligence/{runID}` | Explainable findings from stored run |
| POST | `/api/v1/intelligence/{runID}/evaluate` | Evaluate exactly one what-if change |
| POST | `/api/v1/intelligence/lab` | Analyze a narrow, imported aggregate lab report |

The smoke tests exercise the actual project/scenario/simulation payloads and response contracts. See [demo-check.py](../../scripts/demo-check.py) and [Phase 11 smoke test](../../scripts/phase11-smoke.py). Do not treat this table as authorization for every method/route; the gateway explicitly allowlists supported paths and requires a valid demo credential. JSON mutations must have a permitted origin.

For example, the internal what-if payload `{"kind":"replica","target":"payment"}` is appropriate for the seeded, stored payment-outage run. The response includes baseline and variant reports, proposed configuration and `persisted:false`; invalid changes fail validation. The engine is heuristic, not a model inference API.

## Development-only lab routes

Prefix: `/api/v1/lab/`. The local Go adapter must be enabled by the launcher and restricts host, origin, allowed paths and methods. The bridge token remains server-side. Local POST actions require an explicit local header and an empty body.

| Method | Suffix | Purpose |
| --- | --- | --- |
| GET | `status`, `history`, `monitors` | Job state, archive history, monitoring |
| POST | `run`, `archive` | Execute fixed suite or snapshot latest complete reports |
| POST | `compare/{archiveID}` | Nominal simulations for the selected real archive |
| GET | `reports/{archiveID}/{real\|analysis\|comparison}` | Selected archived report |
| GET | `traces/{archiveID}/{traceID}` | Archived trace and correlated logs |

All lab routes are denied by the isolated demo. Do not expose the Go development port, Python bridge, fault control, monitoring endpoints, or database to the internet. See [Phase 12.1 integration](../phase12-1-application-integration.md) for exact local constraints.
