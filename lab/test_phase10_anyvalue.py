"""Regression fixtures for Jaeger warning arrays and nested OTLP AnyValue."""
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch
import test_phase10_jaeger_v3 as v3

analysis = v3.analysis


def attr(key, value):
    return {'key': key, 'value': value}


def root(response):
    return response['result']['resourceSpans'][0]['scopeSpans'][0]['spans'][0]


def decode(response):
    return analysis.normalize_v3_trace(response['result'])


class AnyValueTests(unittest.TestCase):
    def test_warning_array_kept_and_full_trace_validates(self):
        response = v3.sample_response()
        root(response)['attributes'].append(attr('@jaeger@warnings', {'arrayValue': {
            'values': [{'stringValue': 'example clock adjustment warning'}]}}))
        trace = decode(response)
        self.assertEqual(analysis.inspect_trace(trace, v3.ROW, 'baseline')['span_count'], 6)
        span = next(s for s in trace['spans'] if s['processID'] == 'runner')
        self.assertEqual(analysis.tags(span)['@jaeger@warnings'], ['example clock adjustment warning'])

    def test_nested_map_and_array(self):
        value = {'kvlistValue': {'values': [attr('details', {'arrayValue': {
            'values': [{'intValue': '7'}, {'boolValue': False},
                       {'kvlistValue': {'values': [attr('note', {'stringValue': 'ok'})]}}]}})]}}
        self.assertEqual(analysis.otel_value(value, 'nested'), {'details': [7, False, {'note': 'ok'}]})

    def test_empty_containers(self):
        self.assertEqual(analysis.otel_value({'arrayValue': {}}, 'a'), [])
        self.assertEqual(analysis.otel_value({'kvlistValue': {}}, 'b'), {})

    def test_invalid_nested_value_rejected(self):
        with self.assertRaises(AssertionError):
            analysis.otel_value({'arrayValue': {'values': [{'unknownValue': 1}]}}, 'a')

    def test_nested_duplicate_key_rejected(self):
        value = {'kvlistValue': {'values': [attr('x', {'intValue': '1'}), attr('x', {'intValue': '2'})]}}
        with self.assertRaises(AssertionError):
            analysis.otel_value(value, 'map')

    def test_multiple_value_types_rejected(self):
        with self.assertRaises(AssertionError):
            analysis.otel_value({'intValue': '1', 'stringValue': '1'}, 'a')

    def test_legacy_status_is_observed_not_invented(self):
        response = v3.sample_response()
        for item in root(response)['attributes']:
            if item['key'] == 'http.response.status_code':
                item['key'] = 'http.status_code'
        self.assertEqual(analysis.inspect_trace(decode(response), v3.ROW, 'baseline')['span_count'], 6)

    def test_conflicting_status_rejected(self):
        response = v3.sample_response()
        root(response)['attributes'].append(attr('http.status_code', {'intValue': '503'}))
        with self.assertRaises(AssertionError):
            analysis.inspect_trace(decode(response), v3.ROW, 'baseline')

    def test_warning_does_not_hide_missing_status(self):
        response = v3.sample_response(missing_root_status=True)
        root(response)['attributes'].append(attr('@jaeger@warnings', {'arrayValue': {}}))
        with self.assertRaises(KeyError):
            analysis.inspect_trace(decode(response), v3.ROW, 'baseline')

    def test_missing_attempt_status_fails_closed(self):
        response = v3.sample_response()
        for group in response['result']['resourceSpans']:
            for span in group['scopeSpans'][0]['spans']:
                if span['name'] == 'call.payment':
                    span['attributes'] = []
        with self.assertRaises(KeyError):
            analysis.inspect_trace(decode(response), v3.ROW, 'baseline')

    def test_warning_does_not_hide_broken_parent(self):
        response = v3.sample_response()
        root(response)['attributes'].append(attr('@jaeger@warnings', {'arrayValue': {}}))
        response['result']['resourceSpans'][-1]['scopeSpans'][0]['spans'][0]['parentSpanId'] = 'f'*16
        with self.assertRaises(AssertionError):
            analysis.inspect_trace(decode(response), v3.ROW, 'baseline')

    def test_actual_failed_response_is_saved(self):
        import json
        response = v3.sample_response(missing_root_status=True)
        with tempfile.TemporaryDirectory() as tmp:
            with patch.object(analysis, 'REPORTS', Path(tmp), create=True), \
                 patch.object(analysis, 'get', return_value=response), \
                 patch.object(analysis, 'eventually', side_effect=lambda fn: fn()):
                with self.assertRaises(KeyError):
                    analysis.fetch_trace(v3.ROW, 'baseline')
            saved = json.loads((Path(tmp)/'trace-debug'/(v3.TID+'.json')).read_text())
            self.assertEqual(saved['response'], response)
            self.assertEqual(saved['request_id'], v3.ROW['id'])


if __name__ == '__main__':
    unittest.main()
