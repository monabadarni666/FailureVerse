package simulation

type EventType string

const (
	RequestArrived   EventType = "REQUEST_ARRIVED"
	RequestCompleted EventType = "REQUEST_COMPLETED"
	RequestTimedOut  EventType = "REQUEST_TIMED_OUT"
	ServiceFailed    EventType = "SERVICE_FAILED"
	ServiceRecovered EventType = "SERVICE_RECOVERED"
)

type Event struct {
	ID        uint64    `json:"id"`
	Time      Time      `json:"time_ms"`
	Type      EventType `json:"type"`
	ServiceID string    `json:"service_id"`
	RequestID string    `json:"request_id,omitempty"`
}
