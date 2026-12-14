# Phase 12.1 — Local application integration

## Scope

Adds Experiment Lab and Observability Center to the existing React application, a local-only Go API gateway, and a separate Python bridge. Reuses the existing Phase 10 fixed suite and Phase 9 nominal comparison script. Existing Go simulation, PostgreSQL, intelligence engine and Docker definitions are unchanged. The full Aero/Aqua/Aurora redesign, public security, deployment and portfolio are later Phase 12 work.

## Start and validate

From the repository root, stop only existing development servers listening on 5173/8081 (not PostgreSQL, CodeDNA or monitoring). Run `bash scripts/phase12-1-validate.sh` for Phase 11 regression plus the new tests. Start the local workspace with `bash scripts/phase12-1-start.sh`. In a second terminal run `python3 scripts/phase12-1-smoke.py --run` for a new real experiment, 96 trace and log checks, four nominal simulations, Phase 11 recommendation integration and live monitoring checks. Without `--run`, the smoke test archives the latest verified Phase 10 files instead of restarting the lab. The real suite restarts only the `failureverse-phase10` Compose project, so old in-memory Jaeger traces disappear; completed report data are preserved on disk. No volumes are deleted. Do not run the Phase 9/10 CLI scripts concurrently with a workspace job. Finish the active job before stopping the launcher. PostgreSQL and monitoring remain running after the launcher exits; use the existing Phase 10 stop script explicitly when desired.

## Local API (opt-in)

The Go route is disabled unless `FV_LOCAL_LAB_ENABLED=1` and a sufficiently long server-generated `FV_LOCAL_LAB_TOKEN` are present. The launcher generates a new token and passes it privately to the loopback Python bridge (port 8092); React never receives the token. The Go API restricts Host, Origin, methods and paths. POST requests need `X-FailureVerse-Local: 1` and an empty body. The bridge binds only to 127.0.0.1, checks its token and accepts only fixed actions. It is not a generic command runner or a public multi-user authorization system. Do not set these env variables on a public deployment or expose port 8092, Docker, Toxiproxy or monitoring ports externally. Public security is a separate phase.

| Method | Route under `/api/v1/lab/` | Behavior |
|---|---|---|
| GET | `status`, `history`, `monitors` | Job, archive list, live monitoring |
| POST | `archive` | Snapshot the latest complete Phase 10 reports |
| POST | `run` | Preserve old reports; restart only the fixed lab suite |
| POST | `compare/{archiveID}` | Generate four nominal simulations for the exact archived real report |
| GET | `reports/{archiveID}/{real|analysis|comparison}` | Fixed report types; null for missing comparison |
| GET | `traces/{archiveID}/{traceID}` | One normalized archived trace and correlated logs |

Only a single local job may run at once. The underlying scripts retain their existing run lock. Each subprocess has a 600-second safety timeout and the job log is `lab/reports/phase12-1/last-job.log`. The bridge is a local development service, not a durable distributed queue. Partial comparison failures can leave immutable simulation records created by the original API; retry can create additional records. No automatic database cleanup is performed. If a previous incomplete report set is present, its raw directory is preserved on the next run; if all four files exist but fail archive consistency, the new run fails closed before overwriting them. Inspect and preserve that failed set before retrying.

## Data and limitations

Archives are keyed by a digest of the exact `real.json`, with the original four report files, manifest, and optional comparison. Imports check 96 unique request/trace IDs, span counts per case, metrics equality and span-log correlation. Phase 10's existing semantic trace validator still runs on every new real suite. This archive consistency check is not cryptographic provenance or a replacement for that validator. Reports are local, ignored by Git, and not automatically published. The old Phase 9 comparison is not relabeled as a Phase 10 comparison; the compare action creates new simulations using the exact archive. The real suite uses a fixed synthetic three-service topology with four 24-request cases. Virtual time and wall-clock time differ; P95 excludes failed requests. Prometheus P95 is a histogram estimate of all recorded operation durations for a service; it is not equivalent to request-success P95. Live monitors may show a newer run than the selected archive. The trace UI shows parent/child hierarchy and inclusive duration bars, not a true timestamp waterfall. The normalized Phase 10 records do not retain absolute start times. Historical Jaeger links may stop working after a restart; archived spans and logs remain accessible.

## Manual acceptance

- Open Experiment Lab and Observability Center; inspect history, the measured metrics and the comparison.
- Select different archive requests, including outage and retry, inspect tree and correlated logs; verify all three monitoring targets are UP after a successful real run.
- Run Analyze evidence, export JSON, and open a stored simulation from the comparison. Inspect Intelligence Center top hypotheses from Phase 11.
- Verify old pages, narrow viewport, keyboard focus and local-only behavior. Do not mark Phase 12 as complete yet.
