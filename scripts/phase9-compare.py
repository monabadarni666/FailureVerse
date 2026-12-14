#!/usr/bin/env python3
"""Compare a recorded lab run with the existing Phase 7/8 simulation API."""
import json
import sys
import urllib.request
from pathlib import Path
from datetime import datetime, timezone

BASE = 'http://127.0.0.1:8081'
OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def call(path, body=None, expected=200):
    req = urllib.request.Request(BASE+path, data=None if body is None else json.dumps(body).encode(), headers={'Content-Type':'application/json'})
    with OPENER.open(req, timeout=65) as response:
        if response.status != expected:
            raise RuntimeError(f'Unexpected HTTP {response.status} for {path}')
        return json.load(response)


def config(name, settings):
    def service(id, deps):
        return dict(id=id, capacity=16, queue_capacity=0, processing_ms=10, jitter_ms=0, timeout_ms=0, dependencies=deps)
    services = [service('gateway',['order']),service('order',['payment']),service('payment',[])]
    if name == 'outage_retry':
        services[1]['retry'] = dict(max_attempts=3, base_delay_ms=50, max_delay_ms=100, jitter_ms=0)
    faults = []
    if name != 'baseline':
        f = dict(service_id='payment', kind='LATENCY' if name=='latency' else 'OUTAGE', start_ms=settings['fault_start_ms'], duration_ms=settings['fault_duration_ms'])
        if name == 'latency':
            f['extra_latency_ms'] = 120
        faults.append(f)
    scenario = dict(horizon_ms=settings['horizon_ms'],max_events=10000,
        configuration=dict(workload=dict(entry_service='gateway',count=settings['count'],start_ms=0,interval_ms=settings['interval_ms']),faults=faults))
    return services, scenario


def compare(real):
    assert call('/health')['database'] == 'ok'
    stamp = datetime.now(timezone.utc).strftime('%Y%m%dT%H%M%SZ')
    comparisons = []
    for item in real['cases']:
        case = item['case']
        services, scenario = config(case, real['config'])
        name = f'Phase 9 lab {stamp} {case}'
        project = call('/api/v1/projects', {'name':name,'description':'Nominal model of isolated Phase 9 lab; retained comparison','services':services},201)
        scenario = call('/api/v1/scenarios', {**scenario,'name':name,'project_id':project['id']},201)
        run = call('/api/v1/simulations', {'scenario_id':scenario['id'],'seed':42},201)
        metrics = call(f"/api/v1/simulations/{run['id']}/metrics")
        b = metrics['business']
        if b['arrived'] != real['config']['count'] or b['successful'] + b['unsuccessful'] != b['arrived']:
            raise RuntimeError('Simulator did not terminate all requests')
        virtual = dict(requests=b['arrived'],successful=b['successful'],failed=b['unsuccessful'],
            success_rate=b['success_rate'],p95_success_ms=b['successful_latency']['p95_ms'],
            mean_success_ms=b['successful_latency']['mean_ms'],
            successful_per_second=b['successful']/ (real['config']['horizon_ms']/1000))
        observed = item['metrics']
        comparisons.append(dict(case=case,project_id=project['id'],scenario_id=scenario['id'],simulation_id=run['id'],
            real=observed,simulation=virtual,success_delta_percentage_points=(observed['success_rate']-virtual['success_rate'])*100,
            p95_delta_ms=None if None in (observed['p95_success_ms'],virtual['p95_success_ms']) else observed['p95_success_ms']-virtual['p95_success_ms']))
    return dict(schema_version=1, notes=['Real values are wall-clock observations; simulation values use nominal virtual time.',
        'The TCP proxy outage cuts a dependency link, not the payment process. The simulator models a service outage.',
        'TCP response delay and modeled processing delay are not identical; scheduler and socket overhead are not modeled.',
        'Throughput is normalized to the configured observation window (real elapsed window if longer).',
        'Real HTTP timeouts are bounded separately; this nominal simulation does not model socket deadlines.',
        'Retry is not guaranteed to improve success. These synthetic requests are safe to repeat.'], lab=real, comparisons=comparisons)


def html_report(report):
    from html import escape
    def pct(v): return '—' if v is None else f'{v*100:.1f}%'
    def ms(v): return '—' if v is None else f'{v:.2f}'
    rows = ''.join(f"<tr><th>{escape(x['case'])}</th><td>{pct(x['real']['success_rate'])}</td><td>{pct(x['simulation']['success_rate'])}</td><td>{ms(x['real']['p95_success_ms'])}</td><td>{ms(x['simulation']['p95_success_ms'])}</td><td>{ms(x['real']['successful_per_second'])}</td><td>{ms(x['simulation']['successful_per_second'])}</td><td>#{x['simulation_id']}</td></tr>" for x in report['comparisons'])
    notes = ''.join(f'<li>{escape(n)}</li>' for n in report['notes'])
    return f'''<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>FailureVerse | Experiment Lab</title><style>body{{font:16px system-ui;color:#174667;background:linear-gradient(125deg,#e4f7ff,#d8f1ff,#c8f6df);margin:0;padding:clamp(16px,4vw,60px)}}main{{max-width:1180px;margin:auto}}section{{background:#ffffffd9;border:1px solid white;border-radius:20px;box-shadow:0 8px 32px #196f9920;padding:22px;overflow:auto}}h1{{font-size:clamp(25px,4vw,44px)}}table{{border-collapse:collapse;width:100%;text-align:left}}td,th{{padding:12px;border-bottom:1px solid #bcdde9;white-space:nowrap}}li{{margin:8px 0}}small{{color:#486a80}}</style><main><small>FAILUREVERSE / PHASE 9</small><h1>Real Microservices Experiment Lab</h1><p>Measured HTTP results versus nominal virtual simulation.</p><section><table><thead><tr><th>Case</th><th>Real success</th><th>Sim success</th><th>Real P95 (ms)</th><th>Sim P95 (ms)</th><th>Real req/s</th><th>Sim req/s</th><th>Simulation run</th></tr></thead><tbody>{rows}</tbody></table><h2>Interpretation & limitations</h2><ul>{notes}</ul></section></main></html>'''


if __name__ == '__main__':
    source, dest = map(Path, sys.argv[1:3])
    report = compare(json.loads(source.read_text()))
    dest.write_text(json.dumps(report,indent=2)+'\n')
    dest.with_suffix('.html').write_text(html_report(report))
    for row in report['comparisons']:
        print(f"{row['case']}: real {row['real']['successful']}/{row['real']['requests']}; simulation {row['simulation']['successful']}/{row['simulation']['requests']}; run #{row['simulation_id']}")
