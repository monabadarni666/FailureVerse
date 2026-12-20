# Validation, limitations and security

## Test layers

| Layer | Reused application tests/checks |
| --- | --- |
| Go backend | go vet, go test, go test -race; simulation, platform, metrics and intelligence packages |
| UI | npm test and build, TypeScript checks, npm audit |
| Python lab | unittest discovery; trace normalization, correlation, workspace archive and access checks |
| Isolated demo | Compose health, valid/invalid credential handling, lab route denial, same-origin/body-size behavior, seeded API what-if and immutable baseline |
| Browser | Playwright desktop navigation, intelligence and hosted evidence, mobile rendering, page exception checks |
| Pages | Public artifact allowlist, evidence invariants and browser smoke under project subpath |
| Phase 12.8 | Documentation links, diagrams, evidence consistency, history SHA-256 and existing source/Pages boundary |

The existing main workflow is [failureverse-ci.yml](../../.github/workflows/failureverse-ci.yml); the independent static publishing workflow is [failureverse-pages.yml](../../.github/workflows/failureverse-pages.yml). A previous operator-confirmed successful main CI is [run 50665864765 for eb7e741](https://github.com/monabadarni666/FailureVerse/actions/runs/50665864765). A later README commit triggered another CI run. Do not assume any latest run is successful before checking its actual conclusion.

## Current documentation verification

From the repo root:

```bash
python3 scripts/phase12-8-docs-validate.py
python3 scripts/phase12-7-pages-validate.py
```

The first validates this documentation bundle; it does not run Docker, validate security comprehensively, or replace the regression CI. The second checks the public artifact allowlist and archived data. Recheck the actual Pages URL via the [publication guide](../phase12-7-github-pages.md).

The existing demo UI and browser checks are separate. For comprehensive regression where the local dev setup is initialized and ports are free, follow the existing [demo validation guide](../phase12-production-demo.md); its historical VM instructions are optional and not used for free hosting.

## Security model and known boundaries

- The isolated local demo requires a shared Basic Auth credential, serves a separate synthetic data store and limits request routes, bodies, origins and concurrency. User accounts, per-user isolation, distributed rate limiting and durable quotas are not provided. Do not present it as hardened multi-tenant SaaS.
- The bridge is opt-in and local, with a server-side token and fixed commands. No live experiment API is exposed by the demo or Pages.
- The public portfolio serves a small approved static artifact and makes no runtime backend API calls. It contains no password form, private raw traces or developer DB.
- A local benchmark or a CI pass is not a comprehensive security audit, accessibility certification, simulation accuracy proof, or production performance commitment.
- Review screenshot contents manually before any public commit. Rotate exposed credentials if a leak is found, and keep raw logs, database backups and env files private.
- Container tags and action majors are not immutable digests; stricter supply-chain hardening belongs to a reviewed audit. Do not change them blindly to claim compliance.
- The recommendation engine is heuristic. It cannot infer a real incident's root cause, prove production reliability, or optimize arbitrary configurations.

## Final evidence gates

Before the release, confirm the actual current main CI and Pages status, review the site on desktop/mobile and with keyboard focus, check the selected screenshots and recorded video for private content, and run the later final project audit. A successful docs validator alone is not a release approval.
