#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# The password is only needed for Compose interpolation during teardown.
export FV_GRAFANA_PASSWORD=unused-for-teardown
[ ! -d lab/.run-lock ] || { echo 'ERROR: lab experiment still running'; exit 1; }
docker compose -p failureverse-phase10 -f compose.phase9.yaml -f compose.phase10.yaml down
