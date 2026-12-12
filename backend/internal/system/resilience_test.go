package system

import (
	"reflect"
	"testing"

	"github.com/monabadarni666/FailureVerse/backend/internal/simulation"
)

func retryConfig() []ServiceConfig {
	return []ServiceConfig{{ID: "a", Capacity: 2, QueueCapacity: 2, ProcessingMS: 1, Dependencies: []string{"b"}, Retry: &RetryPolicy{MaxAttempts: 4, BaseDelayMS: 10, MaxDelayMS: 20}}, {ID: "b", Capacity: 2, ProcessingMS: 2}}
}
func TestRetryRecoversAfterOutage(t *testing.T) {
	c := retryConfig()
	s := Scenario{Workload: Workload{EntryService: "a", Count: 1}, Faults: []Fault{{ServiceID: "b", Kind: Outage, StartMS: 0, DurationMS: 25}}}
	r := runScenario(t, c, s, 100)
	assertDrained(t, r)
	if r.SuccessfulRequests != 1 || len(r.Calls) != 4 || *r.Calls[0].EndMS != 33 {
		t.Fatalf("unexpected result %+v", r)
	}
	for i, want := range []simulation.Time{1, 11, 31} {
		if r.Calls[i+1].Attempt != i+1 || r.Calls[i+1].ArrivalMS != want || r.Calls[i+1].ParentID != r.Calls[0].ID {
			t.Fatal("incorrect attempt identity or backoff")
		}
	}
}
func TestRetryCapAndExhaustion(t *testing.T) {
	c := retryConfig()
	c[0].Retry.MaxDelayMS = 15
	s := Scenario{Workload: Workload{EntryService: "a", Count: 1}, Faults: []Fault{{ServiceID: "b", Kind: Outage, DurationMS: 90}}}
	r := runScenario(t, c, s, 100)
	assertDrained(t, r)
	if r.FailedRequests != 1 || len(r.Calls) != 5 {
		t.Fatal("retry budget exceeded")
	}
	for i, want := range []simulation.Time{1, 11, 26, 41} {
		if r.Calls[i+1].ArrivalMS != want {
			t.Fatal("incorrect capped delay")
		}
	}
}
func TestParentDeadlineCancelsBackoff(t *testing.T) {
	c := retryConfig()
	c[0].TimeoutMS = 5
	s := Scenario{Workload: Workload{EntryService: "a", Count: 1}, Faults: []Fault{{ServiceID: "b", Kind: Outage, DurationMS: 20}}}
	r := runScenario(t, c, s, 100)
	assertDrained(t, r)
	if r.Calls[0].Status != TimedOut || len(r.Calls) != 2 {
		t.Fatal("retry executed after parent deadline")
	}
	for _, e := range r.Events {
		if e.Type == simulation.DependencyRetryReady {
			t.Fatal("cancelled retry dispatched")
		}
	}
}
func TestRetryJitterReplay(t *testing.T) {
	c := retryConfig()
	c[0].Retry.JitterMS = 5
	s := Scenario{Workload: Workload{EntryService: "a", Count: 1}, Faults: []Fault{{ServiceID: "b", Kind: Outage, DurationMS: 90}}}
	r := runScenario(t, c, s, 100)
	assertDrained(t, r)
	if !reflect.DeepEqual(r, runScenario(t, c, s, 100)) {
		t.Fatal("nondeterministic jitter")
	}
	if delay := r.Calls[2].ArrivalMS - r.Calls[1].ArrivalMS; delay < 10 || delay > 15 {
		t.Fatal("jitter out of bounds")
	}
	if delay := r.Calls[3].ArrivalMS - r.Calls[2].ArrivalMS; delay != 20 {
		t.Fatal("jitter exceeded capped delay")
	}
}
func TestCircuitOpenHalfOpenRecovery(t *testing.T) {
	c := []ServiceConfig{{ID: "b", Capacity: 2, ProcessingMS: 2, Circuit: &CircuitPolicy{FailureThreshold: 1, OpenMS: 10}}}
	s := Scenario{Workload: Workload{EntryService: "b", Count: 7, IntervalMS: 5}, Faults: []Fault{{ServiceID: "b", Kind: Outage, DurationMS: 8}}}
	r := runScenario(t, c, s, 100)
	assertDrained(t, r)
	got := r.Services[0]
	want := []CircuitTransition{{0, circuitOpen}, {10, circuitHalfOpen}, {12, circuitClosed}}
	if !reflect.DeepEqual(got.CircuitTransitions, want) || got.CircuitRejected != 1 || r.SuccessfulRequests != 5 {
		t.Fatalf("bad circuit %+v", got)
	}
}
func TestHalfOpenSingleProbeAndReopen(t *testing.T) {
	c := []ServiceConfig{{ID: "b", Capacity: 5, ProcessingMS: 5, Circuit: &CircuitPolicy{FailureThreshold: 1, OpenMS: 10}}}
	s := Scenario{Workload: Workload{EntryService: "b", Count: 1}, TrafficSpikes: []Workload{{EntryService: "b", Count: 3, StartMS: 15}, {EntryService: "b", Count: 2, StartMS: 30}}, Faults: []Fault{{ServiceID: "b", Kind: PartialFailure, DurationMS: 25, FailureBPS: 10000}}}
	r := runScenario(t, c, s, 100)
	assertDrained(t, r)
	want := []CircuitTransition{{5, circuitOpen}, {15, circuitHalfOpen}, {20, circuitOpen}, {30, circuitHalfOpen}, {35, circuitClosed}}
	if !reflect.DeepEqual(r.Services[0].CircuitTransitions, want) || r.Services[0].CircuitRejected != 3 || r.SuccessfulRequests != 1 {
		t.Fatalf("bad probe %+v", r.Services[0])
	}
}
func TestCircuitIgnoresOldInFlightSuccess(t *testing.T) {
	// First call starts with injected latency. Second completes early during
	// partial failure and opens the circuit. The old success must not close it.
	c := []ServiceConfig{{ID: "b", Capacity: 2, ProcessingMS: 2, Circuit: &CircuitPolicy{FailureThreshold: 1, OpenMS: 100}}}
	s := Scenario{Workload: Workload{EntryService: "b", Count: 3, IntervalMS: 5}, Faults: []Fault{{ServiceID: "b", Kind: Latency, DurationMS: 4, ExtraLatencyMS: 20}, {ServiceID: "b", Kind: PartialFailure, StartMS: 5, DurationMS: 4, FailureBPS: 10000}}}
	r := runScenario(t, c, s, 150)
	assertDrained(t, r)
	if r.Services[0].CircuitState != circuitOpen || len(r.Services[0].CircuitTransitions) != 1 || r.SuccessfulRequests != 1 {
		t.Fatalf("stale result changed breaker %+v", r.Services[0])
	}
}
func TestFixedWindowRateLimit(t *testing.T) {
	c := []ServiceConfig{{ID: "a", Capacity: 10, ProcessingMS: 1, RateLimit: &RateLimitPolicy{MaxCalls: 2, WindowMS: 10}}}
	r := run(t, c, Workload{EntryService: "a", Count: 6, IntervalMS: 2}, 30)
	assertDrained(t, r)
	if r.SuccessfulRequests != 3 || r.Services[0].RateRejected != 3 || r.Calls[4].FailureReason != "RATE_LIMITED" || r.Calls[5].Status != Completed {
		t.Fatal("incorrect window admission")
	}
}
func replicaConfig() []ServiceConfig {
	return []ServiceConfig{{ID: "a", Capacity: 10, ProcessingMS: 1, Dependencies: []string{"b"}}, {ID: "b", Capacity: 4, ProcessingMS: 2}, {ID: "b2", Capacity: 4, ProcessingMS: 2}}
}
func TestReplicaRoundRobinAndIdentity(t *testing.T) {
	c := replicaConfig()
	s := Scenario{Workload: Workload{EntryService: "a", Count: 4, IntervalMS: 5}, ReplicaGroups: []ReplicaGroup{{Primary: "b", Replicas: []string{"b2"}}}}
	r := runScenario(t, c, s, 50)
	assertDrained(t, r)
	if len(r.Calls) != 8 || r.SuccessfulRequests != 4 {
		t.Fatal("incorrect logical counts")
	}
	for i, want := range []string{"b", "b2", "b", "b2"} {
		call := r.Calls[4+i]
		if call.ServiceID != want || call.LogicalServiceID != "b" {
			t.Fatal("bad route")
		}
	}
}
func TestReplicaOutageFailover(t *testing.T) {
	c := replicaConfig()
	s := Scenario{Workload: Workload{EntryService: "a", Count: 4, IntervalMS: 5}, ReplicaGroups: []ReplicaGroup{{Primary: "b", Replicas: []string{"b2"}}}, Faults: []Fault{{ServiceID: "b", Kind: Outage, DurationMS: 50}}}
	r := runScenario(t, c, s, 60)
	assertDrained(t, r)
	if r.SuccessfulRequests != 4 {
		t.Fatal("known-down instance was not skipped")
	}
	for _, call := range r.Calls[4:] {
		if call.ServiceID != "b2" {
			t.Fatal("routed to outage")
		}
	}
	s.Faults = append(s.Faults, Fault{ServiceID: "b2", Kind: Outage, DurationMS: 50})
	r = runScenario(t, c, s, 60)
	assertDrained(t, r)
	if r.FailedRequests != 4 || len(r.Calls) != 8 {
		t.Fatal("all-down calls not recorded")
	}
}
func TestPolicyValidation(t *testing.T) {
	c := retryConfig()
	w := Workload{EntryService: "a", Count: 1}
	c[0].Retry.MaxAttempts = 11
	if _, err := Simulate(c, w, 42, 100, 1000); err == nil {
		t.Fatal("accepted retry policy")
	}
	c = retryConfig()
	c[0].Circuit = &CircuitPolicy{FailureThreshold: 0, OpenMS: 1}
	if _, err := Simulate(c, w, 42, 100, 1000); err == nil {
		t.Fatal("accepted circuit policy")
	}
	c = retryConfig()
	c[0].RateLimit = &RateLimitPolicy{MaxCalls: 1, WindowMS: 0}
	if _, err := Simulate(c, w, 42, 100, 1000); err == nil {
		t.Fatal("accepted rate policy")
	}
	c = replicaConfig()
	for _, g := range []ReplicaGroup{{Primary: "b", Replicas: []string{"b"}}, {Primary: "b", Replicas: []string{"a"}}, {Primary: "b", Replicas: []string{"unknown"}}, {Primary: "b"}} {
		if _, err := SimulateScenario(c, Scenario{Workload: w, ReplicaGroups: []ReplicaGroup{g}}, 42, 100, 1000); err == nil {
			t.Fatal("accepted invalid replica group")
		}
	}
}

func TestRetryDoesNotRepeatCompletedDependency(t *testing.T) {
	c := retryConfig()
	c[0].Dependencies = []string{"b", "d"}
	c = append(c, ServiceConfig{ID: "d", Capacity: 1, ProcessingMS: 1})
	s := Scenario{Workload: Workload{EntryService: "a", Count: 1}, Faults: []Fault{{ServiceID: "d", Kind: Outage, DurationMS: 5}}}
	r := runScenario(t, c, s, 100)
	assertDrained(t, r)
	if r.SuccessfulRequests != 1 || len(r.Calls) != 4 || r.Calls[1].ServiceID != "b" || r.Calls[1].Attempt != 1 || r.Calls[2].ServiceID != "d" || r.Calls[2].Attempt != 1 || r.Calls[3].ServiceID != "d" || r.Calls[3].Attempt != 2 {
		t.Fatal("completed dependency was repeated or attempt counter was not reset")
	}
}

func TestRetryDoesNotBypassAdmissionControls(t *testing.T) {
	c := retryConfig()
	c[1].RateLimit = &RateLimitPolicy{MaxCalls: 1, WindowMS: 100}
	r := run(t, c, Workload{EntryService: "a", Count: 2, IntervalMS: 1}, 100)
	assertDrained(t, r)
	if r.SuccessfulRequests != 1 || r.FailedRequests != 1 || len(r.Calls) != 4 || r.Services[1].RateRejected != 1 {
		t.Fatal("unexpected retry of rate-limited call")
	}
	c = retryConfig()
	c[1].Circuit = &CircuitPolicy{FailureThreshold: 1, OpenMS: 100}
	s := Scenario{Workload: Workload{EntryService: "a", Count: 1}, Faults: []Fault{{ServiceID: "b", Kind: Outage, DurationMS: 20}}}
	r = runScenario(t, c, s, 150)
	assertDrained(t, r)
	if r.FailedRequests != 1 || len(r.Calls) != 3 || r.Calls[2].FailureReason != "CIRCUIT_OPEN" {
		t.Fatal("unexpected retry of circuit-rejected call")
	}
}
