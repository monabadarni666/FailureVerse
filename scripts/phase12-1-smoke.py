#!/usr/bin/env python3
"""Exercise the real browser-facing Go/Vite API; --run restarts only the Phase 10 lab."""
import argparse
import json
import time
import urllib.error
import urllib.request

BASE='http://127.0.0.1:5173'
OPENER=urllib.request.build_opener(urllib.request.ProxyHandler({}))

def call(path, method='GET', body=None, local=True):
    headers={'X-FailureVerse-Local':'1'} if local else {}
    if body is not None: headers['Content-Type']='application/json'
    req=urllib.request.Request(BASE+path,method=method,data=None if body is None else json.dumps(body).encode(),headers=headers)
    with OPENER.open(req,timeout=20) as r:return json.load(r)

def lab(path,method='GET'):return call('/api/v1/lab/'+path,method)

def job(path):
    assert lab(path,'POST')['state']=='running'
    deadline=time.monotonic()+1250
    while time.monotonic()<deadline:
        status=lab('status')
        if status['state']=='done':return status['id']
        if status['state']=='failed':raise RuntimeError(status['message'])
        time.sleep(2)
    raise RuntimeError('Lab job timed out')

def main():
    parser=argparse.ArgumentParser();parser.add_argument('--run',action='store_true',help='Run the real fixed suite (restarts Phase 10 monitoring)');args=parser.parse_args()
    assert call('/health')['database']=='ok'
    try:call('/api/v1/lab/run','POST',local=False)
    except urllib.error.HTTPError as e: assert e.code==403
    else:raise AssertionError('Missing explicit local header was accepted')
    id=job('run' if args.run else 'archive')
    print('PASS: fixed lab completed and archived' if args.run else 'PASS: existing report archived',id,flush=True)
    assert any(e['id']==id for e in lab('history'))
    real=lab(f'reports/{id}/real');analysis=lab(f'reports/{id}/analysis')
    rows=[r for c in real['cases'] for r in c['requests']];assert len(rows)==len({r['trace_id'] for r in rows})==96==analysis['trace_count']
    count=0
    for row in rows:
        trace=lab(f'traces/{id}/{row["trace_id"]}')
        spans=trace['trace']['spans']; count+=len(spans)
        assert spans and {s['spanID'].lower().zfill(16) for s in spans}<={l['span_id'] for l in trace['logs']}
    assert count==analysis['span_count']; print(f'PASS: all 96 archived traces / {count} spans served with correlated logs',flush=True)
    assert job('compare/'+id)==id
    comparison=lab(f'reports/{id}/comparison'); assert len(comparison['comparisons'])==4
    for c in comparison['comparisons']:
        assert c['real']==next(x['metrics'] for x in real['cases'] if x['case']==c['case'])
        assert call(f'/api/v1/simulations/{c["simulation_id"]}')['id']==c['simulation_id']
    print('PASS: real vs simulated comparison bound to the same archived run',flush=True)
    projected={'schema_version':analysis['schema_version'],'trace_count':analysis['trace_count'],'span_count':analysis['span_count'],'cases':[{**{k:c[k] for k in ('case','requests','spans','failed_payment_attempts','extra_attempts','p95_payment_call_ms','p95_payment_server_ms')},'metrics':{k:c['metrics'][k] for k in ('success_rate','p95_success_ms')}} for c in analysis['cases']]}
    assert len(call('/api/v1/intelligence/lab','POST',projected))==3
    print('PASS: archived lab evidence connected to Phase 11 recommendation API',flush=True)
    m=lab('monitors')
    if args.run:
        assert m['grafana']['reachable'] and m['grafana']['healthy'] and m['jaeger']['reachable'] and m['prometheus']['healthy']
    print('Live monitoring:',json.dumps(m),flush=True)
    print('===== PHASE 12.1 LIVE INTEGRATION PASSED =====',flush=True)

if __name__=='__main__':main()
