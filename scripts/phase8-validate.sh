#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT="$PWD"
for cmd in node npm go docker python3 curl git; do command -v "$cmd" >/dev/null || { echo "ERROR: missing $cmd"; exit 1; }; done
node -e 'const [a,b]=process.versions.node.split(".").map(Number);if(!((a===20&&b>=19)||(a===22&&b>=12)||a>22)){console.error("Use Node 22.12+ (LTS recommended)");process.exit(1)}'
[ -f .env.phase7 ] && git check-ignore -q .env.phase7 || { echo 'ERROR: existing ignored .env.phase7 required'; exit 1; }
docker info >/dev/null || { echo 'ERROR: start Docker Desktop'; exit 1; }
python3 - <<'PY'
import socket
for port in (8081,5173):
    with socket.socket() as s:
        s.settimeout(1)
        if s.connect_ex(('127.0.0.1',port)) == 0: raise SystemExit(f'ERROR: port {port} is occupied; stop its existing process first')
PY
echo '===== FRONTEND DEPENDENCIES, TESTS AND BUILD ====='
(cd frontend; if [ -f package-lock.json ]; then npm ci; else npm install; fi; npm audit; npm audit --omit=dev; npm test; npm run build)
echo '===== BACKEND REGRESSION ====='
(cd backend; go vet ./...; go test -count=1 ./...; go test -race -count=1 ./...)
set -a
source .env.phase7
set +a
export PLATFORM_PORT=8081
docker compose --env-file .env.phase7 -f compose.phase7.yaml up -d --wait
(cd backend; go test -tags postgres_integration -count=1 ./internal/platform)
TMP=$(mktemp -d)
API_PID=''; WEB_PID=''
cleanup(){ for pid in "$WEB_PID" "$API_PID"; do if [ -n "$pid" ]; then kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true; fi; done; rm -rf "$TMP"; }
trap cleanup EXIT
(cd backend; go build -o "$TMP/platform" ./cmd/platform)
"$TMP/platform" > "$TMP/api.log" 2>&1 & API_PID=$!
wait_url(){ local url="$1" pid="$2" log="$3"; for ((i=0;i<60;i++)); do if ! kill -0 "$pid" 2>/dev/null; then cat "$log"; return 1; fi; if curl -fsS --max-time 1 "$url" >/dev/null 2>&1; then return 0; fi; sleep 1; done; cat "$log"; return 1; }
wait_url http://127.0.0.1:8081/health "$API_PID" "$TMP/api.log"
(cd frontend; exec node node_modules/vite/bin/vite.js) > "$TMP/web.log" 2>&1 & WEB_PID=$!
wait_url http://127.0.0.1:5173/health "$WEB_PID" "$TMP/web.log"
curl -fsS http://127.0.0.1:5173/ | grep -q 'FailureVerse'
python3 scripts/phase8-smoke.py
# Confirm original tracked backend and DB configuration were not changed.
git diff --exit-code HEAD -- backend compose.phase7.yaml scripts/phase7-validate.sh
git diff --check
printf '\n===== PHASE 8 AUTOMATED VALIDATION PASSED =====\nManual browser acceptance is still required. PostgreSQL remains running; no volume was deleted.\n'
