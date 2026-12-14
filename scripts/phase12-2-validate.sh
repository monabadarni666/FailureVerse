#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
python3 - <<'PY'
from pathlib import Path
p=Path('frontend/src/main.tsx').read_text()
assert p.count("import './aero-final.css';")==1
assert p.index("import './styles.css';") < p.index("import './aero-final.css';")
assert Path('frontend/src/aero-final.css').stat().st_size > 0
assert "import('./LabWorkspacePage')" in p
assert "Local simulation workspace · Phase 12.2" in p
print('PASS: final theme import and macOS-safe workspace import')
PY
git diff --check
git diff --cached --check
bash scripts/phase12-1-validate.sh
printf '\n===== PHASE 12.2 AUTOMATED VALIDATION PASSED =====\n'
printf 'Manual visual acceptance and accessibility checks remain.\n'
