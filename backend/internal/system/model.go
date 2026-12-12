package system

import (
	"fmt"
	"math"

	"github.com/monabadarni666/FailureVerse/backend/internal/simulation"
)

type Status string

const (
	Scheduled  Status = "SCHEDULED"
	Queued     Status = "QUEUED"
	Processing Status = "PROCESSING"
	Waiting    Status = "WAITING_FOR_DEPENDENCY"
	Completed  Status = "COMPLETED"
	Failed     Status = "FAILED"
	TimedOut   Status = "TIMED_OUT"
	Cancelled  Status = "CANCELLED"
	finishing  Status = "FINISHING"
)

type Call struct {
	ID                string           `json:"id"`
	RequestID         string           `json:"request_id"`
	ParentID          string           `json:"parent_id,omitempty"`
	ServiceID         string           `json:"service_id"`
	Status            Status           `json:"status"`
	ArrivalMS         simulation.Time  `json:"arrival_ms"`
	StartMS           *simulation.Time `json:"start_ms,omitempty"`
	EndMS             *simulation.Time `json:"end_ms,omitempty"`
	FailureReason     string           `json:"failure_reason,omitempty"`
	LogicalServiceID  string           `json:"logical_service_id,omitempty"`
	Attempt           int              `json:"attempt,omitempty"`
	attempt           int
	circuitAdmitted   bool
	circuitGeneration uint64
	held              bool
	nextDependency    int
	childID           string
	pending           map[simulation.EventType]uint64
	outcome           Status
}

type ServiceSnapshot struct {
	ID                 string              `json:"id"`
	Active             int                 `json:"active"`
	QueueDepth         int                 `json:"queue_depth"`
	PeakActive         int                 `json:"peak_active"`
	PeakQueue          int                 `json:"peak_queue"`
	Rejected           int                 `json:"rejected"`
	Available          bool                `json:"available"`
	OutageRejected     int                 `json:"outage_rejected"`
	ExtraLatencyMS     simulation.Time     `json:"extra_latency_ms"`
	FailureBPS         int                 `json:"failure_bps"`
	RateRejected       int                 `json:"rate_rejected,omitempty"`
	CircuitRejected    int                 `json:"circuit_rejected,omitempty"`
	CircuitState       string              `json:"circuit_state,omitempty"`
	CircuitTransitions []CircuitTransition `json:"circuit_transitions,omitempty"`
}

type service struct {
	config     ServiceConfig
	stats      ServiceSnapshot
	queue      []*Call
	resilience resilienceState
}

type Result struct {
	Seed               int64              `json:"seed"`
	FinalTimeMS        simulation.Time    `json:"final_time_ms"`
	PendingEvents      int                `json:"pending_events"`
	SuccessfulRequests int                `json:"successful_requests"`
	FailedRequests     int                `json:"failed_requests"`
	IncompleteRequests int                `json:"incomplete_requests"`
	Calls              []*Call            `json:"calls"`
	Services           []ServiceSnapshot  `json:"services"`
	Events             []simulation.Event `json:"events"`
}

type model struct {
	engine       *simulation.Engine
	services     map[string]*service
	calls        map[string]*Call
	orderedCalls []*Call
	maxCalls     int
	controls     map[uint64]control
	routes       map[string]*replicaRoute
}

// Simulate runs a fresh, isolated model. Results are returned only on success.
// A horizon can leave requests incomplete; this is not a request failure.
func Simulate(config []ServiceConfig, w Workload, seed int64, horizon simulation.Time, maxEvents int) (Result, error) {
	return SimulateScenario(config, Scenario{Workload: w}, seed, horizon, maxEvents)
}

// SimulateScenario applies faults to a fresh request-level model.
func SimulateScenario(config []ServiceConfig, scenario Scenario, seed int64, horizon simulation.Time, maxEvents int) (Result, error) {
	if err := validateScenario(config, scenario, horizon, maxEvents); err != nil {
		return Result{}, err
	}
	m := &model{engine: simulation.NewEngine(seed), services: map[string]*service{}, calls: map[string]*Call{}, maxCalls: maxEvents, controls: map[uint64]control{}, routes: map[string]*replicaRoute{}}
	for _, c := range config {
		m.services[c.ID] = &service{config: c, stats: ServiceSnapshot{ID: c.ID, Available: true}}
	}
	for _, c := range config {
		if c.Circuit != nil {
			m.services[c.ID].stats.CircuitState = circuitClosed
		}
	}
	for _, g := range scenario.ReplicaGroups {
		m.routes[g.Primary] = &replicaRoute{members: append([]string{g.Primary}, g.Replicas...)}
	}
	if err := m.scheduleControls(scenario); err != nil {
		return Result{}, err
	}
	requestNumber := 0
	workloads := append([]Workload{scenario.Workload}, scenario.TrafficSpikes...)
	for _, w := range workloads {
		for i := 0; i < w.Count; i++ {
			requestNumber++
			id := fmt.Sprintf("req-%d", requestNumber)
			at := w.StartMS + simulation.Time(i)*w.IntervalMS
			if err := m.newCall(id, "", w.EntryService, at); err != nil {
				return Result{}, err
			}
		}
	}
	if err := m.engine.RunUntil(horizon, maxEvents, m.handle); err != nil {
		return Result{}, err
	}
	r := Result{Seed: seed, FinalTimeMS: m.engine.Now(), PendingEvents: m.engine.Pending(), Calls: m.orderedCalls, Events: m.engine.Log(), Services: make([]ServiceSnapshot, 0, len(config))}
	for _, c := range config {
		r.Services = append(r.Services, m.services[c.ID].stats)
	}
	for _, c := range r.Calls {
		if c.ParentID != "" {
			continue
		}
		switch c.Status {
		case Completed:
			r.SuccessfulRequests++
		case Failed, TimedOut, Cancelled:
			r.FailedRequests++
		default:
			r.IncompleteRequests++
		}
	}
	return r, nil
}

func (m *model) newCall(requestID, parentID, serviceID string, at simulation.Time) error {
	if len(m.orderedCalls) >= m.maxCalls {
		return fmt.Errorf("call limit reached")
	}
	c := &Call{ID: fmt.Sprintf("call-%d", len(m.orderedCalls)+1), RequestID: requestID, ParentID: parentID, ServiceID: serviceID, Status: Scheduled, ArrivalMS: at, pending: map[simulation.EventType]uint64{}}
	m.calls[c.ID] = c
	m.orderedCalls = append(m.orderedCalls, c)
	if parentID != "" {
		m.calls[parentID].childID = c.ID
	}
	return m.emit(c, at, simulation.RequestArrived)
}

func (m *model) emit(c *Call, at simulation.Time, kind simulation.EventType) error {
	ev, err := m.engine.ScheduleCall(at, kind, c.ServiceID, c.RequestID, c.ID)
	if err == nil {
		switch kind {
		case simulation.RequestArrived, simulation.RequestStarted, simulation.ServiceProcessingCompleted, simulation.RequestDeadlineReached, simulation.DependencyRetryReady:
			c.pending[kind] = ev.ID
		}
	}
	return err
}

func (m *model) start(s *service, c *Call) error {
	c.held = true
	c.Status = Processing
	now := m.engine.Now()
	c.StartMS = &now
	s.stats.Active++
	if s.stats.Active > s.stats.PeakActive {
		s.stats.PeakActive = s.stats.Active
	}
	return m.emit(c, now, simulation.RequestStarted)
}

func (m *model) arrive(s *service, c *Call) error {
	if reason := m.admit(s, c); reason != "" {
		return m.finish(c, reason)
	}
	if !s.stats.Available {
		s.stats.OutageRejected++
		return m.finish(c, "SERVICE_UNAVAILABLE")
	}
	if s.config.TimeoutMS > 0 {
		if s.config.TimeoutMS > simulation.Time(math.MaxInt64)-m.engine.Now() {
			return fmt.Errorf("timeout overflow")
		}
		if err := m.emit(c, m.engine.Now()+s.config.TimeoutMS, simulation.RequestDeadlineReached); err != nil {
			return err
		}
	}
	if s.stats.Active < s.config.Capacity {
		return m.start(s, c)
	}
	if len(s.queue) >= s.config.QueueCapacity {
		s.stats.Rejected++
		return m.finish(c, "QUEUE_FULL")
	}
	c.Status = Queued
	s.queue = append(s.queue, c)
	s.stats.QueueDepth = len(s.queue)
	if s.stats.QueueDepth > s.stats.PeakQueue {
		s.stats.PeakQueue = s.stats.QueueDepth
	}
	return m.emit(c, m.engine.Now(), simulation.RequestQueued)
}

func (m *model) process(s *service, c *Call) error {
	delay := s.config.ProcessingMS
	if s.config.JitterMS > 0 {
		n, err := m.engine.RandomInt(int(s.config.JitterMS) + 1)
		if err != nil {
			return err
		}
		delay += simulation.Time(n)
	}
	if s.stats.ExtraLatencyMS > simulation.Time(math.MaxInt64)-delay {
		return fmt.Errorf("latency overflow")
	}
	delay += s.stats.ExtraLatencyMS
	if delay > simulation.Time(math.MaxInt64)-m.engine.Now() {
		return fmt.Errorf("processing time overflow")
	}
	return m.emit(c, m.engine.Now()+delay, simulation.ServiceProcessingCompleted)
}

func (m *model) advanceDependency(s *service, c *Call) error {
	if c.nextDependency == len(s.config.Dependencies) {
		return m.finish(c, "")
	}
	c.nextDependency++
	c.attempt = 1
	c.Status = Waiting
	return m.dispatchDependency(c)
}

func (m *model) finish(c *Call, reason string) error {
	outcome := Completed
	if reason != "" {
		outcome = Failed
	}
	return m.finishAs(c, outcome, reason)
}

func (m *model) finishAs(c *Call, outcome Status, reason string) error {
	switch c.Status {
	case finishing, Completed, Failed, TimedOut, Cancelled:
		return nil
	}
	s := m.services[c.ServiceID]
	if c.Status == Queued {
		for i, q := range s.queue {
			if q == c {
				copy(s.queue[i:], s.queue[i+1:])
				s.queue[len(s.queue)-1] = nil
				s.queue = s.queue[:len(s.queue)-1]
				break
			}
		}
		s.stats.QueueDepth = len(s.queue)
	}
	c.Status = finishing
	c.FailureReason = reason
	c.outcome = outcome
	for _, kind := range []simulation.EventType{simulation.RequestArrived, simulation.RequestStarted, simulation.ServiceProcessingCompleted, simulation.RequestDeadlineReached, simulation.DependencyRetryReady} {
		if id, ok := c.pending[kind]; ok {
			m.engine.Cancel(id)
			delete(c.pending, kind)
		}
	}
	if c.childID != "" {
		child := m.calls[c.childID]
		c.childID = ""
		if err := m.finishAs(child, Cancelled, "PARENT_CANCELLED"); err != nil {
			return err
		}
	}
	kind := simulation.RequestCompleted
	switch outcome {
	case Failed:
		kind = simulation.RequestFailed
	case TimedOut:
		kind = simulation.RequestTimedOut
	case Cancelled:
		kind = simulation.RequestCancelled
	}
	return m.emit(c, m.engine.Now(), kind)
}

func (m *model) terminal(s *service, c *Call) error {
	if c.Status != finishing {
		return fmt.Errorf("unexpected terminal event for %s", c.ID)
	}
	now := m.engine.Now()
	c.EndMS = &now
	c.Status = c.outcome
	m.observeCircuit(s, c)
	if c.held {
		c.held = false
		s.stats.Active--
	}
	if s.stats.Available && s.stats.Active < s.config.Capacity && len(s.queue) > 0 {
		next := s.queue[0]
		s.queue[0] = nil
		s.queue = s.queue[1:]
		s.stats.QueueDepth = len(s.queue)
		if err := m.start(s, next); err != nil {
			return err
		}
	}
	if c.ParentID == "" {
		return nil
	}
	parent := m.calls[c.ParentID]
	if parent.Status != Waiting || parent.childID != c.ID {
		return nil
	}
	parent.childID = ""
	if c.Status != Completed {
		if retry, err := m.retry(parent, c); retry || err != nil {
			return err
		}
		logical := c.ServiceID
		if c.LogicalServiceID != "" {
			logical = c.LogicalServiceID
		}
		return m.finish(parent, "DEPENDENCY_FAILED: "+logical)
	}
	return m.advanceDependency(m.services[parent.ServiceID], parent)
}

func (m *model) handle(_ *simulation.Engine, event simulation.Event) error {
	if action, ok := m.controls[event.ID]; ok {
		return m.applyControl(action)
	}
	c, ok := m.calls[event.CallID]
	if !ok {
		return fmt.Errorf("unknown call: %s", event.CallID)
	}
	delete(c.pending, event.Type)
	s := m.services[c.ServiceID]
	switch event.Type {
	case simulation.RequestArrived:
		return m.arrive(s, c)
	case simulation.RequestQueued:
		return nil
	case simulation.RequestStarted:
		return m.process(s, c)
	case simulation.ServiceProcessingCompleted:
		if s.stats.FailureBPS > 0 {
			n, err := m.engine.RandomInt(10000)
			if err != nil {
				return err
			}
			if n < s.stats.FailureBPS {
				return m.finish(c, "PARTIAL_FAILURE")
			}
		}
		return m.advanceDependency(s, c)
	case simulation.DependencyRetryReady:
		if c.Status != Waiting || c.childID != "" {
			return fmt.Errorf("invalid retry state for %s", c.ID)
		}
		return m.dispatchDependency(c)
	case simulation.RequestDeadlineReached:
		return m.finishAs(c, TimedOut, "TIMEOUT")
	case simulation.RequestCompleted, simulation.RequestFailed, simulation.RequestTimedOut, simulation.RequestCancelled:
		return m.terminal(s, c)
	default:
		return fmt.Errorf("unsupported model event: %s", event.Type)
	}
}
