globalThis.FV_EVIDENCE = {
  "source": "Local experiment run, 2026-12-14; archived aggregate evidence",
  "cases": [
    {"id":"baseline","name":"Baseline","status":"Healthy","tone":"green","requests":24,"successful":24,"p95_ms":47.562,"spans":144,"finding":"The baseline completed all 24 requests successfully."},
    {"id":"outage","name":"Outage","status":"Degraded","tone":"red","requests":24,"successful":14,"p95_ms":43.563,"spans":134,"finding":"A payment outage caused 10 of 24 requests to fail. P95 includes successful requests only."},
    {"id":"latency","name":"Latency","status":"Delayed","tone":"yellow","requests":24,"successful":24,"p95_ms":170.583,"spans":144,"finding":"All requests succeeded, but successful-request P95 rose from 47.562 ms to 170.583 ms."},
    {"id":"outage_retry","name":"Outage + retry","status":"Degraded","tone":"blue","requests":24,"successful":15,"p95_ms":203.48,"spans":155,"finding":"Bounded retries recovered one additional request compared with this outage case, but P95 rose to 203.480 ms and nine requests still failed."}
  ],
  "trace_count":96,
  "span_count":577,
  "scrape_targets":3,
  "grafana_panels":6,
  "replica_example":{"seed":42,"baseline_successful":9,"variant_successful":12,"requests":12}
};
