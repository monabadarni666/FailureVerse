package simulation

import "testing"

func TestCancelPendingEvent(t *testing.T) {
	e := NewEngine(42)
	a, _ := e.Schedule(10, RequestArrived, "a", "")
	b, _ := e.Schedule(5, RequestArrived, "a", "")
	c, _ := e.Schedule(20, RequestArrived, "a", "")
	if !e.Cancel(a.ID) || e.Cancel(a.ID) || e.Pending() != 2 {
		t.Fatal("cancel failed")
	}
	if err := e.RunUntil(30, 2, nil); err != nil {
		t.Fatal(err)
	}
	log := e.Log()
	if len(log) != 2 || log[0].ID != b.ID || log[1].ID != c.ID || e.Cancel(b.ID) {
		t.Fatal("incorrect remaining order")
	}
}
