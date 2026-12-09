package simulation

import "container/heap"

type eventHeap []Event

func (q eventHeap) Len() int {
	return len(q)
}

func (q eventHeap) Less(i, j int) bool {
	if q[i].Time == q[j].Time {
		return q[i].ID < q[j].ID
	}

	return q[i].Time < q[j].Time
}

func (q eventHeap) Swap(i, j int) {
	q[i], q[j] = q[j], q[i]
}

func (q *eventHeap) Push(value any) {
	*q = append(*q, value.(Event))
}

func (q *eventHeap) Pop() any {
	old := *q
	last := len(old) - 1
	value := old[last]

	old[last] = Event{}
	*q = old[:last]

	return value
}

type scheduler struct {
	queue eventHeap
}

func (s *scheduler) add(event Event) {
	heap.Push(&s.queue, event)
}

func (s *scheduler) next() Event {
	return heap.Pop(&s.queue).(Event)
}

func (s *scheduler) peek() (Event, bool) {
	if len(s.queue) == 0 {
		return Event{}, false
	}

	return s.queue[0], true
}

func (s *scheduler) len() int {
	return s.queue.Len()
}
