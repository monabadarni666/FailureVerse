package metrics

import (
	"github.com/monabadarni666/FailureVerse/backend/internal/system"
	"testing"
)

func TestResilienceMetricsSeparateAttempts(t *testing.T) {
	c := []system.ServiceConfig{{ID: "a", Capacity: 1, ProcessingMS: 1, Dependencies: []string{"b"}, Retry: &system.RetryPolicy{MaxAttempts: 3, BaseDelayMS: 10, MaxDelayMS: 20}}, {ID: "b", Capacity: 1, ProcessingMS: 1}}
	s := system.Scenario{Workload: system.Workload{EntryService: "a", Count: 1}, Faults: []system.Fault{{ServiceID: "b", Kind: system.Outage, DurationMS: 5}}}
	r, err := system.SimulateScenario(c, s, 42, 100, 1000)
	if err != nil {
		t.Fatal(err)
	}
	m, err := Build(c, r)
	if err != nil {
		t.Fatal(err)
	}
	if m.Business.Arrived != 1 || m.Business.Successful != 1 || m.Services[1].Calls.Arrived != 2 || m.Services[1].Calls.Failed != 1 || m.RetryAttempts != 1 {
		t.Fatalf("double counting or missing retry: %+v", m)
	}
}
func TestResilienceMetricsPolicyCounters(t *testing.T) {
	c := []system.ServiceConfig{{ID: "a", Capacity: 5, ProcessingMS: 1, RateLimit: &system.RateLimitPolicy{MaxCalls: 1, WindowMS: 10}, Circuit: &system.CircuitPolicy{FailureThreshold: 1, OpenMS: 100}}}
	s := system.Scenario{Workload: system.Workload{EntryService: "a", Count: 3, IntervalMS: 5}, Faults: []system.Fault{{ServiceID: "a", Kind: system.Outage, DurationMS: 3}}}
	r, err := system.SimulateScenario(c, s, 42, 100, 1000)
	if err != nil {
		t.Fatal(err)
	}
	m, err := Build(c, r)
	if err != nil {
		t.Fatal(err)
	}
	x := m.Services[0]
	if x.RateRejected != 1 || x.CircuitRejected != 1 || x.CircuitState != "OPEN" || len(x.CircuitTransitions) != 1 {
		t.Fatalf("missing counters %+v", x)
	}
	x.CircuitTransitions[0].State = "changed"
	if r.Services[0].CircuitTransitions[0].State != "OPEN" {
		t.Fatal("report mutated result")
	}
}
