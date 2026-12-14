#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
printf '\n===== PHASE 10 UNIT TESTS =====\n'
(cd lab; PYTHONDONTWRITEBYTECODE=1 python3 -m unittest -v test_telemetry test_lab)
printf '\n===== PHASE 9 REGRESSION =====\n'
bash scripts/phase9-validate.sh
printf '\n===== OBSERVABILITY LAB =====\n'
bash scripts/phase10-run.sh
git diff --exit-code HEAD -- backend frontend compose.phase7.yaml compose.phase9.yaml scripts/phase9-validate.sh
git diff --check
printf '\n===== PHASE 10 AUTOMATED VALIDATION PASSED =====\n'
