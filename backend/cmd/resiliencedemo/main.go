// Command resiliencedemo compares the same virtual workload and faults with
// and without a resilience policy. No real network calls are performed.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/monabadarni666/FailureVerse/backend/internal/metrics"
	"github.com/monabadarni666/FailureVerse/backend/internal/system"
)

var modes = []string{"retry", "circuit", "rate", "replica", "combined"}

func scenario(name string, enabled bool) ([]system.ServiceConfig, system.Scenario, error) {
	cfg := []system.ServiceConfig{{ID: "gateway", Capacity: 4, QueueCapacity: 4, ProcessingMS: 10, Dependencies: []string{"order"}}, {ID: "order", Capacity: 4, QueueCapacity: 4, ProcessingMS: 20, Dependencies: []string{"payment", "inventory"}}, {ID: "payment", Capacity: 2, QueueCapacity: 2, ProcessingMS: 100}, {ID: "inventory", Capacity: 2, QueueCapacity: 2, ProcessingMS: 30}}
	s := system.Scenario{Workload: system.Workload{EntryService: "gateway", Count: 6, IntervalMS: 100}}
	outage := system.Fault{ServiceID: "payment", Kind: system.Outage, StartMS: 150, DurationMS: 250}
	retry := system.RetryPolicy{MaxAttempts: 4, BaseDelayMS: 100, MaxDelayMS: 250, JitterMS: 20}
	circuit := system.CircuitPolicy{FailureThreshold: 1, OpenMS: 150}
	rate := system.RateLimitPolicy{MaxCalls: 3, WindowMS: 100}
	addReplica := func() {
		replica := cfg[2]
		replica.ID = "payment-2"
		cfg = append(cfg, replica)
		s.ReplicaGroups = []system.ReplicaGroup{{Primary: "payment", Replicas: []string{"payment-2"}}}
	}
	switch name {
	case "retry":
		s.Faults = []system.Fault{outage}
		if enabled {
			cfg[1].Retry = &retry
		}
	case "circuit":
		s.Faults = []system.Fault{{ServiceID: "payment", Kind: system.PartialFailure, StartMS: 100, DurationMS: 300, FailureBPS: 10000}}
		if enabled {
			cfg[2].Circuit = &circuit
		}
	case "rate":
		s.TrafficSpikes = []system.Workload{{EntryService: "gateway", Count: 12, StartMS: 100}}
		if enabled {
			cfg[0].RateLimit = &rate
		}
	case "replica":
		s.Faults = []system.Fault{outage}
		if enabled {
			addReplica()
		}
	case "combined":
		s.Faults = []system.Fault{outage}
		s.TrafficSpikes = []system.Workload{{EntryService: "gateway", Count: 6, StartMS: 100}}
		if enabled {
			cfg[0].RateLimit = &rate
			cfg[1].Retry = &retry
			cfg[2].Circuit = &circuit
			addReplica()
		}
	default:
		return nil, system.Scenario{}, fmt.Errorf("unknown scenario %q", name)
	}
	return cfg, s, nil
}

type Summary struct {
	Arrived         int      `json:"arrived"`
	Successful      int      `json:"successful"`
	Unsuccessful    int      `json:"unsuccessful"`
	Incomplete      int      `json:"incomplete"`
	SuccessRate     *float64 `json:"success_rate"`
	MeanMS          *float64 `json:"mean_success_latency_ms"`
	P95MS           *int64   `json:"p95_success_latency_ms"`
	Throughput      *float64 `json:"successful_per_second"`
	ServiceCalls    int      `json:"service_calls"`
	RetryAttempts   int      `json:"retry_attempts"`
	RateRejected    int      `json:"rate_rejected"`
	CircuitRejected int      `json:"circuit_rejected"`
	QueueRejected   int      `json:"queue_rejected"`
	BusySlotMS      float64  `json:"total_busy_slot_ms"`
	PendingEvents   int      `json:"pending_events"`
}

type Run struct {
	Summary  Summary                `json:"summary"`
	Config   []system.ServiceConfig `json:"configuration,omitempty"`
	Scenario *system.Scenario       `json:"scenario_configuration,omitempty"`
	Metrics  *metrics.Report        `json:"metrics,omitempty"`
	Raw      *system.Result         `json:"raw_result,omitempty"`
}
type Comparison struct {
	Scenario  string `json:"scenario"`
	Seed      int64  `json:"seed"`
	HorizonMS int    `json:"horizon_ms"`
	Without   Run    `json:"without_resilience"`
	With      Run    `json:"with_resilience"`
}

func execute(name string, enabled bool, seed int64, summary bool) (Run, error) {
	cfg, s, err := scenario(name, enabled)
	if err != nil {
		return Run{}, err
	}
	r, err := system.SimulateScenario(cfg, s, seed, 2000, 100000)
	if err != nil {
		return Run{}, err
	}
	m, err := metrics.Build(cfg, r)
	if err != nil {
		return Run{}, err
	}
	b := m.Business
	x := Summary{Arrived: b.Arrived, Successful: b.Successful, Unsuccessful: b.Unsuccessful, Incomplete: b.Incomplete, SuccessRate: b.SuccessRate, MeanMS: b.SuccessfulLatency.MeanMS, Throughput: b.ThroughputRPS, RetryAttempts: m.RetryAttempts, PendingEvents: r.PendingEvents}
	if b.SuccessfulLatency.P95MS != nil {
		p := int64(*b.SuccessfulLatency.P95MS)
		x.P95MS = &p
	}
	for _, s := range m.Services {
		x.ServiceCalls += s.Calls.Arrived
		x.RateRejected += s.RateRejected
		x.CircuitRejected += s.CircuitRejected
		x.QueueRejected += s.QueueRejected
		x.BusySlotMS += s.BusySlotMS
	}
	out := Run{Summary: x}
	if !summary {
		out.Config = cfg
		out.Scenario = &s
		out.Metrics = &m
		out.Raw = &r
	}
	return out, nil
}
func compare(name string, seed int64, summary bool) (Comparison, error) {
	a, err := execute(name, false, seed, summary)
	if err != nil {
		return Comparison{}, err
	}
	b, err := execute(name, true, seed, summary)
	if err != nil {
		return Comparison{}, err
	}
	return Comparison{Scenario: name, Seed: seed, HorizonMS: 2000, Without: a, With: b}, nil
}
func main() {
	mode := flag.String("scenario", "all", "all|retry|circuit|rate|replica|combined")
	seed := flag.Int64("seed", 42, "deterministic seed")
	summary := flag.Bool("summary", false, "omit detailed configs, metrics and raw traces")
	flag.Parse()
	names := []string{*mode}
	if *mode == "all" {
		names = modes
	}
	out := make([]Comparison, 0, len(names))
	for _, name := range names {
		r, err := compare(name, *seed, *summary)
		if err != nil {
			log.Fatal(err)
		}
		out = append(out, r)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		log.Fatal(err)
	}
}
