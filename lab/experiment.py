"""Bounded, fixed-target experiments using real HTTP and Toxiproxy TCP faults."""
import concurrent.futures
import json
import math
import statistics
import time
import telemetry
import urllib.error
import urllib.request
from datetime import datetime, timezone

CONTROL = 'http://toxiproxy:8474'
GATEWAY = 'http://gateway:8000'
COUNT, INTERVAL_MS, START_MS, DURATION_MS, HORIZON_MS = 24, 100, 600, 1000, 4000
CASES = {'baseline': (None, False), 'outage': ('outage', False),
         'latency': ('latency', False), 'outage_retry': ('outage', True)}
OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def http(url, body=None, method='GET', headers=None, timeout=3):
    req = urllib.request.Request(url, data=None if body is None else json.dumps(body).encode(),
        headers={'Content-Type': 'application/json', **(headers or {})}, method=method)
    with OPENER.open(req, timeout=timeout) as r:
        data = r.read()
        return json.loads(data) if data else None


def control(path, body=None, method='GET'):
    return http(CONTROL + path, body, method)


def reset_proxy():
    if 'payment' in control('/proxies'):
        control('/proxies/payment', method='DELETE')
    control('/proxies', {'name': 'payment', 'listen': '0.0.0.0:8666',
        'upstream': 'payment:8000', 'enabled': True}, 'POST')


def change_fault(kind, active):
    if kind == 'outage':
        control('/proxies/payment', {'enabled': not active}, 'POST')
    elif kind == 'latency':
        path = '/proxies/payment/toxics'
        if active:
            control(path, {'name': 'response_delay', 'type': 'latency', 'stream': 'downstream',
                'toxicity': 1.0, 'attributes': {'latency': 120, 'jitter': 0}}, 'POST')
        else:
            control(path + '/response_delay', method='DELETE')


def wait_ready():
    for _ in range(60):
        try:
            control('/proxies')
            http(GATEWAY + '/health')
            reset_proxy()
            http(GATEWAY + '/work')
            return
        except (OSError, urllib.error.URLError):
            time.sleep(0.5)
    raise RuntimeError('Lab did not become ready')


def sleep_until(t):
    time.sleep(max(0, t - time.monotonic()))


def measure(i, origin, protected, case="unknown"):
    if not telemetry.ENABLED:
        return _measure(i, origin, protected, {})
    with telemetry.Span("runner", "request", 3, **{"lab.case": case, "lab.request_id": str(i)}) as span:
        row = _measure(i, origin, protected, span.headers())
        span.result(row["status"])
        row["trace_id"] = span.trace_id
        return row


def _measure(i, origin, protected, trace_headers):
    start = time.monotonic()
    status, attempts = 0, None
    try:
        data = http(GATEWAY + '/work', headers={'X-Request-ID': str(i),
            'X-Lab-Retry': '1' if protected else '0', **trace_headers})
        status, attempts = 200, data['attempts']
    except urllib.error.HTTPError as e:
        status = e.code
        with e:
            try:
                attempts = json.load(e).get('attempts')
            except (ValueError, OSError):
                pass
    except (OSError, urllib.error.URLError):
        pass
    return {'id': i, 'start_ms': round((start-origin)*1000, 3),
        'latency_ms': round((time.monotonic()-start)*1000, 3),
        'status': status, 'success': status == 200, 'payment_attempts': attempts}


def percentile(values, p):
    return sorted(values)[math.ceil(len(values)*p)-1] if values else None


def summarize(rows, seconds):
    success = [r['latency_ms'] for r in rows if r['success']]
    return {'requests': len(rows), 'successful': len(success), 'failed': len(rows)-len(success),
        'success_rate': len(success)/len(rows) if rows else None,
        'p95_success_ms': percentile(success, 0.95),
        'mean_success_ms': statistics.mean(success) if success else None,
        'successful_per_second': len(success)/seconds}


def run_case(name):
    kind, protected = CASES[name]
    reset_proxy()
    http(GATEWAY + '/work')  # readiness probe, not measured
    origin = time.monotonic() + 0.1
    events = []
    def fault_worker():
        if not kind:
            return
        sleep_until(origin + START_MS/1000)
        change_fault(kind, True)
        events.append({'type': 'fault_applied', 'time_ms': (time.monotonic()-origin)*1000})
        sleep_until(origin + (START_MS+DURATION_MS)/1000)
        change_fault(kind, False)
        events.append({'type': 'fault_removed', 'time_ms': (time.monotonic()-origin)*1000})
    try:
        with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool, concurrent.futures.ThreadPoolExecutor(max_workers=1) as controller:
            fault = controller.submit(fault_worker)
            jobs = []
            for i in range(COUNT):
                sleep_until(origin+i*INTERVAL_MS/1000)
                jobs.append(pool.submit(measure, i, origin, protected, name))
            rows = [job.result() for job in jobs]
            fault.result()
        elapsed = max(HORIZON_MS/1000, time.monotonic()-origin)
        sleep_until(origin+elapsed)
        return {'case': name, 'fault': kind, 'retry': protected, 'events': events,
            'observation_seconds': elapsed, 'requests': rows, 'metrics': summarize(rows, elapsed)}
    finally:
        reset_proxy()


def validate(cases):
    by = {r['case']:r for r in cases}
    assert set(by) == set(CASES)
    for r in cases:
        assert r['metrics']['requests'] == COUNT
        if r['fault']:
            assert [e['type'] for e in r['events']] == ['fault_applied','fault_removed']
            assert any(x['success'] for x in r['requests'] if x['start_ms'] >= r['events'][-1]['time_ms']), 'No recovery'
    assert by['baseline']['metrics']['successful'] == COUNT, 'Baseline failed'
    assert by['outage']['metrics']['failed'] > 0, 'Outage was not observed'
    assert by['latency']['metrics']['p95_success_ms'] > by['baseline']['metrics']['p95_success_ms'] + 60, 'Latency was not observed'
    assert any((r['payment_attempts'] or 0)>1 for r in by['outage_retry']['requests']), 'Retry was not observed'


if __name__ == '__main__':
    wait_ready()
    results = [run_case(name) for name in CASES]
    validate(results)
    if telemetry.ENABLED and not telemetry.flush():
        raise RuntimeError("Telemetry queue did not drain")
    print(json.dumps({'schema_version': 1, 'recorded_at': datetime.now(timezone.utc).isoformat(),
        'config': {'count': COUNT, 'interval_ms': INTERVAL_MS, 'fault_start_ms': START_MS,
        'fault_duration_ms': DURATION_MS, 'horizon_ms': HORIZON_MS}, 'cases': results}, indent=2))
