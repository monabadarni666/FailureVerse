import importlib.util
import json
import threading
import time
import unittest
from pathlib import Path
from http.server import ThreadingHTTPServer
from unittest.mock import patch
import experiment
import service
import telemetry

spec = importlib.util.spec_from_file_location('analysis10', Path(__file__).resolve().parents[1]/'scripts/phase10-analyze.py')
analysis = importlib.util.module_from_spec(spec); spec.loader.exec_module(analysis)


class Tests(unittest.TestCase):
    def test_parent_validation(self):
        valid='00-'+'a'*32+'-'+'b'*16+'-01'
        self.assertEqual(telemetry.parse_parent(valid),('a'*32,'b'*16))
        for bad in ['',valid.upper(),'00-'+'0'*32+'-'+'b'*16+'-01',valid+'x']:
            self.assertIsNone(telemetry.parse_parent(bad))

    def test_otlp_payload_and_status(self):
        with patch.object(telemetry,'ENABLED',True),patch.object(telemetry,'log'),patch.object(telemetry,'enqueue') as e:
            with telemetry.Span('runner','request',3) as root:
                with telemetry.Span('gateway','GET /work',2) as child: child.result(503)
                root.result(503)
            self.assertEqual(child.trace_id,root.trace_id)
            child_record=e.call_args_list[0].args[1]
            self.assertEqual(child_record['parentSpanId'],root.span_id)
            self.assertEqual(child_record['status']['code'],2)
            data=telemetry.payload([c.args for c in e.call_args_list])
            self.assertEqual(len(data['resourceSpans']),2)
            self.assertEqual(json.loads(json.dumps(data)),data)

    def test_metrics_histogram(self):
        with patch.object(telemetry,'ENABLED',True),patch.object(telemetry,'log'),patch.object(telemetry,'enqueue'):
            with telemetry.Span('payment','GET /work',2) as s: s.result(200)
            body=telemetry.metrics_text()
            self.assertIn('fv_lab_operations_total{service="payment",operation="GET /work",outcome="ok"}',body)
            self.assertIn('le="+Inf"',body)

    def test_real_http_trace_tree(self):
        servers=[]; threads=[]
        try:
            for role in ('payment','order','gateway'):
                srv=ThreadingHTTPServer(('127.0.0.1',0),service.handler_for(role)); servers.append(srv)
                t=threading.Thread(target=srv.serve_forever,daemon=True);t.start();threads.append(t)
            url=lambda s:f'http://127.0.0.1:{s.server_port}'
            with patch.object(telemetry,'ENABLED',True),patch.object(telemetry,'log'),patch.object(telemetry,'enqueue') as e,patch.object(service,'TARGETS',{'gateway':url(servers[1])+'/work','order':url(servers[0])+'/work'}),patch.object(experiment,'GATEWAY',url(servers[2])):
                row=experiment.measure(7,time.monotonic(),False,'baseline')
                self.assertTrue(row['success'])
                for _ in range(100):
                    if e.call_count==6: break
                    time.sleep(.01)
                records=[c.args for c in e.call_args_list]
            self.assertEqual(len(records),6)
            self.assertTrue(all(s['traceId']==row['trace_id'] for _,s in records))
            processes={role:{'serviceName':role} for role,_ in records}
            spans=[]
            for role,s in records:
                spans.append({'traceID':s['traceId'],'spanID':s['spanId'],'processID':role,'operationName':s['name'],'duration':(int(s['endTimeUnixNano'])-int(s['startTimeUnixNano']))//1000,
                    'references':[{'refType':'CHILD_OF','spanID':s['parentSpanId']}] if 'parentSpanId' in s else [],
                    'tags':[{'key':a['key'],'value':next(iter(a['value'].values()))} for a in s['attributes']]})
            trace={'spans':spans,'processes':processes}
            result=analysis.inspect_trace(trace,row,'baseline')
            self.assertEqual(result['services'],['gateway','order','payment'])
            self.assertEqual(result['payment_attempts'],1)
            broken={'spans':[s for s in spans if s['processID']!='payment'],'processes':processes}
            with self.assertRaises(AssertionError): analysis.inspect_trace(broken,row,'baseline')
        finally:
            for s in servers: s.shutdown(); s.server_close()
            for t in threads: t.join()

    def test_retry_spans(self):
        with patch.object(telemetry,'ENABLED',True),patch.object(telemetry,'log'),patch.object(telemetry,'enqueue') as e,patch.object(service.OPENER,'open',side_effect=OSError('offline')),patch('service.time.sleep'):
            self.assertEqual(service.dependency('order','3',True),(False,3))
            self.assertEqual(e.call_count,3)
            self.assertTrue(all(c.args[1]['status']['code']==2 for c in e.call_args_list))

    def test_analysis_findings(self):
        cases=[]
        for name in ('baseline','outage','latency','outage_retry'):
            row={'span_count':6,'trace_id':'a'*32,'success':name!='outage','latency_ms':42,'failed_payment_attempts':int(name in ('outage','outage_retry')),'payment_attempts':3 if name=='outage_retry' else 1,'payment_call_ms':[140 if name=='latency' else 20],'payment_server_ms':[10]}
            cases.append({'case':name,'metrics':{'success_rate':.5,'p95_success_ms':42},'traces':[row]})
        result,findings=analysis.analyze(cases)
        self.assertEqual(result[-1]['extra_attempts'],2)
        self.assertIn('140.00',findings[1]['finding'])
        self.assertIn('Evidence-based',analysis.render({'cases':result,'findings':findings,'trace_count':4,'span_count':24}))

if __name__=='__main__': unittest.main()
