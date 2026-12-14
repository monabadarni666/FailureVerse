#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
[ -f .env.phase7 ] || { echo 'ERROR: existing .env.phase7 is required'; exit 1; }
for cmd in python3 go docker curl node npm lsof; do command -v "$cmd" >/dev/null; done
for port in 5173 8081 8092; do
  if lsof -nP -iTCP:"$port" -sTCP:LISTEN >/dev/null 2>&1; then echo "ERROR: port $port occupied; stop only the previous FailureVerse development process"; exit 1; fi
done
[ -f frontend/node_modules/vite/bin/vite.js ] || (cd frontend && npm ci)
set -a
source .env.phase7
set +a
export PLATFORM_PORT=8081 FV_LOCAL_LAB_ENABLED=1
export FV_LOCAL_LAB_TOKEN=$(python3 -c 'import secrets; print(secrets.token_urlsafe(48))')
docker compose --env-file .env.phase7 -f compose.phase7.yaml up -d --wait
TMP=$(mktemp -d); API_PID=''; BRIDGE_PID=''; WEB_PID=''
cleanup(){ local status=$?; trap - EXIT; if [ "$status" -ne 0 ]; then for f in "$TMP/api.log" "$TMP/bridge.log" "$TMP/web.log"; do [ ! -f "$f" ] || tail -n 40 "$f" >&2; done; fi; for pid in "$WEB_PID" "$BRIDGE_PID" "$API_PID"; do [ -z "$pid" ] || kill "$pid" 2>/dev/null || true; done; for pid in "$WEB_PID" "$BRIDGE_PID" "$API_PID"; do [ -z "$pid" ] || wait "$pid" 2>/dev/null || true; done; rm -rf "$TMP"; exit "$status"; }
trap cleanup EXIT
trap 'exit 0' INT TERM
(cd backend && go build -o "$TMP/platform" ./cmd/platform)
"$TMP/platform" > "$TMP/api.log" 2>&1 & API_PID=$!
python3 -u lab/workspace.py > "$TMP/bridge.log" 2>&1 & BRIDGE_PID=$!
(cd frontend && exec node node_modules/vite/bin/vite.js) > "$TMP/web.log" 2>&1 & WEB_PID=$!
for ((i=0;i<60;i++)); do
  kill -0 "$API_PID" "$BRIDGE_PID" "$WEB_PID" 2>/dev/null || { echo 'ERROR: startup process exited'; exit 1; }
  if curl --noproxy '*' -fsS --max-time 2 http://127.0.0.1:5173/api/v1/lab/status >/dev/null 2>&1 && curl --noproxy '*' -fsS --max-time 2 http://127.0.0.1:5173/health >/dev/null 2>&1; then break; fi
  sleep 1
done
curl --noproxy '*' -fsS --max-time 5 http://127.0.0.1:5173/health >/dev/null
curl --noproxy '*' -fsS --max-time 5 http://127.0.0.1:5173/api/v1/lab/status
printf '\nPASS: Phase 12.1 local workspace ready at http://127.0.0.1:5173\nKeep this terminal open. Finish any active lab job before Ctrl+C.\n'
while kill -0 "$API_PID" "$BRIDGE_PID" "$WEB_PID" 2>/dev/null; do sleep 2; done
echo 'ERROR: workspace process exited'; exit 1
