package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/monabadarni666/FailureVerse/backend/internal/metrics"
	"github.com/monabadarni666/FailureVerse/backend/internal/system"
	"log"
	"os"
)

func main() {
	seed := flag.Int64("seed", 42, "random seed")
	mode := flag.String("scenario", "outage", "baseline|outage|latency|partial|timeout|spike")
	summary := flag.Bool("summary", false, "omit call and event arrays")
	report := flag.Bool("report", false, "include calculated metrics and scenario configuration")
	flag.Parse()
	cfg := []system.ServiceConfig{{ID: "gateway", Capacity: 4, QueueCapacity: 4, ProcessingMS: 10, Dependencies: []string{"order"}}, {ID: "order", Capacity: 4, QueueCapacity: 4, ProcessingMS: 20, Dependencies: []string{"payment", "inventory"}}, {ID: "payment", Capacity: 2, QueueCapacity: 2, ProcessingMS: 100}, {ID: "inventory", Capacity: 2, QueueCapacity: 2, ProcessingMS: 30}}
	s := system.Scenario{Workload: system.Workload{EntryService: "gateway", Count: 6, IntervalMS: 100}}
	switch *mode {
	case "baseline":
	case "outage":
		s.Faults = []system.Fault{{ServiceID: "payment", Kind: system.Outage, StartMS: 150, DurationMS: 250}}
	case "latency":
		s.Faults = []system.Fault{{ServiceID: "payment", Kind: system.Latency, StartMS: 100, DurationMS: 350, ExtraLatencyMS: 250}}
	case "partial":
		s.Faults = []system.Fault{{ServiceID: "payment", Kind: system.PartialFailure, StartMS: 0, DurationMS: 800, FailureBPS: 5000}}
	case "timeout":
		cfg[0].TimeoutMS = 120
	case "spike":
		s.TrafficSpikes = []system.Workload{{EntryService: "gateway", Count: 12, StartMS: 100}}
	default:
		log.Fatal(fmt.Errorf("unknown scenario %q", *mode))
	}
	r, err := system.SimulateScenario(cfg, s, *seed, 2000, 100000)
	if err != nil {
		log.Fatal(err)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if *report {
		m, buildErr := metrics.Build(cfg, r)
		if buildErr != nil {
			log.Fatal(buildErr)
		}
		out := struct {
			Scenario      string                 `json:"scenario"`
			Config        []system.ServiceConfig `json:"configuration"`
			FaultScenario system.Scenario        `json:"scenario_configuration"`
			Metrics       metrics.Report         `json:"metrics"`
			Raw           *system.Result         `json:"raw_result,omitempty"`
		}{Scenario: *mode, Config: cfg, FaultScenario: s, Metrics: m}
		if !*summary {
			out.Raw = &r
		}
		err = enc.Encode(out)
	} else if *summary {
		out := struct {
			Scenario   string `json:"scenario"`
			Seed       int64  `json:"seed"`
			Successful int    `json:"successful_requests"`
			Failed     int    `json:"failed_requests"`
			Incomplete int    `json:"incomplete_requests"`
			Calls      int    `json:"service_calls"`
			Events     int    `json:"processed_events"`
			Pending    int    `json:"pending_events"`
		}{*mode, r.Seed, r.SuccessfulRequests, r.FailedRequests, r.IncompleteRequests, len(r.Calls), len(r.Events), r.PendingEvents}
		err = enc.Encode(out)
	} else {
		err = enc.Encode(r)
	}
	if err != nil {
		log.Fatal(err)
	}
}
