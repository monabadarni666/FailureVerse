// Package intelligence performs deterministic, evidence-based resilience analysis.
package intelligence

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

type Change struct {
	Kind   string `json:"kind"`
	Target string `json:"target"`
	Value  int    `json:"value"`
}
type Finding struct {
	ID       string `json:"id"`
	Severity string `json:"severity"`
	Title    string `json:"title"`
	Evidence string `json:"evidence"`
	Tradeoff string `json:"tradeoff"`
	Change   Change `json:"change"`
}
type Risk struct {
	Service          string   `json:"service"`
	Callers          []string `json:"callers"`
	Upstream         []string `json:"upstream"`
	Entries          []string `json:"entries"`
	ReplicaProtected bool     `json:"replica_protected"`
	Candidate        bool     `json:"candidate"`
	P95              *float64 `json:"p95_ms"`
	Utilization      *float64 `json:"utilization"`
	ErrorRate        *float64 `json:"error_rate"`
	Throughput       *float64 `json:"throughput"`
	Availability     *float64 `json:"availability"`
	QueueRejected    int      `json:"queue_rejected"`
	PeakQueue        int      `json:"peak_queue"`
}
type Analysis struct {
	RunID    int64     `json:"run_id"`
	Seed     int64     `json:"seed"`
	Risks    []Risk    `json:"risks"`
	Findings []Finding `json:"findings"`
}
type service struct {
	ID           string          `json:"id"`
	Capacity     int             `json:"capacity"`
	Queue        int             `json:"queue_capacity"`
	Timeout      int             `json:"timeout_ms"`
	Processing   int             `json:"processing_ms"`
	Dependencies []string        `json:"dependencies"`
	Retry        json.RawMessage `json:"retry"`
	Circuit      json.RawMessage `json:"circuit"`
	Rate         json.RawMessage `json:"rate_limit"`
}
type workload struct {
	Entry string `json:"entry_service"`
}
type group struct {
	Primary  string   `json:"primary"`
	Replicas []string `json:"replicas"`
}
type fault struct {
	Service string `json:"service_id"`
	Kind    string `json:"kind"`
}
type config struct {
	Workload workload   `json:"workload"`
	Spikes   []workload `json:"traffic_spikes"`
	Groups   []group    `json:"replica_groups"`
	Faults   []fault    `json:"faults"`
}
type snapshot struct {
	Services []service `json:"services"`
	Scenario struct {
		Horizon       int    `json:"horizon_ms"`
		Configuration config `json:"configuration"`
	} `json:"scenario"`
}
type outcomes struct {
	Arrived           int      `json:"arrived"`
	ErrorRate         *float64 `json:"error_rate"`
	Throughput        *float64 `json:"successful_per_second"`
	Failed            int      `json:"failed"`
	TimedOut          int      `json:"timed_out"`
	SuccessfulLatency struct {
		P95 *float64 `json:"p95_ms"`
	} `json:"successful_latency"`
}
type metric struct {
	ID             string   `json:"id"`
	Calls          outcomes `json:"calls"`
	QueueRejected  int      `json:"queue_rejected"`
	OutageRejected int      `json:"outage_rejected"`
	PeakQueue      int      `json:"peak_queue"`
	Utilization    *float64 `json:"slot_utilization"`
	Availability   *float64 `json:"availability"`
}
type report struct {
	Services []metric `json:"services"`
}

func absent(v json.RawMessage) bool { return len(v) == 0 || string(v) == "null" }
func load(raw json.RawMessage) (snapshot, error) {
	var s snapshot
	if err := json.Unmarshal(raw, &s); err != nil {
		return s, err
	}
	if len(s.Services) == 0 || len(s.Services) > 64 || s.Scenario.Horizon < 1 || s.Scenario.Horizon > 86400000 {
		return s, errors.New("invalid snapshot")
	}
	ids := map[string]bool{}
	for _, v := range s.Services {
		if v.ID == "" || ids[v.ID] || v.Capacity < 1 || v.Capacity > 1000 {
			return s, errors.New("invalid service")
		}
		ids[v.ID] = true
	}
	for _, v := range s.Services {
		for _, d := range v.Dependencies {
			if !ids[d] {
				return s, errors.New("unknown dependency")
			}
		}
	}
	if !ids[s.Scenario.Configuration.Workload.Entry] {
		return s, errors.New("unknown entry")
	}
	for _, v := range s.Scenario.Configuration.Spikes {
		if !ids[v.Entry] {
			return s, errors.New("unknown spike entry")
		}
	}
	return s, nil
}
func sorted(m map[string]bool) []string {
	r := []string{}
	for k := range m {
		r = append(r, k)
	}
	sort.Strings(r)
	return r
}
func Analyze(raw, metrics json.RawMessage, runID, seed int64) (Analysis, error) {
	a := Analysis{RunID: runID, Seed: seed, Risks: []Risk{}, Findings: []Finding{}}
	s, e := load(raw)
	if e != nil {
		return a, e
	}
	var r report
	if e = json.Unmarshal(metrics, &r); e != nil {
		return a, e
	}
	by := map[string]metric{}
	for _, m := range r.Services {
		if _, ok := by[m.ID]; ok {
			return a, errors.New("duplicate metrics")
		}
		by[m.ID] = m
	}
	if len(by) != len(s.Services) {
		return a, errors.New("incomplete service metrics")
	}
	cfg := s.Scenario.Configuration
	entries := map[string]bool{cfg.Workload.Entry: true}
	for _, w := range cfg.Spikes {
		entries[w.Entry] = true
	}
	reverse := map[string][]string{}
	members := map[string]bool{}
	protected := map[string]bool{}
	for _, g := range cfg.Groups {
		members[g.Primary] = true
		protected[g.Primary] = len(g.Replicas) > 0
		for _, id := range g.Replicas {
			members[id] = true
		}
	}
	for _, v := range s.Services {
		for _, d := range v.Dependencies {
			reverse[d] = append(reverse[d], v.ID)
		}
	}
	for k := range reverse {
		sort.Strings(reverse[k])
	}
	seenFinding := map[string]bool{}
	add := func(kind, target string, value int, severity, title, evidence, tradeoff string) {
		id := kind + ":" + target
		if seenFinding[id] {
			return
		}
		seenFinding[id] = true
		a.Findings = append(a.Findings, Finding{id, severity, title, evidence, tradeoff, Change{kind, target, value}})
	}
	for _, v := range s.Services {
		m, ok := by[v.ID]
		if !ok {
			return a, errors.New("missing service metric")
		}
		upstream := map[string]bool{}
		stack := append([]string{}, reverse[v.ID]...)
		for len(stack) > 0 {
			n := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if n == v.ID {
				return a, errors.New("dependency cycle")
			}
			if !upstream[n] {
				upstream[n] = true
				stack = append(stack, reverse[n]...)
			}
		}
		affected := map[string]bool{}
		for x := range entries {
			if x == v.ID || upstream[x] {
				affected[x] = true
			}
		}
		callers := append([]string{}, reverse[v.ID]...)
		candidate := len(affected) > 0 && (entries[v.ID] || !protected[v.ID])
		a.Risks = append(a.Risks, Risk{Service: v.ID, Callers: callers, Upstream: sorted(upstream), Entries: sorted(affected), ReplicaProtected: protected[v.ID] && !entries[v.ID], Candidate: candidate, P95: m.Calls.SuccessfulLatency.P95, Utilization: m.Utilization, ErrorRate: m.Calls.ErrorRate, Throughput: m.Calls.Throughput, Availability: m.Availability, QueueRejected: m.QueueRejected, PeakQueue: m.PeakQueue})
		if len(affected) == 0 && m.Calls.Arrived == 0 {
			continue
		}
		if v.Capacity < 1000 && (m.QueueRejected > 0 || (m.Utilization != nil && *m.Utilization >= .85 && (m.PeakQueue > 0 || (m.Calls.SuccessfulLatency.P95 != nil && *m.Calls.SuccessfulLatency.P95 > 2*float64(v.Processing))))) {
			u := "unknown"
			if m.Utilization != nil {
				u = fmt.Sprintf("%.1f%%", 100**m.Utilization)
			}
			add("capacity", v.ID, min(1000, v.Capacity*2), "high", "Increase service capacity", fmt.Sprintf("%d rejected at queue; peak queue %d; slot utilization %s.", m.QueueRejected, m.PeakQueue, u), "Adds simulated compute capacity; may move the bottleneck downstream.")
		}
		if m.QueueRejected > 0 && v.Queue < 1000 {
			add("queue", v.ID, min(1000, max(1, v.Queue*2)), "medium", "Test a larger queue", fmt.Sprintf("%d queue rejections.", m.QueueRejected), "May increase waiting time and timeouts instead of improving throughput.")
		}
		if m.QueueRejected > 0 && absent(v.Rate) {
			add("rate", v.ID, max(1, v.Capacity), "medium", "Bound admission rate", fmt.Sprintf("%d queue rejections; try %d admissions per 100 ms.", m.QueueRejected, v.Capacity), "Fixed-window rate limiting intentionally rejects traffic; compare success and latency.")
		}
		if m.Calls.TimedOut > 0 && v.Timeout > 0 && v.Timeout < 86400000 {
			add("timeout", v.ID, min(86400000, v.Timeout*2), "medium", "Test a longer deadline", fmt.Sprintf("%d service calls timed out with a %d ms deadline.", m.Calls.TimedOut, v.Timeout), "Longer deadlines retain resources and can worsen congestion.")
		}
		if candidate && len(callers) > 0 && len(v.Dependencies) == 0 && !entries[v.ID] && !members[v.ID] && len(s.Services) < 64 && len(cfg.Groups) < 64 {
			add("replica", v.ID, 0, "high", "Add an independent leaf replica", fmt.Sprintf("%d direct callers; %d configured entry services can reach this unreplicated dependency.", len(callers), len(affected)), "Adds capacity and availability-aware round robin; no data replication or shared-failure model.")
		}
		if m.OutageRejected > 0 || m.Calls.Failed > 0 || m.Calls.TimedOut > 0 {
			for _, id := range callers {
				for _, caller := range s.Services {
					if caller.ID != id {
						continue
					}
					if absent(caller.Retry) {
						add("retry", id, 0, "medium", "Test bounded dependency retry", fmt.Sprintf("Dependency %s: %d failed, %d timed-out calls, %d outage rejections.", v.ID, m.Calls.Failed, m.Calls.TimedOut, m.OutageRejected), "Assumes idempotent calls; retries can amplify load and hold caller slots.")
					}
					if absent(caller.Circuit) {
						add("circuit", id, 0, "medium", "Test a circuit breaker", fmt.Sprintf("Caller %s depends on %s, which recorded failures or timeouts.", id, v.ID), "Per-instance admission breaker may reject otherwise successful requests.")
					}
				}
			}
		}
	}
	sort.Slice(a.Risks, func(i, j int) bool { return a.Risks[i].Service < a.Risks[j].Service })
	sort.Slice(a.Findings, func(i, j int) bool {
		a, b := a.Findings[i], a.Findings[j]
		if a.Severity != b.Severity {
			return a.Severity == "high"
		}
		return a.ID < b.ID
	})
	return a, nil
}

// Apply returns a new snapshot. Original workload and fault controls are preserved
// except when the caller explicitly selects the synthetic outage what-if.
func Apply(raw json.RawMessage, c Change) (json.RawMessage, error) {
	s, e := load(raw)
	if e != nil {
		return nil, e
	}
	var doc map[string]json.RawMessage
	if e = json.Unmarshal(raw, &doc); e != nil {
		return nil, e
	}
	var services []map[string]json.RawMessage
	var scenario, configuration map[string]json.RawMessage
	if e = json.Unmarshal(doc["services"], &services); e != nil {
		return nil, e
	}
	if e = json.Unmarshal(doc["scenario"], &scenario); e != nil {
		return nil, e
	}
	if e = json.Unmarshal(scenario["configuration"], &configuration); e != nil {
		return nil, e
	}
	idx := -1
	for i, v := range s.Services {
		if v.ID == c.Target {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil, errors.New("unknown target")
	}
	v := s.Services[idx]
	target := services[idx]
	put := func(m map[string]json.RawMessage, key string, value any) { b, _ := json.Marshal(value); m[key] = b }
	bounded := func(lo, hi, current int) bool { return c.Value >= lo && c.Value <= hi && c.Value != current }
	switch c.Kind {
	case "capacity":
		if !bounded(1, 1000, v.Capacity) {
			return nil, errors.New("invalid or unchanged capacity")
		}
		put(target, "capacity", c.Value)
	case "queue":
		if !bounded(0, 1000, v.Queue) {
			return nil, errors.New("invalid or unchanged queue capacity")
		}
		put(target, "queue_capacity", c.Value)
	case "timeout":
		if !bounded(0, 86400000, v.Timeout) {
			return nil, errors.New("invalid or unchanged timeout")
		}
		put(target, "timeout_ms", c.Value)
	case "retry":
		if !absent(v.Retry) || len(v.Dependencies) == 0 {
			return nil, errors.New("retry requires a caller without existing retry policy")
		}
		put(target, "retry", map[string]int{"max_attempts": 3, "base_delay_ms": 40, "max_delay_ms": 160, "jitter_ms": 0})
	case "circuit":
		if !absent(v.Circuit) {
			return nil, errors.New("circuit already configured")
		}
		put(target, "circuit", map[string]int{"failure_threshold": 2, "open_ms": 200})
	case "rate":
		if !bounded(1, 10000, 0) || !absent(v.Rate) {
			return nil, errors.New("invalid rate or policy already configured")
		}
		put(target, "rate_limit", map[string]int{"max_calls": c.Value, "window_ms": 100})
	case "replica":
		if len(v.Dependencies) > 0 || len(services) >= 64 || len(s.Scenario.Configuration.Groups) >= 64 {
			return nil, errors.New("replica requires an available leaf and group slot")
		}
		cfg := s.Scenario.Configuration
		if cfg.Workload.Entry == v.ID {
			return nil, errors.New("entry workloads are not load balanced")
		}
		for _, w := range cfg.Spikes {
			if w.Entry == v.ID {
				return nil, errors.New("entry workloads are not load balanced")
			}
		}
		for _, g := range cfg.Groups {
			if g.Primary == v.ID {
				return nil, errors.New("already grouped")
			}
			for _, id := range g.Replicas {
				if id == v.ID {
					return nil, errors.New("already grouped")
				}
			}
		}
		inbound := false
		ids := map[string]bool{}
		for _, x := range s.Services {
			ids[x.ID] = true
			for _, d := range x.Dependencies {
				if d == v.ID {
					inbound = true
				}
			}
		}
		if !inbound {
			return nil, errors.New("replica requires a dependency caller")
		}
		n := 1
		for ids[fmt.Sprintf("fv-replica-%d", n)] {
			n++
		}
		id := fmt.Sprintf("fv-replica-%d", n)
		clone := map[string]json.RawMessage{}
		for k, x := range target {
			clone[k] = x
		}
		put(clone, "id", id)
		services = append(services, clone)
		var groups []json.RawMessage
		if x := configuration["replica_groups"]; len(x) > 0 {
			if e = json.Unmarshal(x, &groups); e != nil {
				return nil, e
			}
		}
		b, _ := json.Marshal(group{v.ID, []string{id}})
		groups = append(groups, b)
		put(configuration, "replica_groups", groups)
	case "outage":
		if s.Scenario.Horizon < 3 {
			return nil, errors.New("horizon too short")
		}
		cfg := s.Scenario.Configuration
		for _, f := range cfg.Faults {
			if f.Service == v.ID && f.Kind == "OUTAGE" {
				return nil, errors.New("target already has an outage")
			}
		}
		if len(cfg.Faults) >= 100 {
			return nil, errors.New("fault limit")
		}
		var faults []json.RawMessage
		if x := configuration["faults"]; len(x) > 0 {
			if e = json.Unmarshal(x, &faults); e != nil {
				return nil, e
			}
		}
		b, _ := json.Marshal(map[string]any{"service_id": v.ID, "kind": "OUTAGE", "start_ms": s.Scenario.Horizon / 3, "duration_ms": s.Scenario.Horizon / 3})
		faults = append(faults, b)
		put(configuration, "faults", faults)
	default:
		return nil, errors.New("unsupported change")
	}
	put(scenario, "configuration", configuration)
	put(doc, "scenario", scenario)
	put(doc, "services", services)
	return json.Marshal(doc)
}
