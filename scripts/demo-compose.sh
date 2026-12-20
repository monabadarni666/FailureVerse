#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
[ -f .env.demo ] || { echo 'Run scripts/demo-init.sh first'; exit 1; }
# Public profile is enabled explicitly, not by default.
exec docker compose -p failureverse-demo --env-file .env.demo -f deploy/compose.demo.yaml "$@"
