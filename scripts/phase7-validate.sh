#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
command -v docker >/dev/null || { echo 'ERROR: Docker Desktop is required'; exit 1; }
command -v python3 >/dev/null || { echo 'ERROR: Python 3 is required for the HTTP smoke test'; exit 1; }
docker info >/dev/null || { echo 'ERROR: Start Docker Desktop'; exit 1; }
if ! git check-ignore -q .env.phase7; then echo 'ERROR: .env.phase7 must be ignored by Git'; exit 1; fi
if [ ! -f .env.phase7 ]; then
  (umask 077; password=$(openssl rand -hex 24); printf "FAILUREVERSE_DB_PASSWORD=%s\nDATABASE_URL='postgres://failureverse:%s@127.0.0.1:5433/failureverse?sslmode=disable&connect_timeout=5'\n" "$password" "$password" > .env.phase7)
fi
set -a
# The generated file is local and contains only the database variables.
source .env.phase7
set +a
export PLATFORM_PORT=8081

echo '===== POSTGRESQL ====='
docker compose --env-file .env.phase7 -f compose.phase7.yaml up -d --wait

echo '===== GO DEPENDENCY ====='
cd backend
go get github.com/lib/pq@v1.10.9
go mod tidy
go fmt ./...
go vet ./...
go test -v -count=1 ./...
go test -race -count=1 ./...
go test -cover ./...
echo '===== POSTGRESQL INTEGRATION ====='
go test -tags postgres_integration -v -count=1 ./internal/platform
mkdir -p bin tmp/phase7
for cmd in server simulator systemdemo faultdemo resiliencedemo platform; do
  go build -o "bin/failureverse-$cmd" "./cmd/$cmd"
done
echo 'PASS: All six commands built'
# Compare Phase 6 reports before and after this phase. The installer saved references.
for scenario in baseline outage latency partial timeout spike; do
  go run ./cmd/faultdemo -scenario "$scenario" -seed 42 -report > "tmp/phase7/${scenario}-after.json"
  cmp "tmp/phase7/${scenario}-before.json" "tmp/phase7/${scenario}-after.json"
  echo "PASS: $scenario regression"
done
go run ./cmd/resiliencedemo -scenario all -seed 42 > tmp/phase7/resilience-after.json
cmp tmp/phase7/resilience-before.json tmp/phase7/resilience-after.json
echo 'PASS: Phase 6 resilience report regression'
cd ..

# Avoid sending smoke requests to an unrelated process on port 8081.
python3 - <<'PY'
import socket
with socket.socket() as s:
    s.settimeout(1)
    if s.connect_ex(('127.0.0.1', 8081)) == 0:
        raise SystemExit('ERROR: port 8081 is occupied; stop the other process and retry')
PY
pid=''
stop_api(){ if [ -n "$pid" ]; then kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true; pid=''; fi; }
trap stop_api EXIT
start_api(){
  backend/bin/failureverse-platform > backend/tmp/phase7/server.log 2>&1 &
  pid=$!
  for ((i=0;i<60;i++)); do
    if ! kill -0 "$pid" 2>/dev/null; then cat backend/tmp/phase7/server.log; return 1; fi
    if curl -fsS --max-time 1 http://127.0.0.1:8081/health >/dev/null 2>&1; then return 0; fi
    sleep 1
  done
  cat backend/tmp/phase7/server.log
  echo 'ERROR: API health check failed'; return 1
}
echo '===== LIVE HTTP API ====='
start_api
curl -fsS http://127.0.0.1:8081/health; echo
python3 scripts/phase7-smoke.py create
stop_api
start_api
python3 scripts/phase7-smoke.py verify
echo 'PASS: Database persistence across API restart'
stop_api
echo '===== PHASE 7 VALIDATION PASSED ====='
