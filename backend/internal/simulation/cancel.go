package simulation

import "container/heap"

// Cancel removes a pending event by ID. Dispatched or unknown IDs return false.
// The linear scan is intentional until an indexed heap is needed.
func (e *Engine) Cancel(id uint64) bool {
	for i, event := range e.scheduler.queue {
		if event.ID == id {
			heap.Remove(&e.scheduler.queue, i)
			return true
		}
	}
	return false
}
