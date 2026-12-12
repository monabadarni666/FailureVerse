package simulation

type EventType string

const (
	RequestArrived             EventType = "REQUEST_ARRIVED"
	RequestQueued              EventType = "REQUEST_QUEUED"
	RequestStarted             EventType = "REQUEST_STARTED"
	ServiceProcessingCompleted EventType = "SERVICE_PROCESSING_COMPLETED"
	RequestCompleted           EventType = "REQUEST_COMPLETED"
	RequestFailed              EventType = "REQUEST_FAILED"
	RequestTimedOut            EventType = "REQUEST_TIMED_OUT"
	ServiceFailed              EventType = "SERVICE_FAILED"
	ServiceRecovered           EventType = "SERVICE_RECOVERED"
	RequestDeadlineReached     EventType = "REQUEST_DEADLINE_REACHED"
	RequestCancelled           EventType = "REQUEST_CANCELLED"
	LatencyStarted             EventType = "LATENCY_STARTED"
	LatencyEnded               EventType = "LATENCY_ENDED"
	PartialFailureStarted      EventType = "PARTIAL_FAILURE_STARTED"
	PartialFailureEnded        EventType = "PARTIAL_FAILURE_ENDED"
	DependencyRetryReady       EventType = "DEPENDENCY_RETRY_READY"
	TrafficSpikeStarted        EventType = "TRAFFIC_SPIKE_STARTED"
)

type Event struct {
	ID        uint64    `json:"id"`
	Time      Time      `json:"time_ms"`
	Type      EventType `json:"type"`
	ServiceID string    `json:"service_id"`
	RequestID string    `json:"request_id,omitempty"`
	CallID    string    `json:"call_id,omitempty"`
}
