package system

import (
	"fmt"
	"math"
	"strings"

	"github.com/monabadarni666/FailureVerse/backend/internal/simulation"
)

// RetryPolicy applies to a caller's required dependency calls. Enable only for
// operations that are safe to repeat. MaxAttempts includes the first attempt.
type RetryPolicy struct {
	MaxAttempts int             `json:"max_attempts"`
	BaseDelayMS simulation.Time `json:"base_delay_ms"`
	MaxDelayMS  simulation.Time `json:"max_delay_ms"`
	JitterMS    simulation.Time `json:"jitter_ms,omitempty"`
}

type CircuitPolicy struct {
	FailureThreshold int             `json:"failure_threshold"`
	OpenMS           simulation.Time `json:"open_ms"`
}

// RateLimitPolicy uses fixed virtual-time windows anchored at t=0.
type RateLimitPolicy struct {
	MaxCalls int             `json:"max_calls"`
	WindowMS simulation.Time `json:"window_ms"`
}

// ReplicaGroup routes dependency calls to independent leaf service instances.
// Primary is the existing logical dependency ID. Replicas excludes Primary.
type ReplicaGroup struct {
	Primary  string   `json:"primary"`
	Replicas []string `json:"replicas"`
}

type CircuitTransition struct {
	TimeMS simulation.Time `json:"time_ms"`
	State  string          `json:"state"`
}

const (
	circuitClosed   = "CLOSED"
	circuitOpen     = "OPEN"
	circuitHalfOpen = "HALF_OPEN"
)

type resilienceState struct {
	failures   int
	generation uint64
	openAt     simulation.Time
	window     simulation.Time
	admitted   int
}

type replicaRoute struct {
	members []string
	next    int
}

func validateResilience(config []ServiceConfig, groups []ReplicaGroup) error {
	byID := map[string]ServiceConfig{}
	for _, s := range config {
		byID[s.ID] = s
		if p := s.Retry; p != nil && (p.MaxAttempts < 2 || p.MaxAttempts > 10 || p.BaseDelayMS <= 0 || p.MaxDelayMS < p.BaseDelayMS || p.JitterMS < 0 || p.JitterMS > 1_000_000_000) {
			return fmt.Errorf("invalid retry policy for %s", s.ID)
		}
		if p := s.Circuit; p != nil && (p.FailureThreshold <= 0 || p.OpenMS <= 0) {
			return fmt.Errorf("invalid circuit policy for %s", s.ID)
		}
		if p := s.RateLimit; p != nil && (p.MaxCalls <= 0 || p.WindowMS <= 0) {
			return fmt.Errorf("invalid rate limit for %s", s.ID)
		}
	}
	used := map[string]bool{}
	for _, g := range groups {
		if len(g.Replicas) == 0 {
			return fmt.Errorf("replica group requires a secondary instance")
		}
		for _, id := range append([]string{g.Primary}, g.Replicas...) {
			s, ok := byID[id]
			if !ok || used[id] || len(s.Dependencies) != 0 {
				return fmt.Errorf("invalid or duplicate leaf replica %q", id)
			}
			used[id] = true
		}
	}
	return nil
}

func (m *model) route(logical string) string {
	r := m.routes[logical]
	if r == nil {
		return logical
	}
	// Round robin skips known unavailable instances. If all are down, route
	// normally so an actual failed attempt is recorded, rather than hiding it.
	index := r.next
	for i := 0; i < len(r.members); i++ {
		j := (r.next + i) % len(r.members)
		if m.services[r.members[j]].stats.Available {
			index = j
			break
		}
	}
	r.next = (index + 1) % len(r.members)
	return r.members[index]
}

func (m *model) dispatchDependency(parent *Call) error {
	s := m.services[parent.ServiceID]
	logical := s.config.Dependencies[parent.nextDependency-1]
	physical := m.route(logical)
	return m.newDependencyCall(parent, logical, physical)
}

func (m *model) newDependencyCall(parent *Call, logical, physical string) error {
	if err := m.newCall(parent.RequestID, parent.ID, physical, m.engine.Now()); err != nil {
		return err
	}
	child := m.calls[parent.childID]
	if m.routes[logical] != nil {
		child.LogicalServiceID = logical
	}
	if m.services[parent.ServiceID].config.Retry != nil {
		child.Attempt = parent.attempt
	}
	return nil
}

func transient(c *Call) bool {
	if c.Status == TimedOut {
		return true
	}
	switch c.FailureReason {
	case "SERVICE_OUTAGE", "SERVICE_UNAVAILABLE", "PARTIAL_FAILURE", "QUEUE_FULL":
		return true
	}
	return false
}

func (m *model) retry(parent, child *Call) (bool, error) {
	p := m.services[parent.ServiceID].config.Retry
	if p == nil || parent.attempt >= p.MaxAttempts || !transient(child) {
		return false, nil
	}
	delay := p.BaseDelayMS
	for i := 1; i < parent.attempt; i++ {
		if delay > p.MaxDelayMS/2 {
			delay = p.MaxDelayMS
			break
		}
		delay *= 2
	}
	if p.JitterMS > 0 {
		j, err := m.engine.RandomInt(int(p.JitterMS) + 1)
		if err != nil {
			return false, err
		}
		if simulation.Time(j) > p.MaxDelayMS-delay {
			delay = p.MaxDelayMS
		} else {
			delay += simulation.Time(j)
		}
	}
	if delay > simulation.Time(math.MaxInt64)-m.engine.Now() {
		return false, fmt.Errorf("retry time overflow")
	}
	parent.attempt++
	return true, m.emit(parent, m.engine.Now()+delay, simulation.DependencyRetryReady)
}

func (m *model) transition(s *service, state string) {
	if s.stats.CircuitState == state {
		return
	}
	s.stats.CircuitState = state
	s.stats.CircuitTransitions = append(s.stats.CircuitTransitions, CircuitTransition{m.engine.Now(), state})
}

func (m *model) admit(s *service, c *Call) string {
	st := &s.resilience
	if p := s.config.RateLimit; p != nil {
		window := m.engine.Now() / p.WindowMS
		if window != st.window {
			st.window = window
			st.admitted = 0
		}
		if st.admitted >= p.MaxCalls {
			s.stats.RateRejected++
			return "RATE_LIMITED"
		}
	}
	if p := s.config.Circuit; p != nil {
		switch s.stats.CircuitState {
		case circuitOpen:
			if m.engine.Now()-st.openAt < p.OpenMS {
				s.stats.CircuitRejected++
				return "CIRCUIT_OPEN"
			}
			m.transition(s, circuitHalfOpen)
		case circuitHalfOpen:
			s.stats.CircuitRejected++
			return "CIRCUIT_OPEN"
		}
		c.circuitAdmitted = true
		c.circuitGeneration = st.generation
	}
	if s.config.RateLimit != nil {
		st.admitted++
	}
	return ""
}

func (m *model) observeCircuit(s *service, c *Call) {
	p := s.config.Circuit
	st := &s.resilience
	if p == nil || !c.circuitAdmitted || c.circuitGeneration != st.generation {
		return
	}
	// Consecutive infrastructure/dependency failures in completion order.
	// Queue overload and cancelled calls do not trip a closed circuit.
	bad := c.Status == TimedOut || c.FailureReason == "SERVICE_OUTAGE" || c.FailureReason == "SERVICE_UNAVAILABLE" || c.FailureReason == "PARTIAL_FAILURE" || strings.HasPrefix(c.FailureReason, "DEPENDENCY_FAILED: ")
	open := func() { st.generation++; st.failures = 0; st.openAt = m.engine.Now(); m.transition(s, circuitOpen) }
	switch s.stats.CircuitState {
	case circuitHalfOpen:
		if c.Status == Completed {
			st.generation++
			st.failures = 0
			m.transition(s, circuitClosed)
		} else {
			open()
		}
	case circuitClosed:
		if c.Status == Completed {
			st.failures = 0
		} else if bad {
			st.failures++
			if st.failures >= p.FailureThreshold {
				open()
			}
		}
	}
}
