#!/usr/bin/env python3
"""Integration tests and deterministic seeded example; no external targets."""
import base64, json, os, time, urllib.request, urllib.error, statistics, concurrent.futures
from pathlib import Path

def env():
    values=dict(line.strip().split('=',1) for line in Path('.env.demo').read_text().splitlines() if line.strip() and not line.startswith('#'))
    return values
V=env(); BASE=V['FV_DEMO_ORIGIN']; AUTH='Basic '+base64.b64encode((V['FV_DEMO_USER']+':'+V['FV_DEMO_PASSWORD']).encode()).decode()
OPENER=urllib.request.build_opener(urllib.request.ProxyHandler({}))
def call(path, body=None, status=200, auth=True, origin=None, raw=False, method=None):
    headers={}
    if auth:headers['Authorization']=AUTH
    if body is not None:headers.update({'Content-Type':'application/json','Origin':BASE if origin is None else origin})
    data=None if body is None else (body if isinstance(body,bytes) else json.dumps(body).encode())
    req=urllib.request.Request(BASE+path,data=data,headers=headers,method=method)
    try:
        with OPENER.open(req,timeout=65) as res:
            assert res.status==status,(path,res.status,status)
            out=res.read();return (out,res.headers) if raw else json.loads(out)
    except urllib.error.HTTPError as e:
        assert e.code==status,(path,e.code,status,e.read(200))
        return json.loads(e.read())

def seed():
    name='Portfolio demo: Payment outage (seed 42)'
    projects=call('/api/v1/projects?limit=50')
    p=next((p for p in projects if p['name']==name),None)
    def service(n,deps):return dict(id=n,capacity=4,queue_capacity=20,processing_ms=10,jitter_ms=0,timeout_ms=0,dependencies=deps)
    if p is None:p=call('/api/v1/projects',dict(name=name,description='Synthetic demonstration; no private data',services=[service('gateway',['payment']),service('payment',[])]),201)
    scenarios=call('/api/v1/scenarios?limit=50')
    s=next((s for s in scenarios if s['project_id']==p['id'] and s['name']==name),None)
    if s is None:s=call('/api/v1/scenarios',dict(name=name,project_id=p['id'],horizon_ms=2000,max_events=2000,configuration=dict(workload=dict(entry_service='gateway',count=12,start_ms=0,interval_ms=30),faults=[dict(service_id='payment',kind='OUTAGE',start_ms=60,duration_ms=100)],traffic_spikes=[],replica_groups=[])),201)
    runs=call('/api/v1/simulations?limit=50')
    r=next((r for r in runs if r['scenario_id']==s['id'] and r['seed']==42),None)
    if r is None:r=call('/api/v1/simulations',dict(scenario_id=s['id'],seed=42),201)
    return r['id']

def main():
    for i in range(60):
        try:
            assert call('/health')['database']=='ok';break
        except (OSError,AssertionError):time.sleep(2)
    else:raise SystemExit('Demo gateway/backend not ready')
    assert call('/health',status=401,auth=False)['error']
    html,headers=call('/',raw=True);assert b'FailureVerse' in html and headers['Content-Security-Policy'] and headers['X-Content-Type-Options']=='nosniff'
    for path in ('/api/v1/lab/status','/api/v1/lab/history','/api/v1/lab/run'):
        assert call(path,status=403)['error']
    assert call('/api/v1/lab/run',{},403)['error']
    assert call('/api/v1/projects',{},403,origin='https://untrusted.invalid')['error']
    assert call('/api/v1/projects',b'x'*(256*1024+1),413)['error']
    rid=seed();path=f'/api/v1/intelligence/{rid}'
    baseline=call(f'/api/v1/simulations/{rid}/metrics'); findings=call(path)
    change={'kind':'replica','target':'payment'}
    result=call(path+'/evaluate',change);repeat=call(path+'/evaluate',change)
    assert result['persisted'] is False and result['variant']==repeat['variant']
    assert baseline==call(f'/api/v1/simulations/{rid}/metrics')
    assert (baseline['business']['successful'],result['variant']['business']['successful'])==(9,12)
    assert findings['run_id']==rid
    print(f'PASS: authenticated demo, denied lab, CSRF/body limits, real run #{rid}, 9/12 -> 12/12, immutable baseline')
    def sample(_):
        start=time.perf_counter();call('/health');return (time.perf_counter()-start)*1000
    start=time.perf_counter()
    with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool: vals=sorted(pool.map(sample,range(30)))
    report={'endpoint':'GET /health','requests':len(vals),'concurrency':2,'median_ms':statistics.median(vals),'p95_ms':vals[28],'requests_per_second':len(vals)/(time.perf_counter()-start),'baseline_run':rid,'scope':'local/network health endpoint only; not simulation throughput'}
    Path('lab/reports/demo').mkdir(parents=True,exist_ok=True)
    Path('lab/reports/demo/benchmark.json').write_text(json.dumps(report,indent=2)+'\n')
    print(json.dumps(report,indent=2));print('PASS: demo API integration and bounded health benchmark')
if __name__=='__main__':main()
