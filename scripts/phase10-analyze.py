#!/usr/bin/env python3
"""Validate collected trace trees and derive evidence-based lab findings."""
import concurrent.futures
import html
import json
import math
import re
import statistics
import sys
import time
import urllib.parse
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
REPORTS = ROOT/'lab/reports/phase10'
JAEGER = 'http://127.0.0.1:16686'
PROM = 'http://127.0.0.1:9090'
GRAFANA = 'http://127.0.0.1:3000'
OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def get(url):
    with OPENER.open(url, timeout=3) as res:
        return json.load(res)


def eventually(fn, timeout=45):
    end = time.monotonic()+timeout
    while True:
        try: return fn()
        except (OSError, ValueError, KeyError, AssertionError) as exc:
            if time.monotonic() >= end: raise RuntimeError(f'Validation timed out: {exc}') from exc
            time.sleep(.5)


def tags(span):
    return {t['key']: t['value'] for t in span.get('tags', [])}


def otel_value(value, key):
    # AnyValue is recursive; preserve the actual value, including Jaeger warnings.
    kinds = ('stringValue', 'intValue', 'doubleValue', 'boolValue',
             'bytesValue', 'arrayValue', 'kvlistValue')
    assert isinstance(value, dict), f'Invalid OTLP attribute value: {key}'
    present = [kind for kind in kinds if kind in value]
    assert len(present) == 1, f'Unsupported OTLP attribute value: {key}'
    kind = present[0]
    entry = value[kind]
    if kind == 'intValue':
        assert type(entry) is int or (isinstance(entry, str) and
            re.fullmatch(r'-?[0-9]+', entry)), f'Invalid OTLP integer: {key}'
        entry = int(entry)
        assert -(2**63) <= entry < 2**63, f'OTLP integer out of range: {key}'
    elif kind == 'doubleValue':
        # Protobuf JSON also permits NaN and +/-Infinity. Preserve their
        # string representations to keep archived JSON standards-compliant.
        if isinstance(entry, str) and entry in ('NaN', 'Infinity', '-Infinity'):
            return entry
        assert type(entry) in (int, float), f'Invalid OTLP double: {key}'
        entry = float(entry)
    elif kind == 'boolValue':
        assert type(entry) is bool, f'Invalid OTLP boolean: {key}'
    elif kind in ('stringValue', 'bytesValue'):
        assert isinstance(entry, str), f'Invalid OTLP string/bytes: {key}'
    elif kind == 'arrayValue':
        assert isinstance(entry, dict), f'Invalid OTLP array: {key}'
        values = entry.get('values', [])
        assert isinstance(values, list), f'Invalid OTLP array items: {key}'
        entry = [otel_value(item, f'{key}[{i}]') for i, item in enumerate(values)]
    elif kind == 'kvlistValue':
        assert isinstance(entry, dict), f'Invalid OTLP map: {key}'
        entry = otel_attributes(entry.get('values', []))
    return entry


def otel_attributes(items):
    assert isinstance(items, list), 'Invalid OTLP attribute list'
    decoded = {}
    for item in items:
        key = item['key']
        assert isinstance(key, str) and key, 'Invalid OTLP attribute key'
        assert key not in decoded, f'Duplicate OTLP attribute: {key}'
        decoded[key] = otel_value(item['value'], key)
    return decoded


def http_status(span):
    # Jaeger translators may return the legacy HTTP semantic convention.
    # Accept only observed values, and reject disagreement or missing values.
    attrs = tags(span)
    names = ('http.response.status_code', 'http.status_code')
    observed = []
    for name in names:
        if name not in attrs:
            continue
        value = attrs[name]
        assert type(value) is int or (isinstance(value, str) and
            re.fullmatch(r'[0-9]+', value)), f'Invalid HTTP status: {name}'
        value = int(value)
        assert value == 0 or 100 <= value <= 599, f'Invalid HTTP status: {value}'
        observed.append(value)
    if not observed:
        raise KeyError('http.response.status_code')
    assert len(set(observed)) == 1, 'Conflicting HTTP status attributes'
    return observed[0]


def normalize_v3_trace(result):
    # Adapter only: keep existing strict trace validator and log correlation.
    assert isinstance(result, dict), 'Invalid Jaeger v3 result'
    groups = result.get('resourceSpans')
    assert isinstance(groups, list) and groups, 'Trace not yet visible'
    spans, processes = [], {}
    for resource_group in groups:
        resource = resource_group.get('resource', {})
        resource_attrs = otel_attributes(resource.get('attributes', []))
        assert 'service.name' in resource_attrs, 'Missing service.name'
        role = resource_attrs['service.name']
        assert isinstance(role, str) and role, 'Missing service.name'
        processes[role] = {'serviceName': role}
        for scope_group in resource_group.get('scopeSpans', []):
            for src in scope_group.get('spans', []):
                start = int(src['startTimeUnixNano'])
                end = int(src['endTimeUnixNano'])
                assert end >= start, 'Negative trace duration'
                parent_id = src.get('parentSpanId')
                references = ([{'refType': 'CHILD_OF', 'spanID': parent_id}]
                              if parent_id else [])
                attributes = otel_attributes(src.get('attributes', []))
                spans.append({
                    'traceID': src['traceId'],
                    'spanID': src['spanId'],
                    'processID': role,
                    'operationName': src['name'],
                    'duration': (end - start) // 1000,
                    'references': references,
                    'tags': [{'key': key, 'value': value}
                             for key, value in attributes.items()],
                })
    assert spans, 'Trace not yet visible'
    return {'spans': spans, 'processes': processes}


def inspect_trace(trace, row, case):
    spans = trace['spans']; processes = trace['processes']
    by_id = {s['spanID']: s for s in spans}
    assert len(by_id) == len(spans), 'Duplicate span IDs'
    assert all(int(s['traceID'],16) == int(row['trace_id'],16) for s in spans), 'Wrong trace ID'
    def role(s): return processes[s['processID']]['serviceName']
    def parent(s):
        refs = [r['spanID'] for r in s.get('references', []) if r['refType']=='CHILD_OF']
        assert len(refs) <= 1
        return refs[0] if refs else None
    roots = [s for s in spans if not parent(s)]
    assert len(roots)==1 and role(roots[0])=='runner', 'Missing runner root'
    root = roots[0]
    assert tags(root).get('lab.case') == case and str(tags(root).get('lab.request_id')) == str(row['id'])
    for s in spans:
        visited = set()
        while parent(s):
            assert s['spanID'] not in visited and parent(s) in by_id, 'Broken trace tree'
            visited.add(s['spanID']); s = by_id[parent(s)]
        assert s['spanID']==root['spanID']
    assert http_status(root) == row['status'], 'Root HTTP status mismatch'
    servers = [s for s in spans if s['operationName']=='GET /work']
    roles = {role(s) for s in servers}
    assert {'gateway','order'} <= roles, 'Missing gateway/order spans'
    if row['success']: assert 'payment' in roles, 'Missing successful payment server span'
    attempts = [s for s in spans if role(s)=='order' and s['operationName']=='call.payment']
    assert row['payment_attempts'] == len(attempts), 'Payment attempt count mismatch'
    failed = [s for s in attempts if http_status(s) != 200]
    return {'trace_id':row['trace_id'], 'request_id':row['id'], 'success':row['success'],
        'latency_ms':row['latency_ms'], 'span_count':len(spans), 'services':sorted(roles),
        'payment_attempts':len(attempts), 'failed_payment_attempts':len(failed),
        'payment_call_ms':[s['duration']/1000 for s in attempts if s not in failed],
        'payment_server_ms':[s['duration']/1000 for s in servers if role(s)=='payment']}


def fetch_trace(row, case):
    tid = row['trace_id']; assert re.fullmatch('[a-f0-9]{32}',tid)
    def fetch():
        # Jaeger 2.23 v3 returns {'result': {'resourceSpans': [...]}}.
        response = get(JAEGER+'/api/v3/traces/'+tid)
        try:
            trace = normalize_v3_trace(response['result'])
            result = inspect_trace(trace,row,case)
        except (AssertionError, KeyError, ValueError, TypeError) as exc:
            # Save the actual response before the runner tears down Jaeger.
            debug = REPORTS / 'trace-debug'
            debug.mkdir(parents=True, exist_ok=True)
            (debug / (tid + '.json')).write_text(json.dumps({
                'case': case, 'request_id': row['id'], 'error': str(exc),
                'response': response}, indent=2), encoding='utf-8')
            raise
        return trace, result
    return eventually(fetch)


def prom_query(query):
    data = get(PROM+'/api/v1/query?'+urllib.parse.urlencode({'query':query}))
    assert data['status']=='success'
    return data['data']['result']


def check_prometheus():
    up = prom_query('up{job="failureverse-lab"}')
    assert len(up)==3 and all(float(x['value'][1])==1 for x in up), 'Scrapes not healthy'
    count = prom_query('sum(fv_lab_operations_total{service="gateway",operation="GET /work"})')
    assert count and float(count[0]['value'][1]) >= 96, 'Missing measured HTTP traffic'
    return {'targets':up,'gateway_count':float(count[0]['value'][1])}


def check_grafana():
    health=get(GRAFANA+'/api/health'); assert health['database']=='ok'
    dash=get(GRAFANA+'/api/dashboards/uid/failureverse-lab'); assert len(dash['dashboard']['panels'])==6
    return health


def analyze(cases):
    result=[]
    def p95(values): return sorted(values)[math.ceil(.95*len(values))-1] if values else None
    for c in cases:
        rows=c['traces']; successes=[v for r in rows for v in r['payment_call_ms']]
        server=[v for r in rows for v in r['payment_server_ms']]
        result.append({'case':c['case'],'metrics':c['metrics'],'requests':len(rows),
            'spans':sum(r['span_count'] for r in rows),
            'failed_payment_attempts':sum(r['failed_payment_attempts'] for r in rows),
            'extra_attempts':sum(max(0,r['payment_attempts']-1) for r in rows),
            'median_successful_payment_call_ms':statistics.median(successes) if successes else None,
            'median_payment_server_ms':statistics.median(server) if server else None,
            'p95_payment_call_ms':p95(successes), 'p95_payment_server_ms':p95(server),
            'sample_trace':max(rows,key=lambda r:r['latency_ms'])['trace_id'] if c['case']=='latency' else next((r['trace_id'] for r in rows if not r['success']),rows[0]['trace_id'])})
    by={r['case']:r for r in result}
    assert by['outage']['failed_payment_attempts']>0 and by['outage_retry']['extra_attempts']>0
    findings=[{'case':'outage','finding':'Payment dependency failure observed in order-service client spans; upstream HTTP failures are consistent with cascading failure.', 'trace':by['outage']['sample_trace']},
              {'case':'latency','finding':f"Payment client P95: {by['baseline']['p95_payment_call_ms']:.2f} → {by['latency']['p95_payment_call_ms']:.2f} ms; payment server P95: {by['baseline']['p95_payment_server_ms']:.2f} → {by['latency']['p95_payment_server_ms']:.2f} ms. The client span includes proxy, network and scheduling overhead; this is not pure network latency.", 'trace':by['latency']['sample_trace']},
              {'case':'outage_retry','finding':'Extra dependency calls observed. Compare success rate, latency and attempt amplification; retry is not assumed to improve outcomes.', 'trace':by['outage_retry']['sample_trace']}]
    return result,findings


def render(summary):
    esc=lambda x:html.escape(str(x))
    def fmt(v): return '—' if v is None else f'{v:.2f}'
    rows=''.join('<tr>'+''.join(f'<td>{esc(v)}</td>' for v in [r['case'],f"{100*r['metrics']['success_rate']:.1f}%",fmt(r['metrics']['p95_success_ms']),r['spans'],r['failed_payment_attempts'],r['extra_attempts'],fmt(r['median_successful_payment_call_ms']),fmt(r['median_payment_server_ms'])])+f'<td><a href="{JAEGER}/trace/{esc(r["sample_trace"])}">Trace</a></td></tr>' for r in summary['cases'])
    findings=''.join(f'<li><b>{esc(x["case"])}</b> — {esc(x["finding"])}</li>' for x in summary['findings'])
    return f'''<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>FailureVerse Observability</title><style>body{{font:16px system-ui;background:linear-gradient(120deg,#e4f7ff,#e1f9ec);color:#17466b;margin:0;padding:4vw}}main{{background:#ffffffdd;border:1px solid white;border-radius:22px;padding:24px;box-shadow:0 12px 35px #2c80a020}}h1{{margin-top:0}}a{{color:#006da8}}table{{border-collapse:collapse;width:100%}}td,th{{padding:10px;border-bottom:1px solid #d8eaf1;text-align:left}}th{{background:#e4f7ff}}.scroll{{overflow:auto}}</style><main><p>FAILUREVERSE / OBSERVABILITY</p><h1>Evidence-based lab analysis</h1><p>{summary['trace_count']} request traces · {summary['span_count']} spans · 3 monitored services</p><p><a href="{GRAFANA}/d/failureverse-lab">Grafana dashboard</a> · <a href="{JAEGER}">Jaeger</a> · <a href="{PROM}">Prometheus</a></p><div class="scroll"><table><thead><tr><th>Case</th><th>Success</th><th>Request P95 ms</th><th>Spans</th><th>Failed payment calls</th><th>Extra attempts</th><th>Median payment client ms</th><th>Median payment server ms</th><th>Example</th></tr></thead><tbody>{rows}</tbody></table></div><h2>Findings</h2><ul>{findings}</ul><p>Measured in a bounded local experiment. Trace duration is inclusive; do not add parent and child durations. Histograms in Grafana estimate quantiles. Jaeger links work only while the in-memory stack is running; raw trace JSON remains archived locally.</p></main></html>'''


def main():
    real=json.loads((REPORTS/'real.json').read_text()); cases=[]; archived=[]
    assert len(real['cases'])==4
    ids=[r['trace_id'] for c in real['cases'] for r in c['requests']]; assert len(ids)==len(set(ids))==96
    for c in real['cases']:
        with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool:
            results=list(pool.map(lambda r:fetch_trace(r,c['case']), c['requests']))
        archived.extend(raw for raw,_ in results)
        cases.append({'case':c['case'],'metrics':c['metrics'],'traces':[r for _,r in results]})
    prom=eventually(check_prometheus); grafana=eventually(check_grafana)
    result,findings=analyze(cases)
    summary={'schema_version':1,'trace_count':len(archived),'span_count':sum(x['spans'] for x in result),'cases':result,'findings':findings,'prometheus':prom,'grafana':grafana}
    (REPORTS/'traces.json').write_text(json.dumps(archived,indent=2))
    (REPORTS/'analysis.json').write_text(json.dumps(summary,indent=2))
    (REPORTS/'analysis.html').write_text(render(summary))
    print(f"PASS: {summary['trace_count']} correlated request traces, {summary['span_count']} spans, 3 healthy scrape targets, 6 Grafana panels")
    for row in result: print(row)

if __name__=='__main__': main()
