#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT=$PWD
for cmd in docker python3 go curl git; do command -v "$cmd" >/dev/null; done
[ -f .env.phase7 ] && git check-ignore -q .env.phase7
printf '\n===== PHASE 9 LOCAL TESTS =====\n'
(cd lab; PYTHONDONTWRITEBYTECODE=1 python3 -m unittest -v test_lab)
python3 -c 'import ast; ast.parse(open("scripts/phase9-compare.py").read())'
printf '\n===== PHASE 8 REGRESSION =====\n'
bash scripts/phase8-validate.sh
printf '\n===== REAL MICROSERVICES EXPERIMENTS =====\n'
bash scripts/phase9-run.sh
printf '\n===== NOMINAL SIMULATION COMPARISON =====\n'
set -a
source .env.phase7
set +a
export PLATFORM_PORT=8081
TMP=$(mktemp -d)
API_PID=''
cleanup(){ if [ -n "$API_PID" ]; then kill "$API_PID" 2>/dev/null || true; wait "$API_PID" 2>/dev/null || true; fi; rm -rf "$TMP"; }
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
(cd backend; go build -o "$TMP/platform" ./cmd/platform)
"$TMP/platform" > "$TMP/platform.log" 2>&1 & API_PID=$!
ready=0
for ((i=0;i<60;i++)); do
    if ! kill -0 "$API_PID" 2>/dev/null; then cat "$TMP/platform.log"; exit 1; fi
    if curl -fsS --max-time 1 http://127.0.0.1:8081/health >/dev/null 2>&1; then ready=1; break; fi
    sleep 1
done
[ "$ready" = 1 ] || { cat "$TMP/platform.log"; exit 1; }
python3 scripts/phase9-compare.py lab/reports/real-latest.json lab/reports/comparison-latest.json
git diff --exit-code HEAD -- backend frontend compose.phase7.yaml scripts/phase8-validate.sh
git diff --check
printf '\n===== PHASE 9 AUTOMATED VALIDATION PASSED =====\nReports: lab/reports/comparison-latest.json and .html\n'
