package simulation

import (
	"errors"
	"reflect"
	"testing"
)

func mustSchedule(
	t *testing.T,
	e *Engine,
	at Time,
	kind EventType,
) Event {
	t.Helper()

	event, err := e.Schedule(
		at,
		kind,
		"payment",
		"req-1",
	)

	if err != nil {
		t.Fatal(err)
	}

	return event
}

func TestEventOrdering(t *testing.T) {
	e := NewEngine(42)

	a := mustSchedule(t, e, 5000, ServiceRecovered)
	b := mustSchedule(t, e, 1000, RequestArrived)
	c := mustSchedule(t, e, 1000, RequestCompleted)
	d := mustSchedule(t, e, 2000, ServiceFailed)

	if err := e.RunUntil(5000, 10, nil); err != nil {
		t.Fatal(err)
	}

	want := []Event{b, c, d, a}

	if !reflect.DeepEqual(e.Log(), want) {
		t.Fatalf("log = %v, want %v", e.Log(), want)
	}

	if e.Now() != 5000 || e.Pending() != 0 {
		t.Fatalf(
			"time=%d pending=%d",
			e.Now(),
			e.Pending(),
		)
	}
}

func TestHorizonAndResume(t *testing.T) {
	e := NewEngine(1)

	mustSchedule(t, e, 10, RequestArrived)
	mustSchedule(t, e, 20, RequestCompleted)

	if err := e.RunUntil(15, 10, nil); err != nil {
		t.Fatal(err)
	}

	if e.Now() != 15 || e.Pending() != 1 || len(e.Log()) != 1 {
		t.Fatal("incorrect partial run")
	}

	if err := e.RunUntil(20, 10, nil); err != nil {
		t.Fatal(err)
	}

	if e.Now() != 20 || e.Pending() != 0 || len(e.Log()) != 2 {
		t.Fatal("incorrect resumed run")
	}
}

func TestHandlerSchedulesEvents(t *testing.T) {
	e := NewEngine(1)

	mustSchedule(t, e, 10, RequestArrived)

	err := e.RunUntil(30, 10, func(e *Engine, event Event) error {
		if event.Type == RequestArrived {
			_, err := e.Schedule(
				e.Now()+5,
				RequestCompleted,
				event.ServiceID,
				event.RequestID,
			)

			return err
		}

		return nil
	})

	if err != nil {
		t.Fatal(err)
	}

	events := e.Log()

	if len(events) != 2 ||
		events[1].Time != 15 ||
		events[1].Type != RequestCompleted {
		t.Fatalf("log=%v", events)
	}
}

func TestDeterministicReplay(t *testing.T) {
	run := func(seed int64) []Event {
		e := NewEngine(seed)

		for i := 0; i < 20; i++ {
			delay, err := e.RandomInt(1000)

			if err != nil {
				t.Fatal(err)
			}

			mustSchedule(
				t,
				e,
				Time(delay),
				RequestArrived,
			)
		}

		if err := e.RunUntil(1000, 20, nil); err != nil {
			t.Fatal(err)
		}

		return e.Log()
	}

	a := run(42)
	b := run(42)
	c := run(43)

	if !reflect.DeepEqual(a, b) {
		t.Fatal("same seed produced different logs")
	}

	if reflect.DeepEqual(a, c) {
		t.Fatal("different seeds produced identical test logs")
	}
}

func TestInvalidInputs(t *testing.T) {
	e := NewEngine(1)

	if _, err := e.Schedule(-1, RequestArrived, "payment", ""); err == nil {
		t.Fatal("accepted negative time")
	}

	if _, err := e.Schedule(0, "", "payment", ""); err == nil {
		t.Fatal("accepted empty type")
	}

	if _, err := e.Schedule(0, RequestArrived, "", ""); err == nil {
		t.Fatal("accepted empty service")
	}

	if _, err := e.RandomInt(0); err == nil {
		t.Fatal("accepted invalid random bound")
	}

	if err := e.RunUntil(10, 0, nil); err == nil {
		t.Fatal("accepted invalid budget")
	}

	if err := e.RunUntil(10, 1, nil); err != nil {
		t.Fatal(err)
	}

	if err := e.RunUntil(9, 1, nil); err == nil {
		t.Fatal("accepted backwards run")
	}

	if _, err := e.Schedule(9, RequestArrived, "payment", ""); err == nil {
		t.Fatal("accepted past event")
	}
}

func TestEventBudget(t *testing.T) {
	e := NewEngine(1)

	mustSchedule(t, e, 0, RequestArrived)

	loop := func(e *Engine, event Event) error {
		_, err := e.Schedule(
			e.Now(),
			event.Type,
			event.ServiceID,
			event.RequestID,
		)

		return err
	}

	err := e.RunUntil(100, 5, loop)

	if !errors.Is(err, ErrEventLimit) {
		t.Fatalf("err=%v", err)
	}

	if len(e.Log()) != 5 || e.Now() != 0 || e.Pending() != 1 {
		t.Fatal("incorrect budget state")
	}

	if err := e.RunUntil(100, 1, nil); err != nil {
		t.Fatal(err)
	}

	if len(e.Log()) != 6 || e.Pending() != 0 || e.Now() != 100 {
		t.Fatal("incorrect resumed state")
	}
}

func TestLogIsolation(t *testing.T) {
	e := NewEngine(1)

	mustSchedule(t, e, 1, RequestArrived)

	if err := e.RunUntil(1, 1, nil); err != nil {
		t.Fatal(err)
	}

	copyLog := e.Log()
	copyLog[0].ServiceID = "changed"

	if e.Log()[0].ServiceID != "payment" {
		t.Fatal("log was modified externally")
	}
}

func TestHandlerErrorHaltsEngine(t *testing.T) {
	e := NewEngine(1)

	mustSchedule(t, e, 1, RequestArrived)
	mustSchedule(t, e, 2, RequestCompleted)

	cause := errors.New("handler failure")

	err := e.RunUntil(10, 10, func(*Engine, Event) error {
		return cause
	})

	if !errors.Is(err, cause) {
		t.Fatalf("err=%v", err)
	}

	if e.Now() != 1 || e.Pending() != 1 || len(e.Log()) != 1 {
		t.Fatal("incorrect halted state")
	}

	if err := e.RunUntil(10, 10, nil); err == nil {
		t.Fatal("halted engine restarted")
	}

	if _, err := e.Schedule(3, RequestArrived, "payment", ""); err == nil {
		t.Fatal("halted engine accepted event")
	}
}

func TestNestedRunRejected(t *testing.T) {
	e := NewEngine(1)

	mustSchedule(t, e, 1, RequestArrived)

	err := e.RunUntil(2, 1, func(e *Engine, _ Event) error {
		if err := e.RunUntil(2, 1, nil); err == nil {
			t.Fatal("nested run accepted")
		}

		return nil
	})

	if err != nil {
		t.Fatal(err)
	}
}
