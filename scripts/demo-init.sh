#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
git check-ignore -q .env.demo || { echo 'ERROR: .env.demo must be ignored'; exit 1; }
python3 - "${1:-}" <<'PY'
import os, re, secrets, sys
from pathlib import Path
p=Path('.env.demo')
if p.exists(): raise SystemExit('Existing .env.demo preserved. Do not regenerate passwords for an existing database.')
domain=sys.argv[1].lower()
if domain and (len(domain)>253 or not re.fullmatch(r'[a-zA-Z0-9](?:[a-zA-Z0-9.-]*[a-zA-Z0-9])?',domain) or '.' not in domain or '..' in domain): raise SystemExit('Supply a DNS hostname only, without https:// or a path')
if domain and not all(re.fullmatch(r'[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?',label) for label in domain.split('.')): raise SystemExit('Invalid DNS label')
origin='https://'+domain if domain else 'http://127.0.0.1:8180'
body=f'FV_DEMO_USER=demo\nFV_DEMO_PASSWORD={secrets.token_urlsafe(32)}\nFV_DEMO_DB_PASSWORD={secrets.token_hex(32)}\nFV_DEMO_ORIGIN={origin}\nFV_DOMAIN={domain or "localhost"}\n'
fd=os.open(p,os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600)
with os.fdopen(fd,'w') as f:f.write(body)
print('Created private .env.demo (mode 600). Do not upload or share this file.')
PY
git check-ignore -q .env.demo || { echo 'ERROR: .env.demo must be ignored'; exit 1; }
