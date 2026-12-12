// Package metrics derives reproducible measurements from a completed simulation run.
package metrics

import (
	"fmt"
	"math"
	"sort"

	"github.com/monabadarni666/FailureVerse/backend/internal/simulation"
	"github.com/monabadarni666/FailureVerse/backend/internal/system"
)

// Undefined ratios or empty distributions are encoded as JSON null.
type Distribution struct {
	Samples int              `json:"samples"`
	MeanMS  *float64         `json:"mean_ms"`
	P50MS   *simulation.Time `json:"p50_ms"`
	P95MS   *simulation.Time `json:"p95_ms"`
	P99MS   *simulation.Time `json:"p99_ms"`
}

type Outcomes struct {
	Arrived              int            `json:"arrived"`
	Successful           int            `json:"successful"`
	Failed               int            `json:"failed"`
	TimedOut             int            `json:"timed_out"`
	Cancelled            int            `json:"cancelled"`
	Incomplete           int            `json:"incomplete"`
	NotArrived           int            `json:"not_arrived"`
	Unsuccessful         int            `json:"unsuccessful"`
	CompletionRate       *float64       `json:"completion_rate"`
	SuccessOfArrivedRate *float64       `json:"success_of_arrived_rate"`
	SuccessRate          *float64       `json:"success_rate"`
	ErrorRate            *float64       `json:"error_rate"`
	TimeoutRate          *float64       `json:"timeout_rate"`
	ThroughputRPS        *float64       `json:"successful_per_second"`
	SuccessfulLatency    Distribution   `json:"successful_latency"`
	TerminalLatency      Distribution   `json:"terminal_latency"`
	FailureReasons       map[string]int `json:"failure_reasons"`
}

type Recovery struct {
	OutageStartMS         simulation.Time  `json:"outage_start_ms"`
	RestoredMS            *simulation.Time `json:"restored_ms"`
	FirstSuccessfulCallID string           `json:"first_successful_call_id,omitempty"`
	FirstSuccessMS        *simulation.Time `json:"first_success_ms"`
	RestoreToSuccessMS    *simulation.Time `json:"restore_to_success_ms"`
	OutageToSuccessMS     *simulation.Time `json:"outage_to_success_ms"`
}

type Service struct {
	ID                 string                     `json:"id"`
	Capacity           int                        `json:"capacity"`
	Calls              Outcomes                   `json:"calls"`
	QueueWait          Distribution               `json:"queue_wait_started_calls"`
	PeakActive         int                        `json:"peak_active"`
	PeakQueue          int                        `json:"peak_queue"`
	QueueRejected      int                        `json:"queue_rejected"`
	OutageRejected     int                        `json:"outage_rejected"`
	RateRejected       int                        `json:"rate_rejected,omitempty"`
	CircuitRejected    int                        `json:"circuit_rejected,omitempty"`
	CircuitState       string                     `json:"circuit_state,omitempty"`
	CircuitTransitions []system.CircuitTransition `json:"circuit_transitions,omitempty"`
	BusySlotMS         float64                    `json:"busy_slot_ms"`
	QueueAreaMS        float64                    `json:"queue_area_ms"`
	Utilization        *float64                   `json:"slot_utilization"`
	AverageQueueDepth  *float64                   `json:"average_queue_depth"`
	DowntimeMS         simulation.Time            `json:"downtime_ms"`
	Availability       *float64                   `json:"availability"`
	Recovery           []Recovery                 `json:"recovery"`
}

type Report struct {
	SchemaVersion   int                          `json:"schema_version"`
	Seed            int64                        `json:"seed"`
	DurationMS      simulation.Time              `json:"duration_ms"`
	ProcessedEvents int                          `json:"processed_events"`
	PendingEvents   int                          `json:"pending_events"`
	Business        Outcomes                     `json:"business"`
	Services        []Service                    `json:"services"`
	EventCounts     map[simulation.EventType]int `json:"event_counts"`
	RetryAttempts   int                          `json:"retry_attempts,omitempty"`
}

type accumulator struct {
	out               Outcomes
	success, terminal []simulation.Time
}

func newAccumulator() accumulator {
	return accumulator{out: Outcomes{FailureReasons: map[string]int{}}}
}
func (a *accumulator) add(c *system.Call, arrived bool) {
	if !arrived {
		a.out.NotArrived++
		return
	}
	a.out.Arrived++
	switch c.Status {
	case system.Completed:
		a.out.Successful++
		a.success = append(a.success, *c.EndMS-c.ArrivalMS)
	case system.Failed:
		a.out.Failed++
	case system.TimedOut:
		a.out.TimedOut++
	case system.Cancelled:
		a.out.Cancelled++
	default:
		a.out.Incomplete++
		return
	}
	a.terminal = append(a.terminal, *c.EndMS-c.ArrivalMS)
	if c.FailureReason != "" {
		a.out.FailureReasons[c.FailureReason]++
	}
}

func ratio(n, d float64) *float64 {
	if d == 0 {
		return nil
	}
	v := n / d
	return &v
}
func distribution(samples []simulation.Time) Distribution {
	d := Distribution{Samples: len(samples)}
	if len(samples) == 0 {
		return d
	}
	sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
	var sum float64
	for _, s := range samples {
		sum += float64(s)
	}
	d.MeanMS = ratio(sum, float64(len(samples)))
	p := func(percent float64) *simulation.Time {
		v := samples[int(math.Ceil(percent*float64(len(samples))))-1]
		return &v
	}
	d.P50MS = p(.50)
	d.P95MS = p(.95)
	d.P99MS = p(.99)
	return d
}
func (a *accumulator) finish(h simulation.Time) Outcomes {
	o := a.out
	terminal := o.Successful + o.Failed + o.TimedOut + o.Cancelled
	o.Unsuccessful = o.Failed + o.TimedOut + o.Cancelled
	o.CompletionRate = ratio(float64(terminal), float64(o.Arrived))
	o.SuccessOfArrivedRate = ratio(float64(o.Successful), float64(o.Arrived))
	o.SuccessRate = ratio(float64(o.Successful), float64(terminal))
	o.ErrorRate = ratio(float64(o.Failed+o.TimedOut+o.Cancelled), float64(terminal))
	o.TimeoutRate = ratio(float64(o.TimedOut), float64(terminal))
	o.ThroughputRPS = ratio(float64(o.Successful)*1000, float64(h))
	o.SuccessfulLatency = distribution(a.success)
	o.TerminalLatency = distribution(a.terminal)
	return o
}

type serviceAccumulator struct {
	report    Service
	outcomes  accumulator
	waits     []simulation.Time
	successes []*system.Call
}

// Build expects the original service configuration and a successful simulator
// result. It does not mutate the configuration, result or event log.
func Build(config []system.ServiceConfig, r system.Result) (Report, error) {
	h := r.FinalTimeMS
	if h < 0 {
		return Report{}, fmt.Errorf("negative observation horizon")
	}
	out := Report{SchemaVersion: 1, Seed: r.Seed, DurationMS: h, ProcessedEvents: len(r.Events), PendingEvents: r.PendingEvents, Services: []Service{}, EventCounts: map[simulation.EventType]int{}}
	services := map[string]*serviceAccumulator{}
	for _, s := range config {
		if s.ID == "" || s.Capacity <= 0 || services[s.ID] != nil {
			return Report{}, fmt.Errorf("invalid service configuration %q", s.ID)
		}
		services[s.ID] = &serviceAccumulator{report: Service{ID: s.ID, Capacity: s.Capacity, Recovery: []Recovery{}}, outcomes: newAccumulator()}
	}
	snapshots := map[string]bool{}
	for _, s := range r.Services {
		a := services[s.ID]
		if a == nil || snapshots[s.ID] {
			return Report{}, fmt.Errorf("unexpected snapshot %q", s.ID)
		}
		snapshots[s.ID] = true
		a.report.PeakActive = s.PeakActive
		a.report.PeakQueue = s.PeakQueue
		a.report.QueueRejected = s.Rejected
		a.report.OutageRejected = s.OutageRejected
		a.report.RateRejected = s.RateRejected
		a.report.CircuitRejected = s.CircuitRejected
		a.report.CircuitState = s.CircuitState
		a.report.CircuitTransitions = append([]system.CircuitTransition(nil), s.CircuitTransitions...)
	}
	if len(snapshots) != len(services) {
		return Report{}, fmt.Errorf("missing service snapshot")
	}
	arrived := map[string]bool{}
	queued := map[string]bool{}
	var last simulation.Time
	for _, e := range r.Events {
		if e.Time < last || e.Time > h || services[e.ServiceID] == nil {
			return Report{}, fmt.Errorf("invalid event %d", e.ID)
		}
		last = e.Time
		out.EventCounts[e.Type]++
		switch e.Type {
		case simulation.RequestArrived:
			arrived[e.CallID] = true
		case simulation.RequestQueued:
			queued[e.CallID] = true
		case simulation.ServiceFailed:
			a := services[e.ServiceID]
			n := len(a.report.Recovery)
			if n > 0 && a.report.Recovery[n-1].RestoredMS == nil {
				return Report{}, fmt.Errorf("overlapping outage")
			}
			a.report.Recovery = append(a.report.Recovery, Recovery{OutageStartMS: e.Time})
		case simulation.ServiceRecovered:
			a := services[e.ServiceID]
			n := len(a.report.Recovery)
			if n == 0 || a.report.Recovery[n-1].RestoredMS != nil {
				return Report{}, fmt.Errorf("unmatched recovery")
			}
			t := e.Time
			a.report.Recovery[n-1].RestoredMS = &t
		}
	}
	business := newAccumulator()
	seen := map[string]bool{}
	for _, c := range r.Calls {
		if c == nil || c.ID == "" || seen[c.ID] {
			return Report{}, fmt.Errorf("invalid or duplicate call")
		}
		seen[c.ID] = true
		a := services[c.ServiceID]
		if a == nil || c.ArrivalMS < 0 {
			return Report{}, fmt.Errorf("invalid call %q", c.ID)
		}
		isArrived := arrived[c.ID]
		if isArrived && c.ParentID != "" && c.Attempt > 1 {
			out.RetryAttempts++
		}
		end := h
		if c.EndMS != nil {
			end = *c.EndMS
			if end < 0 || end > h {
				return Report{}, fmt.Errorf("invalid end for %s", c.ID)
			}
		}
		switch c.Status {
		case system.Completed, system.Failed, system.TimedOut, system.Cancelled:
			if c.EndMS == nil {
				return Report{}, fmt.Errorf("missing terminal time for %s", c.ID)
			}
		}
		if isArrived && (c.ArrivalMS > h || end < c.ArrivalMS) {
			return Report{}, fmt.Errorf("invalid arrival for %s", c.ID)
		}
		if c.StartMS != nil {
			if !isArrived || *c.StartMS < c.ArrivalMS || *c.StartMS > end {
				return Report{}, fmt.Errorf("invalid start for %s", c.ID)
			}
			a.report.BusySlotMS += float64(end - *c.StartMS)
			a.waits = append(a.waits, *c.StartMS-c.ArrivalMS)
		}
		if queued[c.ID] && isArrived {
			qend := end
			if c.StartMS != nil {
				qend = *c.StartMS
			}
			a.report.QueueAreaMS += float64(qend - c.ArrivalMS)
		}
		a.outcomes.add(c, isArrived)
		if isArrived && c.Status == system.Completed {
			a.successes = append(a.successes, c)
		}
		if c.ParentID == "" {
			business.add(c, isArrived)
		}
	}
	out.Business = business.finish(h)
	for _, cfg := range config {
		a := services[cfg.ID]
		s := &a.report
		s.Calls = a.outcomes.finish(h)
		s.QueueWait = distribution(a.waits)
		s.Utilization = ratio(s.BusySlotMS, float64(h)*float64(s.Capacity))
		s.AverageQueueDepth = ratio(s.QueueAreaMS, float64(h))
		sort.SliceStable(a.successes, func(i, j int) bool { return *a.successes[i].EndMS < *a.successes[j].EndMS })
		for i := range s.Recovery {
			rec := &s.Recovery[i]
			end := h
			if rec.RestoredMS != nil {
				end = *rec.RestoredMS
			}
			s.DowntimeMS += end - rec.OutageStartMS
			if rec.RestoredMS == nil {
				continue
			}
			start := sort.Search(len(a.successes), func(j int) bool { return *a.successes[j].EndMS >= end })
			for _, c := range a.successes[start:] {
				if i+1 < len(s.Recovery) && *c.EndMS >= s.Recovery[i+1].OutageStartMS {
					break
				}
				if c.ArrivalMS < end {
					continue
				}
				t := *c.EndMS
				lag := t - end
				total := t - rec.OutageStartMS
				rec.FirstSuccessfulCallID = c.ID
				rec.FirstSuccessMS = &t
				rec.RestoreToSuccessMS = &lag
				rec.OutageToSuccessMS = &total
				break
			}
		}
		s.Availability = ratio(float64(h-s.DowntimeMS), float64(h))
		out.Services = append(out.Services, *s)
	}
	return out, nil
}
