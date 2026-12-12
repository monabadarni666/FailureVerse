package simulation

import "testing"

func TestScheduleCallIdentity(t *testing.T) {
	e := NewEngine(42)
	legacy, err := e.Schedule(10, RequestArrived, "gateway", "req-1")
	if err != nil || legacy.CallID != "" {
		t.Fatalf("legacy=%+v err=%v", legacy, err)
	}
	call, err := e.ScheduleCall(10, RequestArrived, "payment", "req-1", "call-2")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.RunUntil(10, 2, nil); err != nil {
		t.Fatal(err)
	}
	events := e.Log()
	if len(events) != 2 || events[0] != legacy || events[1] != call || call.CallID != "call-2" || call.RequestID != "req-1" {
		t.Fatalf("events=%+v", events)
	}
}
