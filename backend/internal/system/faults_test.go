package system

import (
	"github.com/monabadarni666/FailureVerse/backend/internal/simulation"
	"reflect"
	"testing"
)

func runScenario(t *testing.T, c []ServiceConfig, s Scenario, h simulation.Time) Result {
	t.Helper()
	r, err := SimulateScenario(c, s, 42, h, 10000)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func assertDrained(t *testing.T, r Result) {
	t.Helper()
	if r.PendingEvents != 0 || r.IncompleteRequests != 0 {
		t.Fatalf("not drained: pending=%d incomplete=%d", r.PendingEvents, r.IncompleteRequests)
	}
	for _, s := range r.Services {
		if s.Active != 0 || s.QueueDepth != 0 {
			t.Fatalf("leaked resources: %+v", s)
		}
	}
	terminal := map[string]int{}
	for _, e := range r.Events {
		switch e.Type {
		case simulation.RequestCompleted, simulation.RequestFailed, simulation.RequestTimedOut, simulation.RequestCancelled:
			terminal[e.CallID]++
		}
	}
	for _, c := range r.Calls {
		if terminal[c.ID] != 1 {
			t.Fatalf("call %s has %d terminal events", c.ID, terminal[c.ID])
		}
	}
}
func TestOutageRecoveryAndQueue(t *testing.T) {
	c := []ServiceConfig{{ID: "a", Capacity: 1, QueueCapacity: 2, ProcessingMS: 10}}
	s := Scenario{Workload: Workload{EntryService: "a", Count: 6, IntervalMS: 2}, Faults: []Fault{{ServiceID: "a", Kind: Outage, StartMS: 4, DurationMS: 4}}}
	r := runScenario(t, c, s, 40)
	x := roots(r)
	assertDrained(t, r)
	if r.SuccessfulRequests != 2 || r.FailedRequests != 4 || x[0].FailureReason != "SERVICE_OUTAGE" || x[1].FailureReason != "SERVICE_OUTAGE" || x[2].FailureReason != "SERVICE_UNAVAILABLE" || x[3].FailureReason != "SERVICE_UNAVAILABLE" || *x[4].StartMS != 8 || r.Services[0].OutageRejected != 2 || !r.Services[0].Available {
		t.Fatalf("unexpected outage result %+v", r)
	}
}
func TestOutageCancelsDependency(t *testing.T) {
	c := []ServiceConfig{{ID: "a", Capacity: 1, ProcessingMS: 1, Dependencies: []string{"b"}}, {ID: "b", Capacity: 1, ProcessingMS: 20}}
	r := runScenario(t, c, Scenario{Workload: Workload{EntryService: "a", Count: 2, IntervalMS: 10}, Faults: []Fault{{ServiceID: "a", Kind: Outage, StartMS: 3, DurationMS: 4}}}, 50)
	assertDrained(t, r)
	if roots(r)[0].FailureReason != "SERVICE_OUTAGE" || r.Calls[2].Status != Cancelled || *r.Calls[2].EndMS != 3 || r.SuccessfulRequests != 1 {
		t.Fatalf("unexpected cancellation %+v", r)
	}
	for _, e := range r.Events {
		if e.CallID == r.Calls[2].ID && e.Type == simulation.ServiceProcessingCompleted {
			t.Fatal("cancelled work completed")
		}
	}
}
func TestDownstreamOutagePropagates(t *testing.T) {
	c := []ServiceConfig{{ID: "a", Capacity: 1, ProcessingMS: 1, Dependencies: []string{"b", "c"}}, {ID: "b", Capacity: 1, ProcessingMS: 20}, {ID: "c", Capacity: 1, ProcessingMS: 1}}
	r := runScenario(t, c, Scenario{Workload: Workload{EntryService: "a", Count: 1}, Faults: []Fault{{ServiceID: "b", Kind: Outage, StartMS: 5, DurationMS: 5}}}, 40)
	assertDrained(t, r)
	if r.FailedRequests != 1 || roots(r)[0].FailureReason != "DEPENDENCY_FAILED: b" || len(r.Calls) != 2 || *roots(r)[0].EndMS != 5 {
		t.Fatal("outage not propagated")
	}
}
func TestLatencyBoundaries(t *testing.T) {
	c := []ServiceConfig{{ID: "a", Capacity: 3, ProcessingMS: 10}}
	r := runScenario(t, c, Scenario{Workload: Workload{EntryService: "a", Count: 3, IntervalMS: 5}, Faults: []Fault{{ServiceID: "a", Kind: Latency, StartMS: 0, DurationMS: 5, ExtraLatencyMS: 20}}}, 50)
	assertDrained(t, r)
	x := roots(r)
	if *x[0].EndMS != 30 || *x[1].EndMS != 15 || *x[2].EndMS != 20 {
		t.Fatal("latency sampling at processing start incorrect")
	}
}
func TestTimeoutCancelsWaitingAndQueued(t *testing.T) {
	c := []ServiceConfig{{ID: "a", Capacity: 1, QueueCapacity: 1, ProcessingMS: 1, TimeoutMS: 5, Dependencies: []string{"b"}}, {ID: "b", Capacity: 1, ProcessingMS: 20}}
	r := runScenario(t, c, Scenario{Workload: Workload{EntryService: "a", Count: 2}}, 30)
	assertDrained(t, r)
	x := roots(r)
	if r.FailedRequests != 2 || x[0].Status != TimedOut || x[1].Status != TimedOut || x[1].StartMS != nil || r.Calls[2].Status != Cancelled {
		t.Fatal("timeout cancellation incorrect")
	}
}
func TestTimeoutWinsTie(t *testing.T) {
	c := []ServiceConfig{{ID: "a", Capacity: 1, ProcessingMS: 5, TimeoutMS: 5}}
	r := runScenario(t, c, Scenario{Workload: Workload{EntryService: "a", Count: 1}}, 20)
	assertDrained(t, r)
	if roots(r)[0].Status != TimedOut || *roots(r)[0].EndMS != 5 {
		t.Fatal("deadline must win tie")
	}
}
func TestPartialFailureAndReplay(t *testing.T) {
	c := []ServiceConfig{{ID: "a", Capacity: 10, ProcessingMS: 1}}
	s := Scenario{Workload: Workload{EntryService: "a", Count: 20, IntervalMS: 1}, Faults: []Fault{{ServiceID: "a", Kind: PartialFailure, StartMS: 0, DurationMS: 100, FailureBPS: 5000}}}
	r := runScenario(t, c, s, 120)
	assertDrained(t, r)
	if r.FailedRequests == 0 || r.SuccessfulRequests == 0 || !reflect.DeepEqual(r, runScenario(t, c, s, 120)) {
		t.Fatal("probabilistic replay failed")
	}
	s.Faults[0].FailureBPS = 10000
	r = runScenario(t, c, s, 120)
	if r.FailedRequests != 20 {
		t.Fatal("100 percent failure incorrect")
	}
}
func TestTrafficSpike(t *testing.T) {
	c := []ServiceConfig{{ID: "a", Capacity: 1, QueueCapacity: 1, ProcessingMS: 10}}
	s := Scenario{Workload: Workload{EntryService: "a", Count: 1}, TrafficSpikes: []Workload{{EntryService: "a", Count: 4, StartMS: 1}}}
	r := runScenario(t, c, s, 40)
	assertDrained(t, r)
	if r.SuccessfulRequests != 2 || r.FailedRequests != 3 || len(roots(r)) != 5 || r.Services[0].Rejected != 3 {
		t.Fatal("spike did not overload queue")
	}
}
func TestAdjacentFaults(t *testing.T) {
	c := []ServiceConfig{{ID: "a", Capacity: 1, ProcessingMS: 1}}
	s := Scenario{Workload: Workload{EntryService: "a", Count: 3, IntervalMS: 5}, Faults: []Fault{{ServiceID: "a", Kind: Outage, StartMS: 5, DurationMS: 5}, {ServiceID: "a", Kind: Outage, StartMS: 0, DurationMS: 5}}}
	r := runScenario(t, c, s, 30)
	assertDrained(t, r)
	if r.SuccessfulRequests != 1 || r.FailedRequests != 2 {
		t.Fatal("adjacent interval semantics incorrect")
	}
}
func TestFaultValidation(t *testing.T) {
	c := []ServiceConfig{{ID: "a", Capacity: 1, ProcessingMS: 1}}
	w := Workload{EntryService: "a", Count: 1}
	valid := Fault{ServiceID: "a", Kind: Outage, StartMS: 1, DurationMS: 4}
	cases := [][]Fault{{{ServiceID: "x", Kind: Outage, DurationMS: 1}}, {{ServiceID: "a", Kind: Outage, DurationMS: 0}}, {{ServiceID: "a", Kind: "UNKNOWN", DurationMS: 1}}, {{ServiceID: "a", Kind: Latency, DurationMS: 1}}, {{ServiceID: "a", Kind: PartialFailure, DurationMS: 1, FailureBPS: 10001}}, {valid, valid}, {{ServiceID: "a", Kind: Outage, StartMS: 1<<63 - 1, DurationMS: 1}}}
	for i, f := range cases {
		if _, err := SimulateScenario(c, Scenario{Workload: w, Faults: f}, 42, 100, 1000); err == nil {
			t.Fatalf("accepted case %d", i)
		}
	}
	if _, err := SimulateScenario(c, Scenario{Workload: w, Faults: []Fault{valid}}, 42, 100, 2); err == nil {
		t.Fatal("accepted budget overflow")
	}
}
