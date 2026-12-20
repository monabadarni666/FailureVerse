#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
git diff --check
git diff --cached --check
printf '\n===== LOCAL REGRESSION =====\n'
bash scripts/phase12-2-validate.sh
printf '\n===== DEMO GATEWAY SECURITY =====\n'
(cd backend; go test -race -count=1 ./cmd/demogateway; go vet ./cmd/demogateway)
[ -f .env.demo ] || bash scripts/demo-init.sh
# --wait needs recent Docker Compose; only the separate demo project is started.
bash scripts/demo-compose.sh config --quiet
bash scripts/demo-compose.sh up -d --build --wait
python3 -u scripts/demo-check.py
printf '\n===== PHASE 12.3–12.6 CORE VALIDATION PASSED =====\n'
printf 'Browser smoke and GitHub Actions still need independent verification.\n'
