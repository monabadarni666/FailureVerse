import json
import tempfile
import threading
import unittest
import urllib.error
import urllib.request
from http.server import ThreadingHTTPServer
from pathlib import Path
from unittest.mock import patch
import workspace


def fixtures(root):
    current = root/'lab/reports/phase10'; current.mkdir(parents=True)
    real={'schema_version':1,'recorded_at':'2026-12-14T00:00:00Z','cases':[]}
    analysis={'schema_version':1,'trace_count':96,'span_count':96,'cases':[]}
    traces=[]; logs=[]
    for n, case in enumerate(sorted(workspace.CASES)):
        rows=[]; metrics={'requests':24,'successful':24,'success_rate':1.0,'p95_success_ms':2.0}
        for i in range(24):
            tid=f'{n*24+i+1:032x}'; sid=f'{n*24+i+1:016x}'
            rows.append({'trace_id':tid,'id':i,'status':200,'success':True,'latency_ms':2,'payment_attempts':1})
            traces.append({'spans':[{'traceID':tid,'spanID':sid}],'processes':{}})
            logs.append({'event':'span_completed','trace_id':tid,'span_id':sid})
        real['cases'].append({'case':case,'metrics':metrics,'requests':rows})
        analysis['cases'].append({'case':case,'metrics':metrics,'requests':24,'spans':24})
    for name, data in [('real.json',real),('analysis.json',analysis),('traces.json',traces)]:
        (current/name).write_text(json.dumps(data))
    (current/'logs.jsonl').write_text(''.join(json.dumps(r)+'\n' for r in logs))
    return real,analysis,traces,logs


class WorkspaceTests(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory(); self.root=Path(self.tmp.name)
        self.data=fixtures(self.root); self.ws=workspace.Workspace(self.root)
    def tearDown(self):
        if self.ws.thread: self.ws.thread.join(timeout=5)
        self.tmp.cleanup()
    def test_archive_and_trace_lookup(self):
        id=self.ws.archive(); self.assertEqual(self.ws.archive(),id)
        self.assertEqual(len(self.ws.list()),1)
        self.assertEqual(self.ws.report(id,'analysis')['trace_count'],96)
        tid=self.data[0]['cases'][0]['requests'][0]['trace_id']
        self.assertEqual(len(self.ws.trace(id,tid)['logs']),1)
        self.assertIsNone(self.ws.report(id,'comparison'))
    def test_reject_missing_logs(self):
        (self.ws.current/'logs.jsonl').write_text('')
        with self.assertRaises(AssertionError): self.ws.archive()
        self.assertEqual(self.ws.list(),[])
    def test_reject_wrong_trace_and_metrics(self):
        real,a,t,l=self.data; t[0]['spans'][0]['traceID']='f'*32
        with self.assertRaises(AssertionError): workspace.validate_snapshot(real,a,t,l)
        t[0]['spans'][0]['traceID']=real['cases'][0]['requests'][0]['trace_id']; a['cases'][0]['spans']=23
        with self.assertRaises(AssertionError): workspace.validate_snapshot(real,a,t,l)
    def test_active_cli_lock(self):
        (self.root/'lab/.run-lock').mkdir()
        with self.assertRaises(ValueError): self.ws.archive()
    def test_paths_restricted(self):
        for id in ('../../.env','a'*25):
            with self.assertRaises(ValueError): self.ws.entry(id)
        id=self.ws.archive()
        with self.assertRaises(ValueError): self.ws.report(id,'../../.env')
        with self.assertRaises(ValueError): self.ws.trace(id,'../x')
    def test_single_job(self):
        release=threading.Event()
        with patch.object(self.ws,'archive',side_effect=lambda: (release.wait(3),'a'*24)[1]):
            self.ws.start('archive')
            try:
                with self.assertRaises(RuntimeError): self.ws.start('run')
            finally: release.set(); self.ws.thread.join()
        self.assertEqual(self.ws.status()['state'],'done')
    def test_fixed_run_and_backup(self):
        commands=[]
        def fake(argv):
            commands.append(argv)
            if argv[-1]=='scripts/phase10-run.sh': fixtures(self.root)
        self.ws.execute=fake
        id=self.ws.run()
        self.assertEqual(commands,[['bash','scripts/phase10-stop.sh'],['bash','scripts/phase10-run.sh']])
        self.assertTrue(any(p.name.startswith('previous-') for p in self.ws.history.iterdir()))
        self.assertEqual(self.ws.list()[0]['id'],id)
    def test_comparison_is_bound_to_exact_archive(self):
        id=self.ws.archive(); real=self.data[0]; calls=[]
        def fake(argv):
            calls.append(argv)
            Path(argv[-1]).write_text(json.dumps({'lab':real,'comparisons':[{'case':c['case'],'real':c['metrics'],'simulation_id':i+1} for i,c in enumerate(real['cases'])]}))
        self.ws.execute=fake
        self.ws.compare(id); self.ws.compare(id)
        self.assertEqual(len(calls),1); self.assertTrue(self.ws.list()[0]['has_comparison'])
        self.assertEqual(calls[0][0:2],['python3','scripts/phase9-compare.py'])
    def test_http_token_and_routes(self):
        token='x'*48
        server=ThreadingHTTPServer(('127.0.0.1',0),workspace.make_handler(self.ws,token))
        thread=threading.Thread(target=server.serve_forever); thread.start()
        base=f'http://127.0.0.1:{server.server_port}'
        def get(path,method='GET',auth=True,data=None):
            req=urllib.request.Request(base+path,data=data,method=method,headers={'X-FV-Bridge-Token':token} if auth else {})
            with workspace.OPENER.open(req,timeout=3) as r:return r.status,json.load(r)
        try:
            for path,method,auth,data,status in [('/history','GET',False,None,403),('/run','GET',True,None,404),('/run','POST',True,b'{}',400),('/history?url=evil','GET',True,None,400),('/anything','POST',True,None,404)]:
                with self.assertRaises(urllib.error.HTTPError) as e:get(path,method,auth,data)
                self.assertEqual(e.exception.code,status)
            self.assertEqual(get('/status')[1]['state'],'idle')
            self.assertEqual(get('/archive','POST')[0],202)
            self.ws.thread.join(timeout=5)
            self.assertEqual(len(get('/history')[1]),1)
        finally: server.shutdown();server.server_close();thread.join()

if __name__=='__main__': unittest.main()
