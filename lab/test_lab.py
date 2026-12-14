import json
import threading
import unittest
from http.server import ThreadingHTTPServer
from unittest.mock import patch
import urllib.request
import urllib.error
import experiment
import service

class Tests(unittest.TestCase):
    def test_metrics(self):
        rows = [{'success': True,'latency_ms': 10}, {'success': False,'latency_ms': 200}, {'success': True,'latency_ms': 30}]
        r = experiment.summarize(rows, 2)
        self.assertEqual(r['successful'], 2)
        self.assertEqual(r['p95_success_ms'], 30)
        self.assertEqual(r['successful_per_second'], 1)
        self.assertIsNone(experiment.percentile([], .95))

    def test_outage_control(self):
        with patch('experiment.control') as c:
            experiment.change_fault('outage', True)
            c.assert_called_once_with('/proxies/payment', {'enabled': False}, 'POST')

    def test_latency_control(self):
        with patch('experiment.control') as c:
            experiment.change_fault('latency', True)
            self.assertEqual(c.call_args.args[1]['attributes']['latency'], 120)
            experiment.change_fault('latency', False)
            c.assert_called_with('/proxies/payment/toxics/response_delay', method='DELETE')

    def test_payment_http(self):
        server = ThreadingHTTPServer(('127.0.0.1',0),service.handler_for('payment'))
        t = threading.Thread(target=server.serve_forever, daemon=True)
        t.start()
        try:
            url = f'http://127.0.0.1:{server.server_port}'
            with urllib.request.urlopen(url+'/work') as r:
                self.assertEqual(json.load(r)['role'],'payment')
            with self.assertRaises(urllib.error.HTTPError) as e:
                urllib.request.urlopen(url+'/external')
            self.assertEqual(e.exception.code,404)
        finally:
            server.shutdown(); server.server_close(); t.join()

    def test_retry_bound(self):
        with patch.object(service.OPENER, 'open', side_effect=OSError('offline')) as op, patch('service.time.sleep'):
            self.assertEqual(service.dependency('order','1',True), (False,3))
            self.assertEqual(op.call_count,3)
            op.reset_mock()
            self.assertEqual(service.dependency('order','1',False), (False,1))
            self.assertEqual(op.call_count,1)


class ComparisonTests(unittest.TestCase):
    def test_comparison_contract(self):
        import importlib.util
        from pathlib import Path
        spec = importlib.util.spec_from_file_location('compare',Path(__file__).resolve().parents[1]/'scripts/phase9-compare.py')
        mod = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(mod)
        settings = {'count':24,'interval_ms':100,'fault_start_ms':600,'fault_duration_ms':1000,'horizon_ms':4000}
        services, scenario = mod.config('outage_retry', settings)
        self.assertEqual(services[1]['retry']['max_attempts'],3)
        self.assertEqual(scenario['configuration']['faults'][0]['kind'],'OUTAGE')
        def fake(path, body=None, expected=200):
            if path == '/health': return {'database':'ok'}
            if path.endswith('/metrics'):
                return {'business': {'arrived':24,'successful':18,'unsuccessful':6,'success_rate':.75,'successful_latency':{'p95_ms':30,'mean_ms':30}}}
            self.assertEqual(expected,201)
            return {'id':1}
        real = {'config':settings,'cases':[{'case':'outage_retry','metrics':{'requests':24,'successful':12,'success_rate':.5,'p95_success_ms':40,'successful_per_second':3}}]}
        with patch.object(mod,'call',side_effect=fake):
            r = mod.compare(real)
        self.assertEqual(r['comparisons'][0]['success_delta_percentage_points'],-25)
        self.assertIn('Real Microservices Experiment Lab',mod.html_report(r))

if __name__ == '__main__':
    unittest.main()
