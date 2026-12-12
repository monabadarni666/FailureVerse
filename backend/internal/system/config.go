package system

import (
	"fmt"
	"math"

	"github.com/monabadarni666/FailureVerse/backend/internal/simulation"
)

// Services use synchronous, sequential, required dependencies in Phase 3.
type ServiceConfig struct {
	ID            string           `json:"id"`
	Capacity      int              `json:"capacity"`
	QueueCapacity int              `json:"queue_capacity"`
	ProcessingMS  simulation.Time  `json:"processing_ms"`
	JitterMS      simulation.Time  `json:"jitter_ms"`
	TimeoutMS     simulation.Time  `json:"timeout_ms,omitempty"`
	Retry         *RetryPolicy     `json:"retry,omitempty"`
	Circuit       *CircuitPolicy   `json:"circuit,omitempty"`
	RateLimit     *RateLimitPolicy `json:"rate_limit,omitempty"`
	Dependencies  []string         `json:"dependencies"`
}

type Workload struct {
	EntryService string          `json:"entry_service"`
	Count        int             `json:"count"`
	StartMS      simulation.Time `json:"start_ms"`
	IntervalMS   simulation.Time `json:"interval_ms"`
}

func validate(config []ServiceConfig, w Workload, horizon simulation.Time, maxEvents int) error {
	if len(config) == 0 {
		return fmt.Errorf("at least one service is required")
	}
	if horizon < 0 || maxEvents <= 0 {
		return fmt.Errorf("invalid horizon or event budget")
	}
	byID := make(map[string]ServiceConfig, len(config))
	for _, s := range config {
		if s.ID == "" || s.Capacity <= 0 || s.QueueCapacity < 0 || s.ProcessingMS <= 0 || s.TimeoutMS < 0 || s.JitterMS < 0 || s.JitterMS > 1_000_000_000 || s.ProcessingMS > simulation.Time(math.MaxInt64)-s.JitterMS {
			return fmt.Errorf("invalid service configuration: %q", s.ID)
		}
		if _, ok := byID[s.ID]; ok {
			return fmt.Errorf("duplicate service: %s", s.ID)
		}
		byID[s.ID] = s
	}
	for _, s := range config {
		seen := map[string]bool{}
		for _, d := range s.Dependencies {
			if _, ok := byID[d]; !ok {
				return fmt.Errorf("unknown dependency %s of %s", d, s.ID)
			}
			if seen[d] {
				return fmt.Errorf("duplicate dependency %s of %s", d, s.ID)
			}
			seen[d] = true
		}
	}
	// DFS: 1 = visiting, 2 = finished. A back edge is a cycle.
	state := map[string]uint8{}
	var visit func(string) error
	visit = func(id string) error {
		if state[id] == 1 {
			return fmt.Errorf("dependency cycle at %s", id)
		}
		if state[id] == 2 {
			return nil
		}
		state[id] = 1
		for _, d := range byID[id].Dependencies {
			if err := visit(d); err != nil {
				return err
			}
		}
		state[id] = 2
		return nil
	}
	for _, s := range config {
		if err := visit(s.ID); err != nil {
			return err
		}
	}
	if _, ok := byID[w.EntryService]; !ok {
		return fmt.Errorf("unknown entry service")
	}
	if w.Count <= 0 || w.Count > maxEvents || w.StartMS < 0 || w.IntervalMS < 0 {
		return fmt.Errorf("invalid workload or count exceeds event budget")
	}
	if w.IntervalMS > 0 && int64(w.Count-1) > (math.MaxInt64-int64(w.StartMS))/int64(w.IntervalMS) {
		return fmt.Errorf("arrival time overflow")
	}
	return nil
}
