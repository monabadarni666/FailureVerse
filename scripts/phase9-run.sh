#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
for cmd in docker python3; do command -v "$cmd" >/dev/null; done
docker info >/dev/null
mkdir -p lab/reports
mkdir lab/.run-lock || { echo 'ERROR: another lab run or stale lab/.run-lock'; exit 1; }
COMPOSE=(docker compose -p failureverse-phase9 -f compose.phase9.yaml)
TMP=$(mktemp lab/reports/.real-XXXXXX)
cleanup(){ local status=$?; trap - EXIT; if [ "$status" -ne 0 ]; then "${COMPOSE[@]}" logs --tail 30 >&2 || true; fi; "${COMPOSE[@]}" down --remove-orphans >&2 || { echo 'WARNING: lab teardown failed' >&2; status=1; }; rm -f "$TMP"; rmdir lab/.run-lock; exit "$status"; }
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
"${COMPOSE[@]}" config -q
"${COMPOSE[@]}" build gateway >&2
"${COMPOSE[@]}" up -d --no-build gateway order payment toxiproxy >&2
"${COMPOSE[@]}" run --rm --no-deps -T runner > "$TMP"
python3 - "$TMP" <<'PY'
import json,sys
r=json.load(open(sys.argv[1]))
assert r['schema_version']==1 and len(r['cases'])==4
for c in r['cases']:
    print(c['case'], c['metrics'])
PY
mv "$TMP" lab/reports/real-latest.json
printf '\nPASS: Real lab cases recorded in lab/reports/real-latest.json\n'
