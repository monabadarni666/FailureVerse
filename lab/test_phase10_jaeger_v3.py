"""Regression tests for the Jaeger 2.23 OTLP/HTTP v3 read contract."""
import importlib.util
import unittest
from pathlib import Path
from unittest.mock import patch

SPEC = importlib.util.spec_from_file_location(
    "failureverse_phase10_analysis_v3",
    Path(__file__).resolve().parents[1] / "scripts" / "phase10-analyze.py",
)
analysis = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(analysis)

TID = "a" * 32


def sample_response(status=200, missing_root_status=False):
    # Six spans in one actual request; never substitute a missing status.
    ids = ["1" * 16, "2" * 16, "3" * 16, "4" * 16, "5" * 16, "6" * 16]
    specifications = [
        ("runner", "request", None),
        ("gateway", "GET /work", 0),
        ("gateway", "call.order", 1),
        ("order", "GET /work", 2),
        ("order", "call.payment", 3),
        ("payment", "GET /work", 4),
    ]
    resource_spans = {}
    for index, (service, operation, parent_index) in enumerate(specifications):
        attrs = {}
        if service == "runner":
            attrs = {"lab.case": "baseline", "lab.request_id": "7"}
        if not (index == 0 and missing_root_status):
            attrs["http.response.status_code"] = status if index == 0 else 200
        span = {
            "traceId": TID,
            "spanId": ids[index],
            "name": operation,
            "startTimeUnixNano": str(1000000000 + index * 100000),
            "endTimeUnixNano": str(1001000000 + index * 100000),
            "attributes": [
                {"key": key, "value": {"intValue": str(value)} if isinstance(value, int)
                 else {"stringValue": value}}
                for key, value in attrs.items()
            ],
        }
        if parent_index is not None:
            span["parentSpanId"] = ids[parent_index]
        resource_spans.setdefault(service, []).append(span)
    return {"result": {"resourceSpans": [
        {"resource": {"attributes": [{"key": "service.name",
            "value": {"stringValue": service}}]},
         "scopeSpans": [{"scope": {"name": "failureverse.lab"}, "spans": spans}]}
        for service, spans in resource_spans.items()
    ]}}


ROW = {"trace_id": TID, "id": 7, "status": 200,
       "success": True, "payment_attempts": 1, "latency_ms": 42.0}


class JaegerV3ContractTests(unittest.TestCase):
    def test_v3_otel_result_validates_entire_trace(self):
        normalized = analysis.normalize_v3_trace(sample_response()["result"])
        verified = analysis.inspect_trace(normalized, ROW, "baseline")
        self.assertEqual(verified["span_count"], 6)
        self.assertEqual(verified["services"], ["gateway", "order", "payment"])
        self.assertEqual(verified["payment_attempts"], 1)

    def test_fetch_calls_documented_v3_endpoint(self):
        with patch.object(analysis, "get", return_value=sample_response()) as query:
            raw, verified = analysis.fetch_trace(ROW, "baseline")
        query.assert_called_once_with(
            "http://127.0.0.1:16686/api/v3/traces/" + TID
        )
        self.assertEqual(len(raw["spans"]), 6)
        self.assertEqual(verified["request_id"], 7)

    def test_status_mismatch_fails_closed(self):
        normalized = analysis.normalize_v3_trace(sample_response(status=503)["result"])
        with self.assertRaises(AssertionError):
            analysis.inspect_trace(normalized, ROW, "baseline")

    def test_missing_http_status_is_not_fabricated(self):
        normalized = analysis.normalize_v3_trace(
            sample_response(missing_root_status=True)["result"]
        )
        with self.assertRaises(KeyError):
            analysis.inspect_trace(normalized, ROW, "baseline")

    def test_broken_parent_fails(self):
        response = sample_response()
        payment = response["result"]["resourceSpans"][-1]["scopeSpans"][0]["spans"][0]
        payment["parentSpanId"] = "f" * 16
        normalized = analysis.normalize_v3_trace(response["result"])
        with self.assertRaises(AssertionError):
            analysis.inspect_trace(normalized, ROW, "baseline")

    def test_duplicate_span_fails(self):
        response = sample_response()
        duplicate = response["result"]["resourceSpans"][0]["scopeSpans"][0]["spans"][0]
        response["result"]["resourceSpans"][0]["scopeSpans"][0]["spans"].append(
            dict(duplicate)
        )
        normalized = analysis.normalize_v3_trace(response["result"])
        with self.assertRaises(AssertionError):
            analysis.inspect_trace(normalized, ROW, "baseline")

    def test_missing_service_name_fails(self):
        response = sample_response()
        response["result"]["resourceSpans"][0]["resource"]["attributes"] = []
        with self.assertRaises(AssertionError):
            analysis.normalize_v3_trace(response["result"])

    def test_otel_typed_values(self):
        value = analysis.otel_attributes([
            {"key": "one", "value": {"intValue": "200"}},
            {"key": "two", "value": {"boolValue": False}},
            {"key": "three", "value": {"doubleValue": 1.5}},
        ])
        self.assertEqual(value, {"one": 200, "two": False, "three": 1.5})


if __name__ == "__main__":
    unittest.main()
