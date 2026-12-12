package system

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/monabadarni666/FailureVerse/backend/internal/simulation"
)

func run(t *testing.T, c []ServiceConfig, w Workload, horizon simulation.Time) Result {
	t.Helper()
	r, err := Simulate(c, w, 42, horizon, 10000)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func roots(r Result) []*Call {
	var out []*Call
	for _, c := range r.Calls {
		if c.ParentID == "" {
			out = append(out, c)
		}
	}
	return out
}
func TestFIFOAndCapacity(t *testing.T) {
	c := []ServiceConfig{{ID: "a", Capacity: 1, QueueCapacity: 2, ProcessingMS: 10}}
	r := run(t, c, Workload{EntryService: "a", Count: 4}, 40)
	if r.SuccessfulRequests != 3 || r.FailedRequests != 1 || r.IncompleteRequests != 0 {
		t.Fatalf("incorrect counts: %+v", r)
	}
	x := roots(r)
	for i := 0; i < 3; i++ {
		if x[i].StartMS == nil || *x[i].StartMS != simulation.Time(i*10) || x[i].EndMS == nil || *x[i].EndMS != simulation.Time((i+1)*10) {
			t.Fatalf("FIFO incorrect: %+v", x[i])
		}
	}
	if x[3].Status != Failed || x[3].FailureReason != "QUEUE_FULL" || x[3].StartMS != nil {
		t.Fatalf("unexpected rejected call: %+v", x[3])
	}
	if s := r.Services[0]; s.PeakActive != 1 || s.PeakQueue != 2 || s.Rejected != 1 || s.Active != 0 || s.QueueDepth != 0 {
		t.Fatalf("snapshot=%+v", s)
	}
}
func TestSequentialDependencies(t *testing.T) {
	c := []ServiceConfig{{ID: "a", Capacity: 1, ProcessingMS: 10, Dependencies: []string{"b", "c"}}, {ID: "b", Capacity: 1, ProcessingMS: 20}, {ID: "c", Capacity: 1, ProcessingMS: 30}}
	r := run(t, c, Workload{EntryService: "a", Count: 1}, 100)
	if r.SuccessfulRequests != 1 || len(r.Calls) != 3 {
		t.Fatalf("unexpected result: %+v", r)
	}
	if *r.Calls[0].EndMS != 60 || r.Calls[1].ArrivalMS != 10 || r.Calls[2].ArrivalMS != 30 {
		t.Fatal("incorrect dependency timeline")
	}
	for _, call := range r.Calls {
		if call.RequestID != "req-1" {
			t.Fatal("logical request ID lost")
		}
	}
	for _, ev := range r.Events {
		if ev.CallID == "" || ev.RequestID != "req-1" {
			t.Fatal("event identity lost")
		}
	}
}
func TestDependencyFailurePropagation(t *testing.T) {
	c := []ServiceConfig{{ID: "a", Capacity: 2, ProcessingMS: 1, Dependencies: []string{"b", "c"}}, {ID: "b", Capacity: 1, ProcessingMS: 10}, {ID: "c", Capacity: 1, ProcessingMS: 1}}
	r := run(t, c, Workload{EntryService: "a", Count: 2}, 30)
	x := roots(r)
	if r.SuccessfulRequests != 1 || r.FailedRequests != 1 || x[1].FailureReason != "DEPENDENCY_FAILED: b" {
		t.Fatal("dependency failure not propagated")
	}
	for _, call := range r.Calls {
		if call.RequestID == "req-2" && call.ServiceID == "c" {
			t.Fatal("continued after failed required dependency")
		}
	}
	if r.Services[0].Active != 0 || r.Services[1].Active != 0 {
		t.Fatal("slot leak")
	}
}
func TestWaitingHoldsCapacity(t *testing.T) {
	c := []ServiceConfig{{ID: "a", Capacity: 1, QueueCapacity: 1, ProcessingMS: 1, Dependencies: []string{"b"}}, {ID: "b", Capacity: 1, ProcessingMS: 100}}
	r := run(t, c, Workload{EntryService: "a", Count: 2, IntervalMS: 2}, 20)
	x := roots(r)
	if x[0].Status != Waiting || x[1].Status != Queued || r.IncompleteRequests != 2 || r.Services[0].Active != 1 || r.Services[0].QueueDepth != 1 {
		t.Fatal("waiting did not retain capacity or incorrect horizon")
	}
}
func TestSharedDependencyDistinctCalls(t *testing.T) {
	c := []ServiceConfig{{ID: "a", Capacity: 1, ProcessingMS: 1, Dependencies: []string{"b", "c"}}, {ID: "b", Capacity: 1, ProcessingMS: 1, Dependencies: []string{"d"}}, {ID: "c", Capacity: 1, ProcessingMS: 1, Dependencies: []string{"d"}}, {ID: "d", Capacity: 1, ProcessingMS: 1}}
	r := run(t, c, Workload{EntryService: "a", Count: 1}, 20)
	ids := map[string]bool{}
	for _, call := range r.Calls {
		if call.ServiceID == "d" {
			ids[call.ID] = true
		}
	}
	if len(ids) != 2 || r.SuccessfulRequests != 1 || len(r.Calls) != 5 {
		t.Fatal("shared dependency calls were conflated")
	}
}
func TestTrafficAndHorizon(t *testing.T) {
	r := run(t, []ServiceConfig{{ID: "a", Capacity: 1, ProcessingMS: 5}}, Workload{EntryService: "a", Count: 3, StartMS: 10, IntervalMS: 10}, 15)
	x := roots(r)
	if r.SuccessfulRequests != 1 || r.IncompleteRequests != 2 || r.PendingEvents != 2 || x[1].ArrivalMS != 20 || x[2].ArrivalMS != 30 || x[1].Status != Scheduled {
		t.Fatal("incorrect traffic or horizon")
	}
}
func TestSeedReplay(t *testing.T) {
	c := []ServiceConfig{{ID: "a", Capacity: 2, QueueCapacity: 20, ProcessingMS: 10, JitterMS: 100}}
	w := Workload{EntryService: "a", Count: 10, IntervalMS: 2}
	a := run(t, c, w, 1000)
	b := run(t, c, w, 1000)
	other, err := Simulate(c, w, 43, 1000, 10000)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) || reflect.DeepEqual(a.Events, other.Events) {
		t.Fatal("incorrect seeded replay")
	}
}
func TestValidation(t *testing.T) {
	valid := ServiceConfig{ID: "a", Capacity: 1, ProcessingMS: 1}
	cases := []struct {
		name string
		c    []ServiceConfig
		w    Workload
		want string
	}{
		{"cycle", []ServiceConfig{{ID: "a", Capacity: 1, ProcessingMS: 1, Dependencies: []string{"a"}}}, Workload{EntryService: "a", Count: 1}, "cycle"},
		{"unknown dependency", []ServiceConfig{{ID: "a", Capacity: 1, ProcessingMS: 1, Dependencies: []string{"b"}}}, Workload{EntryService: "a", Count: 1}, "unknown dependency"},
		{"duplicate service", []ServiceConfig{valid, valid}, Workload{EntryService: "a", Count: 1}, "duplicate service"},
		{"capacity", []ServiceConfig{{ID: "a", ProcessingMS: 1}}, Workload{EntryService: "a", Count: 1}, "invalid service"},
		{"entry", []ServiceConfig{valid}, Workload{EntryService: "b", Count: 1}, "unknown entry"},
		{"workload", []ServiceConfig{valid}, Workload{EntryService: "a", Count: 0}, "invalid workload"},
		{"arrival overflow", []ServiceConfig{valid}, Workload{EntryService: "a", Count: 2, StartMS: 1, IntervalMS: 1<<63 - 1}, "overflow"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Simulate(tc.c, tc.w, 1, 100, 1000)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err=%v want %s", err, tc.want)
			}
		})
	}
}
func TestEventBudget(t *testing.T) {
	_, err := Simulate([]ServiceConfig{{ID: "a", Capacity: 1, ProcessingMS: 1}}, Workload{EntryService: "a", Count: 1}, 1, 100, 1)
	if !errors.Is(err, simulation.ErrEventLimit) {
		t.Fatalf("unexpected error: %v", err)
	}
}
