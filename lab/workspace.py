"""Opt-in local-only bridge for the fixed FailureVerse lab. No arbitrary commands or URLs."""
import hashlib
import hmac
import json
import os
import re
import secrets
import signal
import subprocess
import threading
import time
import urllib.parse
import urllib.request
from datetime import datetime, timezone
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
ID = re.compile(r'[0-9a-f]{24}')
TRACE = re.compile(r'[0-9a-f]{32}')
CASES = {'baseline', 'outage', 'latency', 'outage_retry'}
FILES = ('real.json', 'analysis.json', 'traces.json', 'logs.jsonl')
MAX_FILE = 16 * 1024 * 1024
OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def now():
    return datetime.now(timezone.utc).isoformat()


def file_bytes(path):
    if not path.is_file() or path.is_symlink() or path.stat().st_size > MAX_FILE:
        raise ValueError(f'Missing or oversized report: {path.name}')
    return path.read_bytes()


def read_json(path):
    return json.loads(file_bytes(path))


def atomic_json(path, data):
    temp = path.with_name('.' + path.name + '-' + secrets.token_hex(4))
    try:
        temp.write_text(json.dumps(data, allow_nan=False, indent=2) + '\n')
        temp.replace(path)
    finally:
        temp.unlink(missing_ok=True)


def validate_snapshot(real, analysis, traces, logs):
    assert real['schema_version'] == analysis['schema_version'] == 1, 'Unexpected schema'
    assert len(real['cases']) == len(analysis['cases']) == 4, 'Expected four cases'
    assert {c['case'] for c in real['cases']} == {c['case'] for c in analysis['cases']} == CASES
    assert all(len(c['requests']) == 24 for c in real['cases'])
    rows = [r for c in real['cases'] for r in c['requests']]
    ids = {r['trace_id'] for r in rows}
    assert len(ids) == len(rows) == 96 and all(TRACE.fullmatch(t) for t in ids)
    assert len(traces) == analysis['trace_count'] == 96
    pairs = set(); observed = set(); trace_sizes = {}
    for trace in traces:
        spans = trace['spans']
        assert spans, 'Empty trace'
        tid = spans[0]['traceID'].lower().zfill(32)
        assert tid not in observed and tid in ids
        observed.add(tid)
        trace_sizes[tid] = len(spans)
        for s in spans:
            assert s['traceID'].lower().zfill(32) == tid
            pair = (tid, s['spanID'].lower().zfill(16))
            assert pair not in pairs, 'Duplicate span'
            pairs.add(pair)
    assert observed == ids and len(pairs) == analysis['span_count']
    by_case = {c['case']: c for c in analysis['cases']}
    for c in real['cases']:
        a = by_case[c['case']]
        assert a['requests'] == 24 and a['metrics'] == c['metrics'], 'Inconsistent case metrics'
        assert a['spans'] == sum(trace_sizes[r['trace_id']] for r in c['requests']), 'Inconsistent case span count'
    actual = {(r['trace_id'], r['span_id']) for r in logs if r.get('event') == 'span_completed'}
    assert pairs <= actual, 'Missing correlated logs'
    return {'trace_count': len(ids), 'span_count': len(pairs)}


class Workspace:
    def __init__(self, root=ROOT, execute=None):
        self.root = root
        self.current = root / 'lab/reports/phase10'
        self.history = root / 'lab/reports/phase12-1'
        self.history.mkdir(parents=True, exist_ok=True)
        self.lock = threading.Lock()
        self.job = {'state': 'idle', 'action': None, 'message': 'Ready'}
        self.thread = None
        self.execute = execute or self.command

    def entry(self, id):
        if not ID.fullmatch(id):
            raise ValueError('Invalid archive ID')
        folder = self.history / id
        if folder.is_symlink() or not (folder / 'manifest.json').is_file():
            raise FileNotFoundError('Archive not found')
        return folder

    def list(self):
        result = []
        for p in self.history.iterdir():
            if ID.fullmatch(p.name) and not p.is_symlink() and (p / 'manifest.json').is_file():
                m = read_json(p / 'manifest.json')
                result.append({**m, 'has_comparison': (p / 'comparison.json').is_file()})
        return sorted(result, key=lambda r: r['archived_at'], reverse=True)

    def archive(self):
        # Read a coherent set, not partially written reports from a running CLI experiment.
        if (self.root / 'lab/.run-lock').exists():
            raise ValueError('The lab is currently writing reports')
        data = {name: file_bytes(self.current / name) for name in FILES}
        if (self.root / 'lab/.run-lock').exists() or any(file_bytes(self.current / n) != v for n, v in data.items()):
            raise ValueError('Reports changed during archive; try again after the run')
        real, analysis, traces = (json.loads(data[n]) for n in FILES[:3])
        logs = [json.loads(line) for line in data['logs.jsonl'].splitlines() if line.strip()]
        stats = validate_snapshot(real, analysis, traces, logs)
        digest = hashlib.sha256(data['real.json']).hexdigest()
        id = digest[:24]
        folder = self.history / id
        if folder.exists():
            m = read_json(self.entry(id) / 'manifest.json')
            if m['sha256'] != digest:
                raise ValueError('Archive identifier collision')
            return id
        temp = self.history / ('.staging-' + secrets.token_hex(12))
        temp.mkdir(mode=0o700)
        try:
            for name, content in data.items():
                (temp / name).write_bytes(content)
            atomic_json(temp / 'manifest.json', {'id': id, 'recorded_at': real['recorded_at'],
                'archived_at': now(), 'sha256': digest, **stats})
            temp.rename(folder)
        finally:
            if temp.exists():
                for p in temp.iterdir(): p.unlink()
                temp.rmdir()
        return id

    def report(self, id, kind):
        folder = self.entry(id)
        if kind == 'analysis': return read_json(folder / 'analysis.json')
        if kind == 'comparison':
            p = folder / 'comparison.json'
            if not p.is_file(): return None
            return read_json(p)
        if kind == 'real':
            r = read_json(folder / 'real.json')
            return {**r, 'cases': [{**c, 'requests': [{k: row[k] for k in ('id','trace_id','status','success','latency_ms','payment_attempts')} for row in c['requests']]} for c in r['cases']]}
        raise ValueError('Unknown report')

    def trace(self, id, tid):
        if not TRACE.fullmatch(tid): raise ValueError('Invalid trace ID')
        folder = self.entry(id)
        matches = [t for t in read_json(folder / 'traces.json') if t['spans'][0]['traceID'].lower().zfill(32) == tid]
        if len(matches) != 1: raise FileNotFoundError('Trace not found')
        logs = [json.loads(l) for l in file_bytes(folder / 'logs.jsonl').splitlines() if l.strip()]
        return {'trace': matches[0], 'logs': [r for r in logs if r.get('trace_id') == tid]}

    def command(self, argv):
        with (self.history / 'last-job.log').open('ab') as log:
            log.write(('\n' + now() + ' ' + ' '.join(argv) + '\n').encode()); log.flush()
            env = {k: v for k, v in os.environ.items() if k not in ('FV_LOCAL_LAB_TOKEN', 'FV_LOCAL_LAB_ENABLED', 'DATABASE_URL')}
            proc = subprocess.Popen(argv, cwd=self.root, env=env, stdout=log, stderr=subprocess.STDOUT, start_new_session=True)
            try: status = proc.wait(timeout=600)
            except subprocess.TimeoutExpired:
                os.killpg(proc.pid, signal.SIGTERM)
                try: proc.wait(timeout=20)
                except subprocess.TimeoutExpired:
                    os.killpg(proc.pid, signal.SIGKILL); proc.wait()
                raise RuntimeError('Fixed lab command timed out; inspect last-job.log')
            if status: raise RuntimeError(f'Fixed lab command failed ({status}); inspect last-job.log')

    def run(self):
        if (self.root / 'lab/.run-lock').exists(): raise ValueError('Another lab run is active')
        # Preserve the existing reports before Phase 10 overwrites them; do not delete any.
        if all((self.current / n).is_file() for n in FILES):
            self.archive()
        if self.current.exists():
            self.current.rename(self.history / ('previous-' + secrets.token_hex(12)))
        # This targets only the existing Phase 10 Compose project; no volumes are removed.
        self.execute(['bash', 'scripts/phase10-stop.sh'])
        self.execute(['bash', 'scripts/phase10-run.sh'])
        return self.archive()

    def compare(self, id):
        folder = self.entry(id)
        if (folder / 'comparison.json').is_file(): return id
        self.execute(['python3', 'scripts/phase9-compare.py', str(folder / 'real.json'), str(folder / 'comparison.pending.json')])
        report = read_json(folder / 'comparison.pending.json')
        real = read_json(folder / 'real.json')
        assert report['lab'] == real and len(report['comparisons']) == 4
        assert {x['case'] for x in report['comparisons']} == CASES
        assert all(x['simulation_id'] > 0 and x['real'] == next(c['metrics'] for c in real['cases'] if c['case'] == x['case']) for x in report['comparisons'])
        atomic_json(folder / 'comparison.json', report)
        return id

    def start(self, action, id=None):
        with self.lock:
            if self.job['state'] == 'running': raise RuntimeError('A lab job is already running')
            if action == 'compare': self.entry(id)
            if action not in ('archive', 'run', 'compare'): raise ValueError('Unsupported action')
            self.job = {'state': 'running', 'action': action, 'message': 'Working', 'started_at': now()}
            def work():
                try:
                    result = {'archive': self.archive, 'run': self.run, 'compare': lambda: self.compare(id)}[action]()
                    final = {'state': 'done', 'action': action, 'id': result, 'message': 'Completed'}
                except Exception as e:
                    final = {'state': 'failed', 'action': action, 'message': (str(e) or type(e).__name__)[:400]}
                with self.lock: self.job = {**final, 'finished_at': now()}
            self.thread = threading.Thread(target=work, name='fixed-lab-job')
            self.thread.start()
            return dict(self.job)

    def status(self):
        with self.lock: return dict(self.job)


def query(url):
    with OPENER.open(url, timeout=1.5) as r:
        return json.loads(r.read(256 * 1024))


def monitors():
    out = {}
    for name, url in [('grafana','http://127.0.0.1:3000/api/health'), ('jaeger','http://127.0.0.1:16686/api/v3/services'), ('prometheus','http://127.0.0.1:9090/api/v1/query?' + urllib.parse.urlencode({'query':'up{job="failureverse-lab"}'}))]:
        try:
            result = query(url)
            if name == 'prometheus':
                assert result['status'] == 'success'
                targets = [{'instance': t['metric']['instance'], 'up': float(t['value'][1]) == 1} for t in result['data']['result']]
                out[name] = {'reachable': True, 'healthy': len(targets) == 3 and all(t['up'] for t in targets), 'targets': targets}
            elif name == 'jaeger': out[name] = {'reachable': True, 'services': result['services']}
            else: out[name] = {'reachable': True, 'healthy': result['database'] == 'ok', 'version': result['version']}
        except (OSError, ValueError, KeyError, AssertionError, TypeError): out[name] = {'reachable': False}
    # Only fixed, read-only queries, not a general Prometheus proxy.
    if out['prometheus']['reachable']:
        for name, expr in [('operations','sum by(service) (fv_lab_operations_total)'), ('p95_seconds','histogram_quantile(0.95, sum by (service, le) (fv_lab_duration_seconds_bucket))')]:
            try:
                import math
                q = query('http://127.0.0.1:9090/api/v1/query?' + urllib.parse.urlencode({'query':expr}))
                assert q['status'] == 'success'
                values = {}
                for t in q['data']['result']:
                    value = float(t['value'][1]); values[t['metric']['service']] = value if math.isfinite(value) else None
                out['prometheus'][name] = values
            except (OSError, ValueError, KeyError, AssertionError, TypeError): pass
    return out


def make_handler(workspace, token):
    class Handler(BaseHTTPRequestHandler):
        def setup(self):
            super().setup(); self.connection.settimeout(10)
        def respond(self, status, data):
            payload = json.dumps(data, allow_nan=False).encode()
            if len(payload) > MAX_FILE: status, payload = 500, b'{"error":"Response too large"}'
            self.send_response(status); self.send_header('Content-Type','application/json'); self.send_header('Cache-Control','no-store'); self.send_header('Content-Length',str(len(payload))); self.end_headers(); self.wfile.write(payload)
        def handle_request(self, method):
            if not hmac.compare_digest(self.headers.get('X-FV-Bridge-Token',''), token):
                self.respond(403, {'error':'Local bridge authentication required'}); return
            if self.path != urllib.parse.urlsplit(self.path).path:
                self.respond(400, {'error':'Query and fragment are not allowed'}); return
            p = self.path.strip('/').split('/')
            try:
                if method == 'GET':
                    if p == ['status']: data = workspace.status()
                    elif p == ['history']: data = workspace.list()
                    elif p == ['monitors']: data = monitors()
                    elif len(p) == 3 and p[0] == 'reports': data = workspace.report(p[1], p[2])
                    elif len(p) == 3 and p[0] == 'traces': data = workspace.trace(p[1], p[2])
                    else: self.respond(404, {'error':'Unknown endpoint'}); return
                    self.respond(200, data)
                else:
                    if self.headers.get('Content-Length','0') != '0' or self.headers.get('Transfer-Encoding'):
                        self.respond(400, {'error':'No request body allowed'}); return
                    if p in (['archive'], ['run']): data = workspace.start(p[0])
                    elif len(p) == 2 and p[0] == 'compare': data = workspace.start('compare', p[1])
                    else: self.respond(404, {'error':'Unknown endpoint'}); return
                    self.respond(202, data)
            except FileNotFoundError as e: self.respond(404, {'error':str(e)})
            except RuntimeError as e: self.respond(409, {'error':str(e)})
            except (AssertionError, ValueError, KeyError, TypeError) as e: self.respond(422, {'error':str(e) or 'Invalid report'})
            except OSError: self.respond(500, {'error':'Local report storage error'})
        def do_GET(self): self.handle_request('GET')
        def do_POST(self): self.handle_request('POST')
    return Handler


if __name__ == '__main__':
    token = os.environ.get('FV_LOCAL_LAB_TOKEN','')
    if len(token) < 32 or os.environ.get('FV_LOCAL_LAB_ENABLED') != '1': raise SystemExit('Local lab is opt-in; use phase12-1-start.sh')
    ws = Workspace()
    with ThreadingHTTPServer(('127.0.0.1', 8092), make_handler(ws, token)) as server:
        # Signal handler exits the HTTP loop; a running bounded job is allowed to finish.
        signal.signal(signal.SIGTERM, lambda *_: (_ for _ in ()).throw(KeyboardInterrupt()))
        print('Local lab bridge: 127.0.0.1:8092', flush=True)
        try: server.serve_forever()
        except KeyboardInterrupt: pass
