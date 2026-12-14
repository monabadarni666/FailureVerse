#!/usr/bin/env python3
"""Real Phase 11 integration through Vite; retains clearly labelled baseline only."""
import json
import urllib.request
import urllib.error
from datetime import datetime, timezone

BASE = 'http://127.0.0.1:5173'
OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))

def call(path, body=None, status=200):
    req = urllib.request.Request(BASE + path,
        data=None if body is None else json.dumps(body).encode(),
        headers={'Content-Type': 'application/json'})
    try:
        with OPENER.open(req, timeout=65) as res:
            assert res.status == status, (path, res.status, status)
            return json.load(res)
    except urllib.error.HTTPError as exc:
        assert exc.code == status, (path, exc.code, status, exc.read())
        return json.load(exc)

def service(name, deps):
    return dict(id=name, capacity=4, queue_capacity=20, processing_ms=10,
        jitter_ms=0, timeout_ms=0, dependencies=deps)

assert call('/health')['database'] == 'ok'
name = 'Phase 11 smoke ' + datetime.now(timezone.utc).isoformat()
p = call('/api/v1/projects', {'name':name,'description':'Retained Phase 11 integration baseline',
    'services':[service('gateway',['payment']),service('payment',[])]},201)
s = call('/api/v1/scenarios', {'project_id':p['id'],'name':name,'horizon_ms':2000,'max_events':2000,
    'configuration':{'workload':{'entry_service':'gateway','count':12,'start_ms':0,'interval_ms':30},
    'faults':[{'service_id':'payment','kind':'OUTAGE','start_ms':60,'duration_ms':100}],
    'traffic_spikes':[],'replica_groups':[]}},201)
r = call('/api/v1/simulations', {'scenario_id':s['id'],'seed':42},201)
run_id = r['id']
base = f'/api/v1/simulations/{run_id}'
path = f'/api/v1/intelligence/{run_id}'
original = call(base)
original_metrics = call(base+'/metrics')
assert original_metrics['business']['successful'] < 12
analysis = call(path)
assert analysis['run_id'] == run_id and analysis['seed'] == 42
payment = next(x for x in analysis['risks'] if x['service']=='payment')
assert payment['candidate'] and 'gateway' in payment['entries']
assert any(f['change']['kind']=='replica' and f['change']['target']=='payment' for f in analysis['findings'])
change = {'kind':'replica','target':'payment'}
result = call(path+'/evaluate',change)
assert result['persisted'] is False and result['seed']==42
assert result['baseline']==original_metrics
assert result['variant']['business']['successful'] > original_metrics['business']['successful']
assert result['variant']['business']['arrived']==12
assert len(result['configuration']['services'])==3
assert result['configuration']['scenario']['configuration']['workload']==original['configuration']['scenario']['configuration']['workload']
assert result['configuration']['scenario']['configuration']['faults']==original['configuration']['scenario']['configuration']['faults']
assert call(path+'/evaluate',change)['variant']==result['variant'], 'repeat is not deterministic'
for bad in [{'kind':'capacity','target':'payment','value':1001},{'kind':'replica','target':'gateway'},{'kind':'unknown','target':'payment'}]:
    assert call(path+'/evaluate',bad,422)['error']
assert call(path+'/evaluate',{'kind':'capacity','target':'payment','value':8,'unknown':True},400)['error']
assert call(path+'/evaluate',{'kind':'queue','target':'payment'},400)['error']
assert call('/api/v1/intelligence/0',status=400)['error']
assert call(path+'/evaluate',status=405)['error']
assert call(base)==original and call(base+'/metrics')==original_metrics
assert call('/api/v1/simulations?after_id='+str(run_id)) == [], 'unexpected stored variant or concurrent run'
# Exercise Phase 10 import endpoint using actual generated evidence when present.
from pathlib import Path
report = Path('lab/reports/phase10/analysis.json')
if report.exists():
    raw=json.loads(report.read_text())
    body={k:raw[k] for k in ('schema_version','trace_count','span_count')}
    body['cases']=[]
    keys=('case','requests','spans','failed_payment_attempts','extra_attempts','p95_payment_call_ms','p95_payment_server_ms')
    for c in raw['cases']:
        body['cases'].append({**{k:c[k] for k in keys},'metrics':{k:c['metrics'][k] for k in ('success_rate','p95_success_ms')}})
    assert len(call('/api/v1/intelligence/lab',body))==3
    print('PASS: actual Phase 10 report imported through API')
else:
    print('SKIP: local Phase 10 report not present; lab decoder covered by Go tests')
assert call('/api/v1/intelligence/lab',{'schema_version':1,'trace_count':0,'span_count':0,'cases':[]},422)['error']
print('PASS: real Phase 11 analysis, replica what-if, repeatability, immutable baseline and input validation')
print(f'Baseline run #{run_id}: {original_metrics["business"]["successful"]}/12 → {result["variant"]["business"]["successful"]}/12 with independent replica')
