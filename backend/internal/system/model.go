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
	finishing  Status = "FINISHING"
)

type Call struct {
	ID             string           `json:"id"`
	RequestID      string           `json:"request_id"`
	ParentID       string           `json:"parent_id,omitempty"`
	ServiceID      string           `json:"service_id"`
	Status         Status           `json:"status"`
	ArrivalMS      simulation.Time  `json:"arrival_ms"`
	StartMS        *simulation.Time `json:"start_ms,omitempty"`
	EndMS          *simulation.Time `json:"end_ms,omitempty"`
	FailureReason  string           `json:"failure_reason,omitempty"`
	held           bool
	nextDependency int
}

type ServiceSnapshot struct {
	ID         string `json:"id"`
	Active     int    `json:"active"`
	QueueDepth int    `json:"queue_depth"`
	PeakActive int    `json:"peak_active"`
	PeakQueue  int    `json:"peak_queue"`
	Rejected   int    `json:"rejected"`
}

type service struct {
	config ServiceConfig
	stats  ServiceSnapshot
	queue  []*Call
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
}

// Simulate runs a fresh, isolated model. Results are returned only on success.
// A horizon can leave requests incomplete; this is not a request failure.
func Simulate(config []ServiceConfig, w Workload, seed int64, horizon simulation.Time, maxEvents int) (Result, error) {
	if err := validate(config, w, horizon, maxEvents); err != nil {
		return Result{}, err
	}
	m := &model{engine: simulation.NewEngine(seed), services: map[string]*service{}, calls: map[string]*Call{}, maxCalls: maxEvents}
	for _, c := range config {
		m.services[c.ID] = &service{config: c, stats: ServiceSnapshot{ID: c.ID}}
	}
	for i := 0; i < w.Count; i++ {
		id := fmt.Sprintf("req-%d", i+1)
		at := w.StartMS + simulation.Time(i)*w.IntervalMS
		if err := m.newCall(id, "", w.EntryService, at); err != nil {
			return Result{}, err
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
		case Failed:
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
	c := &Call{ID: fmt.Sprintf("call-%d", len(m.orderedCalls)+1), RequestID: requestID, ParentID: parentID, ServiceID: serviceID, Status: Scheduled, ArrivalMS: at}
	m.calls[c.ID] = c
	m.orderedCalls = append(m.orderedCalls, c)
	return m.emit(c, at, simulation.RequestArrived)
}

func (m *model) emit(c *Call, at simulation.Time, kind simulation.EventType) error {
	_, err := m.engine.ScheduleCall(at, kind, c.ServiceID, c.RequestID, c.ID)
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
	if delay > simulation.Time(math.MaxInt64)-m.engine.Now() {
		return fmt.Errorf("processing time overflow")
	}
	return m.emit(c, m.engine.Now()+delay, simulation.ServiceProcessingCompleted)
}

func (m *model) advanceDependency(s *service, c *Call) error {
	if c.nextDependency == len(s.config.Dependencies) {
		return m.finish(c, "")
	}
	d := s.config.Dependencies[c.nextDependency]
	c.nextDependency++
	c.Status = Waiting
	return m.newCall(c.RequestID, c.ID, d, m.engine.Now())
}

func (m *model) finish(c *Call, reason string) error {
	c.Status = finishing
	c.FailureReason = reason
	kind := simulation.RequestCompleted
	if reason != "" {
		kind = simulation.RequestFailed
	}
	return m.emit(c, m.engine.Now(), kind)
}

func (m *model) terminal(s *service, c *Call, success bool) error {
	now := m.engine.Now()
	c.EndMS = &now
	if success {
		c.Status = Completed
	} else {
		c.Status = Failed
	}
	if c.held {
		c.held = false
		s.stats.Active--
		if len(s.queue) > 0 {
			next := s.queue[0]
			s.queue[0] = nil
			s.queue = s.queue[1:]
			s.stats.QueueDepth = len(s.queue)
			if err := m.start(s, next); err != nil {
				return err
			}
		}
	}
	if c.ParentID == "" {
		return nil
	}
	parent := m.calls[c.ParentID]
	if !success {
		return m.finish(parent, "DEPENDENCY_FAILED: "+c.ServiceID)
	}
	return m.advanceDependency(m.services[parent.ServiceID], parent)
}

func (m *model) handle(_ *simulation.Engine, event simulation.Event) error {
	c, ok := m.calls[event.CallID]
	if !ok {
		return fmt.Errorf("unknown call: %s", event.CallID)
	}
	s := m.services[c.ServiceID]
	switch event.Type {
	case simulation.RequestArrived:
		return m.arrive(s, c)
	case simulation.RequestQueued:
		return nil // records the transition already applied at arrival
	case simulation.RequestStarted:
		return m.process(s, c)
	case simulation.ServiceProcessingCompleted:
		return m.advanceDependency(s, c)
	case simulation.RequestCompleted:
		return m.terminal(s, c, true)
	case simulation.RequestFailed:
		return m.terminal(s, c, false)
	default:
		return fmt.Errorf("unsupported model event: %s", event.Type)
	}
}
