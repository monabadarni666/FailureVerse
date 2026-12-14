"""Opt-in, bounded OTLP/HTTP JSON instrumentation for the isolated lab.

This deliberately uses the wire protocol, not a general-purpose OTel SDK.
"""
import contextvars
import json
import os
import queue
import re
import secrets
import sys
import threading
import time
import urllib.request
from collections import defaultdict

ENDPOINT = 'http://jaeger:4318/v1/traces'
ENABLED = os.getenv('LAB_TELEMETRY') == '1'
CURRENT = contextvars.ContextVar('current_span', default=None)
BUCKETS = (.01, .025, .05, .1, .2, .5, 1., 2.5)
METRICS = defaultdict(lambda: [0, 0., [0]*len(BUCKETS)])
LOCK = threading.Lock()
PENDING = queue.Queue(maxsize=512)
WORKER = None
OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def parse_parent(header):
    m = re.fullmatch(r'00-([0-9a-f]{32})-([0-9a-f]{16})-[0-9a-f]{2}', header or '')
    if m and int(m[1], 16) and int(m[2], 16):
        return m[1], m[2]
    return None


def attributes(values):
    def encode(v):
        if isinstance(v, bool): return {'boolValue': v}
        if isinstance(v, int): return {'intValue': str(v)}
        return {'stringValue': str(v)}
    return [{'key': k, 'value': encode(v)} for k, v in values.items()]


def payload(items):
    groups = defaultdict(list)
    for role, span in items:
        groups[role].append(span)
    return {'resourceSpans': [{'resource': {'attributes': attributes({'service.name': role})},
        'scopeSpans': [{'scope': {'name': 'failureverse.lab', 'version': '1.0'}, 'spans': spans}]}
        for role, spans in groups.items()]}


def log(record):
    print(json.dumps(record, separators=(',', ':')), file=sys.stderr, flush=True)


def exporter():
    while True:
        batch = [PENDING.get()]
        while len(batch) < 64:
            try: batch.append(PENDING.get_nowait())
            except queue.Empty: break
        try:
            req = urllib.request.Request(ENDPOINT, data=json.dumps(payload(batch)).encode(),
                headers={'Content-Type': 'application/json'}, method='POST')
            with OPENER.open(req, timeout=2) as res:
                result = json.load(res)
                if int(result.get('partialSuccess', {}).get('rejectedSpans', 0)):
                    raise RuntimeError('OTLP partial rejection')
        except Exception as exc:
            log({'event': 'telemetry_export_error', 'error': type(exc).__name__, 'dropped': len(batch)})
        finally:
            for _ in batch: PENDING.task_done()


def enqueue(role, record):
    global WORKER
    with LOCK:
        if WORKER is None:
            WORKER = threading.Thread(target=exporter, daemon=True, name='otlp-export')
            WORKER.start()
    try: PENDING.put_nowait((role, record))
    except queue.Full: log({'event': 'telemetry_queue_full', 'dropped': 1})


def flush(timeout=10):
    end = time.monotonic() + timeout
    while time.monotonic() < end:
        with PENDING.all_tasks_done:
            if not PENDING.unfinished_tasks: return True
        time.sleep(.02)
    return False


class Span:
    def __init__(self, role, name, kind, parent=None, **attrs):
        self.role, self.name, self.kind = role, name, kind
        self.attrs = attrs
        current = CURRENT.get()
        inherited = parent or ((current.trace_id, current.span_id) if current else None)
        self.trace_id = inherited[0] if inherited else secrets.token_hex(16)
        self.parent_id = inherited[1] if inherited else ''
        self.span_id = secrets.token_hex(8)
        self.failed = False

    def __enter__(self):
        self.start = time.time_ns()
        self.monotonic = time.monotonic_ns()
        self.token = CURRENT.set(self)
        return self

    def headers(self):
        return {'traceparent': f'00-{self.trace_id}-{self.span_id}-01'} if ENABLED else {}

    def result(self, status):
        self.attrs['http.response.status_code'] = status
        self.failed = status == 0 or status >= 400

    def __exit__(self, typ, exc, tb):
        CURRENT.reset(self.token)
        if not ENABLED: return False
        if typ:
            self.failed = True
            self.attrs['error.type'] = typ.__name__
        duration = max(0, time.monotonic_ns()-self.monotonic)
        outcome = 'error' if self.failed else 'ok'
        with LOCK:
            m = METRICS[(self.role, self.name, outcome)]
            m[0] += 1; m[1] += duration/1e9
            for i, bucket in enumerate(BUCKETS): m[2][i] += duration/1e9 <= bucket
        record = {'traceId': self.trace_id, 'spanId': self.span_id, 'name': self.name,
            'kind': self.kind, 'startTimeUnixNano': str(self.start),
            'endTimeUnixNano': str(self.start+duration), 'attributes': attributes(self.attrs),
            'status': {'code': 2 if self.failed else 1}, 'flags': 1}
        if self.parent_id: record['parentSpanId'] = self.parent_id
        log({'event': 'span_completed', 'service': self.role, 'operation': self.name,
             'trace_id': self.trace_id, 'span_id': self.span_id, 'parent_span_id': self.parent_id,
             'outcome': outcome, 'duration_ms': round(duration/1e6, 3), **self.attrs})
        enqueue(self.role, record)
        return False


def metrics_text():
    lines = ['# TYPE fv_lab_operations_total counter', '# TYPE fv_lab_duration_seconds histogram']
    with LOCK:
        for (role, name, outcome), (count, total, buckets) in sorted(METRICS.items()):
            label = f'service="{role}",operation="{name}",outcome="{outcome}"'
            lines.append(f'fv_lab_operations_total{{{label}}} {count}')
            for bound, n in zip(BUCKETS, buckets):
                lines.append(f'fv_lab_duration_seconds_bucket{{{label},le="{bound:g}"}} {n}')
            lines.extend([f'fv_lab_duration_seconds_bucket{{{label},le="+Inf"}} {count}',
                f'fv_lab_duration_seconds_count{{{label}}} {count}',
                f'fv_lab_duration_seconds_sum{{{label}}} {total}'])
    return '\n'.join(lines)+'\n'
