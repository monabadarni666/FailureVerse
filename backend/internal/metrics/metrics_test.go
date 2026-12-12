package metrics

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/monabadarni666/FailureVerse/backend/internal/simulation"
	"github.com/monabadarni666/FailureVerse/backend/internal/system"
)

func closeTo(t *testing.T, got *float64, want float64) {
	t.Helper()
	if got == nil || math.Abs(*got-want) > 1e-9 {
		t.Fatalf("got %v, want %v", got, want)
	}
}
func timeIs(t *testing.T, got *simulation.Time, want simulation.Time) {
	t.Helper()
	if got == nil || *got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}
func run(t *testing.T, c []system.ServiceConfig, s system.Scenario, h simulation.Time) Report {
	t.Helper()
	r, err := system.SimulateScenario(c, s, 42, h, 10000)
	if err != nil {
		t.Fatal(err)
	}
	m, err := Build(c, r)
	if err != nil {
		t.Fatal(err)
	}
	return m
}
func basic() []system.ServiceConfig {
	return []system.ServiceConfig{{ID: "a", Capacity: 1, QueueCapacity: 1, ProcessingMS: 10}}
}
func load(n int, interval simulation.Time) system.Scenario {
	return system.Scenario{Workload: system.Workload{EntryService: "a", Count: n, IntervalMS: interval}}
}

func TestNearestRank(t *testing.T) {
	d := distribution([]simulation.Time{50, 10, 40, 30, 20})
	closeTo(t, d.MeanMS, 30)
	timeIs(t, d.P50MS, 30)
	timeIs(t, d.P95MS, 50)
	timeIs(t, d.P99MS, 50)
	d = distribution(nil)
	if d.Samples != 0 || d.MeanMS != nil || d.P99MS != nil {
		t.Fatal(d)
	}
}
func TestQueueAndUtilization(t *testing.T) {
	m := run(t, basic(), load(3, 0), 40)
	o := m.Business
	s := m.Services[0]
	if o.Arrived != 3 || o.Successful != 2 || o.Failed != 1 || s.QueueRejected != 1 || s.PeakQueue != 1 || s.PeakActive != 1 {
		t.Fatalf("%+v %+v", o, s)
	}
	closeTo(t, o.SuccessRate, 2.0/3)
	closeTo(t, o.ErrorRate, 1.0/3)
	closeTo(t, o.ThroughputRPS, 50)
	closeTo(t, o.SuccessfulLatency.MeanMS, 15)
	timeIs(t, o.SuccessfulLatency.P95MS, 20)
	closeTo(t, s.QueueWait.MeanMS, 5)
	closeTo(t, s.Utilization, .5)
	closeTo(t, s.AverageQueueDepth, .25)
	if s.BusySlotMS != 20 || s.QueueAreaMS != 10 || o.FailureReasons["QUEUE_FULL"] != 1 {
		t.Fatal(s)
	}
}
func TestHorizonCensoring(t *testing.T) {
	m := run(t, basic(), load(4, 5), 6)
	o := m.Business
	s := m.Services[0]
	if o.Arrived != 2 || o.Incomplete != 2 || o.NotArrived != 2 || o.SuccessRate != nil || o.ErrorRate != nil || o.SuccessfulLatency.MeanMS != nil {
		t.Fatal(o)
	}
	closeTo(t, s.Utilization, 1)
	closeTo(t, s.AverageQueueDepth, 1.0/6)
	closeTo(t, o.ThroughputRPS, 0)
	closeTo(t, o.CompletionRate, 0)
	closeTo(t, o.SuccessOfArrivedRate, 0)
}
func TestTimeoutAndQueuedCancellation(t *testing.T) {
	c := basic()
	c[0].TimeoutMS = 5
	m := run(t, c, load(2, 0), 20)
	o := m.Business
	s := m.Services[0]
	if o.TimedOut != 2 || o.Successful != 0 || o.Failed != 0 || o.FailureReasons["TIMEOUT"] != 2 {
		t.Fatal(o)
	}
	if o.Unsuccessful != 2 {
		t.Fatal(o)
	}
	closeTo(t, o.TimeoutRate, 1)
	closeTo(t, o.ErrorRate, 1)
	closeTo(t, s.Utilization, .25)
	closeTo(t, s.AverageQueueDepth, .25)
	timeIs(t, o.TerminalLatency.P50MS, 5)
}
func TestRootVsServiceCalls(t *testing.T) {
	c := []system.ServiceConfig{{ID: "a", Capacity: 1, ProcessingMS: 2, Dependencies: []string{"b"}}, {ID: "b", Capacity: 1, ProcessingMS: 3}}
	m := run(t, c, load(1, 0), 10)
	if m.Business.Arrived != 1 || m.Business.Successful != 1 || m.Services[0].Calls.Successful != 1 || m.Services[1].Calls.Successful != 1 {
		t.Fatal(m)
	}
	timeIs(t, m.Business.SuccessfulLatency.P50MS, 5)
	closeTo(t, m.Services[0].Utilization, .5)
	closeTo(t, m.Services[1].Utilization, .3)
	c[0].TimeoutMS = 3
	m = run(t, c, load(1, 0), 10)
	if m.Business.TimedOut != 1 || m.Services[1].Calls.Cancelled != 1 {
		t.Fatal(m)
	}
}
func TestRecovery(t *testing.T) {
	s := load(5, 10)
	s.Faults = []system.Fault{{ServiceID: "a", Kind: system.Outage, StartMS: 5, DurationMS: 15}}
	m := run(t, basic(), s, 60)
	a := m.Services[0]
	r := a.Recovery[0]
	if a.DowntimeMS != 15 || len(a.Recovery) != 1 {
		t.Fatal(a)
	}
	closeTo(t, a.Availability, .75)
	timeIs(t, r.RestoredMS, 20)
	timeIs(t, r.FirstSuccessMS, 30)
	timeIs(t, r.RestoreToSuccessMS, 10)
	timeIs(t, r.OutageToSuccessMS, 25)
	m = run(t, basic(), s, 12)
	a = m.Services[0]
	if a.DowntimeMS != 7 || a.Recovery[0].RestoredMS != nil || a.Recovery[0].FirstSuccessMS != nil {
		t.Fatal(a)
	}
	m = run(t, basic(), s, 20)
	if m.Services[0].Recovery[0].FirstSuccessMS != nil {
		t.Fatal(m)
	}
}
func TestZeroHorizon(t *testing.T) {
	m := run(t, basic(), load(1, 0), 0)
	if m.Business.ThroughputRPS != nil || m.Services[0].Utilization != nil || m.Services[0].Availability != nil {
		t.Fatal(m)
	}
}
func TestReplayAndNoMutation(t *testing.T) {
	c := basic()
	s := load(4, 4)
	r, e := system.SimulateScenario(c, s, 42, 50, 1000)
	if e != nil {
		t.Fatal(e)
	}
	before, _ := json.Marshal(r)
	a, e := Build(c, r)
	if e != nil {
		t.Fatal(e)
	}
	b, e := Build(c, r)
	if e != nil {
		t.Fatal(e)
	}
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	after, _ := json.Marshal(r)
	if string(x) != string(y) || string(before) != string(after) {
		t.Fatal("non-determinism or mutation")
	}
}
func TestInvalidInputs(t *testing.T) {
	if _, e := Build(basic(), system.Result{FinalTimeMS: -1}); e == nil {
		t.Fatal("negative horizon accepted")
	}
	if _, e := Build(basic(), system.Result{}); e == nil {
		t.Fatal("missing snapshot accepted")
	}
}
func TestCancelledBeforeArrival(t *testing.T) {
	// A parent times out exactly as its child would arrive: that child can be
	// created and cancelled before its arrival is dispatched. It is not traffic.
	c := []system.ServiceConfig{{ID: "a", Capacity: 1, ProcessingMS: 2, TimeoutMS: 3, Dependencies: []string{"b"}}, {ID: "b", Capacity: 1, ProcessingMS: 10}}
	r, e := system.SimulateScenario(c, load(1, 0), 42, 20, 1000)
	if e != nil {
		t.Fatal(e)
	}
	// Explicit trusted-result fixture represents a pre-arrival cancellation.
	for i, ev := range r.Events {
		if ev.CallID == "call-2" && ev.Type == simulation.RequestArrived {
			r.Events = append(r.Events[:i], r.Events[i+1:]...)
			break
		}
	}
	r.Calls[1].StartMS = nil
	m, e := Build(c, r)
	if e != nil {
		t.Fatal(e)
	}
	if m.Services[1].Calls.NotArrived != 1 || m.Services[1].Calls.Arrived != 0 {
		t.Fatal(m)
	}
}
