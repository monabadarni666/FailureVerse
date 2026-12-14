#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
printf '\n===== PHASE 12.1 ALL REGRESSION =====\n'
bash scripts/phase11-validate.sh
printf '\n===== PHASE 12.1 LOCAL BRIDGE TESTS =====\n'
python3 -m unittest discover -s lab -p 'test_workspace.py' -v
printf '\n===== SOURCE VALIDATION =====\n'
git diff --check
git diff --cached --check
git check-ignore -q lab/reports/phase12-1/last-job.log
printf '\n===== PHASE 12.1 REGRESSION PASSED =====\nRun phase12-1-start.sh then phase12-1-smoke.py for the live integration.\n'
