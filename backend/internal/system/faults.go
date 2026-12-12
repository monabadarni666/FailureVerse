package system

import (
	"fmt"
	"github.com/monabadarni666/FailureVerse/backend/internal/simulation"
	"math"
	"sort"
)

type FaultKind string

const (
	Outage         FaultKind = "OUTAGE"
	Latency        FaultKind = "LATENCY"
	PartialFailure FaultKind = "PARTIAL_FAILURE"
)

type Fault struct {
	ServiceID      string          `json:"service_id"`
	Kind           FaultKind       `json:"kind"`
	StartMS        simulation.Time `json:"start_ms"`
	DurationMS     simulation.Time `json:"duration_ms"`
	ExtraLatencyMS simulation.Time `json:"extra_latency_ms,omitempty"`
	FailureBPS     int             `json:"failure_bps,omitempty"`
}

type Scenario struct {
	Workload      Workload       `json:"workload"`
	Faults        []Fault        `json:"faults,omitempty"`
	TrafficSpikes []Workload     `json:"traffic_spikes,omitempty"`
	ReplicaGroups []ReplicaGroup `json:"replica_groups,omitempty"`
}

type control struct {
	at     simulation.Time
	kind   simulation.EventType
	fault  Fault
	ending bool
	spike  bool
}

func validateScenario(config []ServiceConfig, s Scenario, horizon simulation.Time, budget int) error {
	if err := validate(config, s.Workload, horizon, budget); err != nil {
		return err
	}
	if err := validateResilience(config, s.ReplicaGroups); err != nil {
		return err
	}
	remaining := budget - s.Workload.Count
	for _, w := range s.TrafficSpikes {
		if err := validate(config, w, horizon, budget); err != nil {
			return err
		}
		if w.Count >= remaining {
			return fmt.Errorf("workload and controls exceed event budget")
		}
		remaining -= w.Count + 1
	}
	if len(s.Faults) > remaining/2 {
		return fmt.Errorf("fault controls exceed event budget")
	}
	ids := map[string]bool{}
	for _, c := range config {
		ids[c.ID] = true
	}
	type key struct {
		id   string
		kind FaultKind
	}
	groups := map[key][]Fault{}
	for _, f := range s.Faults {
		if !ids[f.ServiceID] || f.StartMS < 0 || f.DurationMS <= 0 || f.DurationMS > simulation.Time(math.MaxInt64)-f.StartMS {
			return fmt.Errorf("invalid fault target or interval")
		}
		switch f.Kind {
		case Outage:
			if f.ExtraLatencyMS != 0 || f.FailureBPS != 0 {
				return fmt.Errorf("outage has unexpected parameters")
			}
		case Latency:
			if f.ExtraLatencyMS <= 0 || f.FailureBPS != 0 {
				return fmt.Errorf("invalid latency fault")
			}
		case PartialFailure:
			if f.FailureBPS <= 0 || f.FailureBPS > 10000 || f.ExtraLatencyMS != 0 {
				return fmt.Errorf("invalid partial failure")
			}
		default:
			return fmt.Errorf("unknown fault kind %q", f.Kind)
		}
		k := key{f.ServiceID, f.Kind}
		groups[k] = append(groups[k], f)
	}
	for _, g := range groups {
		sort.Slice(g, func(i, j int) bool { return g[i].StartMS < g[j].StartMS })
		for i := 1; i < len(g); i++ {
			if g[i].StartMS < g[i-1].StartMS+g[i-1].DurationMS {
				return fmt.Errorf("overlapping same-kind faults")
			}
		}
	}
	return nil
}

func (m *model) scheduleControls(s Scenario) error {
	var controls []control
	for _, f := range s.Faults {
		var start, end simulation.EventType
		switch f.Kind {
		case Outage:
			start, end = simulation.ServiceFailed, simulation.ServiceRecovered
		case Latency:
			start, end = simulation.LatencyStarted, simulation.LatencyEnded
		case PartialFailure:
			start, end = simulation.PartialFailureStarted, simulation.PartialFailureEnded
		}
		controls = append(controls, control{at: f.StartMS, kind: start, fault: f}, control{at: f.StartMS + f.DurationMS, kind: end, fault: f, ending: true})
	}
	for _, w := range s.TrafficSpikes {
		controls = append(controls, control{at: w.StartMS, kind: simulation.TrafficSpikeStarted, fault: Fault{ServiceID: w.EntryService}, spike: true})
	}
	// Controls are scheduled before arrivals. End controls precede starts at a boundary.
	sort.SliceStable(controls, func(i, j int) bool {
		if controls[i].at != controls[j].at {
			return controls[i].at < controls[j].at
		}
		return controls[i].ending && !controls[j].ending
	})
	for _, a := range controls {
		ev, err := m.engine.Schedule(a.at, a.kind, a.fault.ServiceID, "")
		if err != nil {
			return err
		}
		m.controls[ev.ID] = a
	}
	return nil
}

func (m *model) applyControl(a control) error {
	if a.spike {
		return nil
	}
	s := m.services[a.fault.ServiceID]
	switch a.fault.Kind {
	case Outage:
		s.stats.Available = a.ending
		if !a.ending {
			// Ordered iteration guarantees reproducible cancellation and propagation.
			for _, c := range m.orderedCalls {
				if c.ServiceID != s.config.ID {
					continue
				}
				switch c.Status {
				case Queued, Processing, Waiting:
					if err := m.finish(c, "SERVICE_OUTAGE"); err != nil {
						return err
					}
				}
			}
		}
	case Latency:
		if a.ending {
			s.stats.ExtraLatencyMS = 0
		} else {
			s.stats.ExtraLatencyMS = a.fault.ExtraLatencyMS
		}
	case PartialFailure:
		if a.ending {
			s.stats.FailureBPS = 0
		} else {
			s.stats.FailureBPS = a.fault.FailureBPS
		}
	}
	return nil
}
