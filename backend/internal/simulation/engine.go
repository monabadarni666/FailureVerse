package simulation

import (
	"errors"
	"fmt"
	"math/rand"
)

var ErrEventLimit = errors.New("simulation event limit reached")

type Handler func(*Engine, Event) error

// Engine is single-threaded. Use NewEngine to construct it.
type Engine struct {
	clock     virtualClock
	scheduler scheduler
	random    *rand.Rand
	nextID    uint64
	log       []Event
	running   bool
	halted    bool
}

func NewEngine(seed int64) *Engine { return &Engine{random: rand.New(rand.NewSource(seed))} }
func (e *Engine) Now() Time        { return e.clock.now }
func (e *Engine) Pending() int     { return e.scheduler.len() }
func (e *Engine) Log() []Event     { return append([]Event(nil), e.log...) }
func (e *Engine) RandomInt(n int) (int, error) {
	if n <= 0 {
		return 0, errors.New("random bound must be positive")
	}
	return e.random.Intn(n), nil
}

// Schedule preserves the Phase 2 API for events without a service-call ID.
func (e *Engine) Schedule(at Time, kind EventType, serviceID, requestID string) (Event, error) {
	return e.ScheduleCall(at, kind, serviceID, requestID, "")
}

// ScheduleCall distinguishes a logical request from an individual service call.
func (e *Engine) ScheduleCall(at Time, kind EventType, serviceID, requestID, callID string) (Event, error) {
	if e.halted {
		return Event{}, errors.New("engine is halted")
	}
	if at < e.Now() {
		return Event{}, errors.New("cannot schedule an event in the past")
	}
	if kind == "" || serviceID == "" {
		return Event{}, errors.New("event type and service ID are required")
	}
	if e.nextID == ^uint64(0) {
		return Event{}, errors.New("event ID space exhausted")
	}
	e.nextID++
	event := Event{ID: e.nextID, Time: at, Type: kind, ServiceID: serviceID, RequestID: requestID, CallID: callID}
	e.scheduler.add(event)
	return event, nil
}

// RunUntil processes events at or before until. On success, time advances
// to until. On budget exhaustion, it can resume from the last event time.
// A handler error halts the engine; the failed dispatch remains in the log.
func (e *Engine) RunUntil(until Time, maxEvents int, handle Handler) error {
	if e.halted {
		return errors.New("engine is halted")
	}
	if e.running {
		return errors.New("nested simulation execution is not allowed")
	}
	if until < e.Now() {
		return errors.New("cannot run backwards in time")
	}
	if maxEvents <= 0 {
		return errors.New("event limit must be positive")
	}
	e.running = true
	defer func() { e.running = false }()
	processed := 0
	for {
		next, ok := e.scheduler.peek()
		if !ok || next.Time > until {
			e.clock.advance(until)
			return nil
		}
		if processed == maxEvents {
			return ErrEventLimit
		}
		event := e.scheduler.next()
		e.clock.advance(event.Time)
		e.log = append(e.log, event)
		processed++
		if handle != nil {
			if err := handle(e, event); err != nil {
				e.halted = true
				return fmt.Errorf("handle event %d: %w", event.ID, err)
			}
		}
	}
}
