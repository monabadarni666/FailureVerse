#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
for cmd in docker python3 lsof; do command -v "$cmd" >/dev/null; done
docker info >/dev/null
for port in 3000 9090 16686; do
  if lsof -nP -iTCP:"$port" -sTCP:LISTEN >/dev/null 2>&1; then
    echo "ERROR: port $port occupied; stop its owning process or the previous Phase 10 stack"; exit 1
  fi
done
mkdir -p lab/reports/phase10
mkdir lab/.run-lock || { echo 'ERROR: lab run lock already exists'; exit 1; }
export FV_GRAFANA_PASSWORD=$(python3 -c 'import secrets; print(secrets.token_urlsafe(32))')
COMPOSE=(docker compose -p failureverse-phase10 -f compose.phase9.yaml -f compose.phase10.yaml)
REPORT=lab/reports/phase10
TMP=$(mktemp "$REPORT/.real-XXXXXX")
cleanup(){ local status=$?; trap - EXIT; if [ "$status" -ne 0 ]; then "${COMPOSE[@]}" logs --tail 50 >&2 || true; "${COMPOSE[@]}" down >&2 || true; fi; rm -f "$TMP"; rmdir lab/.run-lock; exit "$status"; }
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
"${COMPOSE[@]}" config -q
"${COMPOSE[@]}" pull jaeger prometheus grafana toxiproxy >&2
"${COMPOSE[@]}" build gateway >&2
"${COMPOSE[@]}" up -d --no-build jaeger prometheus grafana gateway order payment toxiproxy >&2
python3 - <<'PY'
import time,urllib.request,json
op=urllib.request.build_opener(urllib.request.ProxyHandler({}))
for url in ['http://127.0.0.1:16686/api/v3/services','http://127.0.0.1:9090/-/ready','http://127.0.0.1:3000/api/health']:
    for i in range(90):
        try:
            with op.open(url, timeout=2) as r:
                if r.status==200: break
        except OSError: pass
        time.sleep(1)
    else: raise SystemExit('ERROR: monitor unavailable: '+url)
PY
"${COMPOSE[@]}" run --rm --no-deps -T runner > "$TMP" 2> "$REPORT/runner.log" || { cat "$REPORT/runner.log" >&2; exit 1; }
mv "$TMP" "$REPORT/real.json"
if ! python3 -u scripts/phase10-analyze.py; then
    "${COMPOSE[@]}" logs --no-color --no-log-prefix gateway order payment > "$REPORT/services.log" 2>&1 || true
    exit 1
fi
"${COMPOSE[@]}" logs --no-color --no-log-prefix gateway order payment > "$REPORT/services.log" 2>&1
python3 - <<'PY'
import json,pathlib
p=pathlib.Path('lab/reports/phase10')
rows=[]
for name in ('runner.log','services.log'):
    for line in (p/name).read_text().splitlines():
        try: r=json.loads(line)
        except ValueError: continue
        if r.get('event')=='span_completed': rows.append(r)
        if r.get('event') in ('telemetry_export_error','telemetry_queue_full'): raise SystemExit('ERROR: telemetry loss')
expected={(s['traceID'].lower().zfill(32),s['spanID'].lower().zfill(16)) for t in json.loads((p/'traces.json').read_text()) for s in t['spans']}
actual={(r['trace_id'],r['span_id']) for r in rows}
assert expected <= actual, 'Missing correlated span logs'
(p/'logs.jsonl').write_text(''.join(json.dumps(r)+'\n' for r in rows))
print('PASS: structured logs correlate with archived traces')
PY
printf '\n===== PHASE 10 OBSERVABILITY VALIDATION PASSED =====\nThe local monitoring stack remains running for browser inspection.\n'
