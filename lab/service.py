"""Fixed-role HTTP services for an isolated, synthetic workload."""
import json
import os
import threading
import time
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

ROLE = os.environ.get('LAB_ROLE', 'payment')
TARGETS = {'gateway': 'http://order:8000/work', 'order': 'http://toxiproxy:8666/work'}
OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def dependency(role, request_id, protected):
    attempts = 3 if role == 'order' and protected else 1
    for attempt in range(attempts):
        try:
            req = urllib.request.Request(TARGETS[role], headers={
                'X-Request-ID': request_id, 'X-Lab-Retry': '1' if protected else '0',
                'Connection': 'close'})
            with OPENER.open(req, timeout=0.5 if role == 'order' else 2.0) as res:
                payload = json.load(res)
                return True, payload['attempts'] + (attempt + 1 if role == 'order' else 0)
        except urllib.error.HTTPError as e:
            with e:
                if role == 'gateway':
                    try:
                        return False, json.load(e).get('attempts', 0)
                    except (ValueError, OSError):
                        return False, 0
        except (OSError, urllib.error.URLError, ValueError, KeyError):
            pass
        if attempt + 1 < attempts:
            time.sleep(0.05 * 2 ** attempt)
    return False, attempts if role == 'order' else 0


def handler_for(role):
    slots = threading.BoundedSemaphore(16)
    class Handler(BaseHTTPRequestHandler):
        def log_message(self, *_):
            pass

        def reply(self, code, payload):
            body = json.dumps(payload).encode()
            self.send_response(code)
            self.send_header('Content-Type', 'application/json')
            self.send_header('Content-Length', str(len(body)))
            self.end_headers()
            try:
                self.wfile.write(body)
            except (BrokenPipeError, ConnectionResetError):
                pass

        def do_GET(self):
            if self.path == '/health':
                return self.reply(200, {'role': role, 'status': 'ok'})
            if self.path != '/work':
                return self.reply(404, {'error': 'not found'})
            if not slots.acquire(blocking=False):
                return self.reply(503, {'error': 'capacity', 'attempts': 0})
            try:
                time.sleep(0.01)
                if role == 'payment':
                    ok, attempts = True, 0
                else:
                    ok, attempts = dependency(role, self.headers.get('X-Request-ID', '')[:80], self.headers.get('X-Lab-Retry') == '1')
                return self.reply(200 if ok else 503, {'role': role, 'attempts': attempts})
            finally:
                slots.release()
    return Handler


if __name__ == '__main__':
    if ROLE not in ('gateway', 'order', 'payment'):
        raise SystemExit('Invalid lab role')
    ThreadingHTTPServer(('0.0.0.0', 8000), handler_for(ROLE)).serve_forever()
