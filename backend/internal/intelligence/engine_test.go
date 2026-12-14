package intelligence

import (
	"encoding/json"
	"reflect"
	"testing"
)

const fixture = `{"engine_version":"phase-7","services":[{"id":"gateway","capacity":4,"queue_capacity":4,"processing_ms":10,"dependencies":["payment"]},{"id":"payment","capacity":2,"queue_capacity":1,"processing_ms":10,"timeout_ms":30,"dependencies":[]}],"scenario":{"project_id":1,"name":"test","horizon_ms":900,"max_events":500,"configuration":{"workload":{"entry_service":"gateway","count":20,"interval_ms":10},"faults":[{"service_id":"payment","kind":"OUTAGE","start_ms":100,"duration_ms":200}],"traffic_spikes":[],"replica_groups":[]}}}`
const measures = `{"services":[{"id":"gateway","calls":{"arrived":20,"failed":4}},{"id":"payment","calls":{"arrived":20,"failed":4,"timed_out":3},"queue_rejected":3,"peak_queue":1,"slot_utilization":0.9,"outage_rejected":4,"availability":0.8}]}`

func TestFindings(t *testing.T) {
	a, e := Analyze(json.RawMessage(fixture), json.RawMessage(measures), 7, 42)
	if e != nil {
		t.Fatal(e)
	}
	if a.RunID != 7 || len(a.Risks) != 2 {
		t.Fatalf("%+v", a)
	}
	want := map[string]bool{"capacity:payment": true, "queue:payment": true, "rate:payment": true, "timeout:payment": true, "replica:payment": true, "retry:gateway": true, "circuit:gateway": true}
	for _, f := range a.Findings {
		delete(want, f.ID)
		if _, e := Apply(json.RawMessage(fixture), f.Change); e != nil {
			t.Fatalf("%s: %v", f.ID, e)
		}
	}
	if len(want) > 0 {
		t.Fatal(want)
	}
	r := a.Risks[1]
	if !r.Candidate || !reflect.DeepEqual(r.Entries, []string{"gateway"}) {
		t.Fatalf("%+v", r)
	}
	b, e := Analyze(json.RawMessage(fixture), json.RawMessage(measures), 7, 42)
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatal("not deterministic")
	}
}
func TestVariantPreservesControls(t *testing.T) {
	raw := json.RawMessage(fixture)
	out, e := Apply(raw, Change{"capacity", "payment", 4})
	if e != nil {
		t.Fatal(e)
	}
	var a, b map[string]any
	json.Unmarshal(raw, &a)
	json.Unmarshal(out, &b)
	if !reflect.DeepEqual(a["scenario"], b["scenario"]) {
		t.Fatal("scenario changed")
	}
	sv := b["services"].([]any)[1].(map[string]any)
	if sv["capacity"] != float64(4) {
		t.Fatal(sv)
	}
	if string(raw) != fixture {
		t.Fatal("mutated input")
	}
}
func TestReplicaAndRisk(t *testing.T) {
	out, e := Apply(json.RawMessage(fixture), Change{"replica", "payment", 0})
	if e != nil {
		t.Fatal(e)
	}
	s, e := load(out)
	if e != nil || len(s.Services) != 3 || len(s.Scenario.Configuration.Groups) != 1 || s.Scenario.Configuration.Groups[0].Primary != "payment" {
		t.Fatalf("%+v %v", s, e)
	}
	if _, e = Apply(out, Change{"replica", "payment", 0}); e == nil {
		t.Fatal("duplicate group accepted")
	}
}
func TestRejectInvalid(t *testing.T) {
	for _, c := range []Change{{"capacity", "payment", 1001}, {"capacity", "payment", 2}, {"queue", "payment", -1}, {"replica", "gateway", 0}, {"retry", "payment", 0}, {"rate", "payment", 0}, {"outage", "payment", 0}, {"capacity", "unknown", 2}, {"execute", "gateway", 1}} {
		if _, e := Apply(json.RawMessage(fixture), c); e == nil {
			t.Fatalf("accepted %+v", c)
		}
	}
}
func TestOutage(t *testing.T) {
	out, e := Apply(json.RawMessage(fixture), Change{"outage", "gateway", 0})
	if e != nil {
		t.Fatal(e)
	}
	s, e := load(out)
	if e != nil || len(s.Scenario.Configuration.Faults) != 2 {
		t.Fatalf("%+v %v", s, e)
	}
}
func TestMissingMetrics(t *testing.T) {
	if _, e := Analyze(json.RawMessage(fixture), json.RawMessage(`{"services":[]}`), 1, 42); e == nil {
		t.Fatal("missing metrics accepted")
	}
}
func TestLab(t *testing.T) {
	var r LabReport
	raw := `{"schema_version":1,"trace_count":96,"span_count":240,"cases":[{"case":"baseline","requests":24,"spans":60,"p95_payment_call_ms":20,"p95_payment_server_ms":10,"metrics":{"success_rate":1,"p95_success_ms":40}},{"case":"outage","requests":24,"spans":60,"failed_payment_attempts":10,"p95_payment_call_ms":20,"p95_payment_server_ms":10,"metrics":{"success_rate":0.58,"p95_success_ms":40}},{"case":"latency","requests":24,"spans":60,"p95_payment_call_ms":140,"p95_payment_server_ms":10,"metrics":{"success_rate":1,"p95_success_ms":160}},{"case":"outage_retry","requests":24,"spans":60,"extra_attempts":20,"p95_payment_call_ms":20,"p95_payment_server_ms":10,"metrics":{"success_rate":0.625,"p95_success_ms":200}}]}`
	if e := json.Unmarshal([]byte(raw), &r); e != nil {
		t.Fatal(e)
	}
	f, e := AnalyzeLab(r)
	if e != nil || len(f) != 3 {
		t.Fatalf("%v %v", f, e)
	}
	r.TraceCount = 95
	if _, e = AnalyzeLab(r); e == nil {
		t.Fatal("invalid report accepted")
	}
}
