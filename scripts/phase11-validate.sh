#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT="$PWD"
for cmd in node npm go docker python3 curl git; do command -v "$cmd" >/dev/null || { echo "ERROR: missing $cmd"; exit 1; }; done
[ -f .env.phase7 ] && git check-ignore -q .env.phase7 || { echo 'ERROR: existing ignored .env.phase7 required'; exit 1; }
docker info >/dev/null || { echo 'ERROR: start Docker Desktop'; exit 1; }
python3 - <<'PY'
import socket
for port in (8081,5173):
    with socket.socket() as s:
        s.settimeout(1)
        if s.connect_ex(('127.0.0.1',port))==0:
            raise SystemExit(f'ERROR: port {port} in use; stop only your development process on that port')
PY
printf '\n===== PHASE 11 FRONTEND =====\n'
(cd frontend; npm ci; npm audit; npm audit --omit=dev; npm test; npm run build)
printf '\n===== GO ENGINE, API, REGRESSION AND RACE =====\n'
(cd backend; go vet ./...; go test -count=1 ./...; go test -race -count=1 ./...)
printf '\n===== PHASE 9/10 PYTHON REGRESSION =====\n'
python3 -m unittest discover -s lab -p 'test_*.py' -v
set -a
source .env.phase7
set +a
export PLATFORM_PORT=8081
printf '\n===== POSTGRESQL INTEGRATION =====\n'
docker compose --env-file .env.phase7 -f compose.phase7.yaml up -d --wait
(cd backend; go test -tags postgres_integration -count=1 ./internal/platform)
TMP=$(mktemp -d)
API_PID=''; WEB_PID=''
cleanup(){ local status=$?; trap - EXIT; if [ "$status" -ne 0 ]; then for file in "$TMP/api.log" "$TMP/web.log"; do [ ! -f "$file" ] || tail -n 80 "$file" >&2; done; fi; for pid in "$WEB_PID" "$API_PID"; do if [ -n "$pid" ]; then kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true; fi; done; rm -rf "$TMP"; exit "$status"; }
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
(cd backend; go build -o "$TMP/platform" ./cmd/platform)
"$TMP/platform" > "$TMP/api.log" 2>&1 & API_PID=$!
wait_url(){ local url="$1" pid="$2"; for ((i=0;i<60;i++)); do if ! kill -0 "$pid" 2>/dev/null; then return 1; fi; if curl --noproxy '*' -fsS --max-time 1 "$url" >/dev/null 2>&1; then return 0; fi; sleep 1; done; return 1; }
wait_url http://127.0.0.1:8081/health "$API_PID"
(cd frontend; exec node node_modules/vite/bin/vite.js) > "$TMP/web.log" 2>&1 & WEB_PID=$!
wait_url http://127.0.0.1:5173/health "$WEB_PID"
curl --noproxy '*' -fsS http://127.0.0.1:5173/ | grep -q FailureVerse
printf '\n===== EXISTING API SMOKE =====\n'
python3 scripts/phase8-smoke.py
printf '\n===== PHASE 11 REAL API SMOKE =====\n'
python3 scripts/phase11-smoke.py
git diff --check
git diff --cached --check
printf '\n===== PHASE 11 AUTOMATED VALIDATION PASSED =====\nManual browser acceptance remains. PostgreSQL and Phase 10 monitoring were not stopped.\n'
