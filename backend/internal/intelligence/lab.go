package intelligence

import (
	"errors"
	"fmt"
	"math"
)

// LabReport is a deliberately narrow projection of a Phase 10 analysis.json.
// It is user-imported evidence, not a live or cryptographically verified trace.
type LabReport struct {
	SchemaVersion int       `json:"schema_version"`
	TraceCount    int       `json:"trace_count"`
	SpanCount     int       `json:"span_count"`
	Cases         []LabCase `json:"cases"`
}
type LabCase struct {
	Case          string   `json:"case"`
	Requests      int      `json:"requests"`
	Spans         int      `json:"spans"`
	FailedPayment int      `json:"failed_payment_attempts"`
	ExtraAttempts int      `json:"extra_attempts"`
	ClientP95     *float64 `json:"p95_payment_call_ms"`
	ServerP95     *float64 `json:"p95_payment_server_ms"`
	Metrics       struct {
		SuccessRate *float64 `json:"success_rate"`
		P95         *float64 `json:"p95_success_ms"`
	} `json:"metrics"`
}
type LabFinding struct {
	Title          string `json:"title"`
	Evidence       string `json:"evidence"`
	Recommendation string `json:"recommendation"`
}

func AnalyzeLab(r LabReport) ([]LabFinding, error) {
	if r.SchemaVersion != 1 || r.TraceCount != 96 || r.SpanCount < 96 || len(r.Cases) != 4 {
		return nil, errors.New("expected a Phase 10 four-case, 96-trace report")
	}
	by := map[string]LabCase{}
	spans := 0
	valid := func(x *float64) bool {
		return x != nil && !math.IsNaN(*x) && !math.IsInf(*x, 0) && *x >= 0 && *x <= 1e9
	}
	for _, c := range r.Cases {
		if _, ok := by[c.Case]; ok || c.Requests != 24 || c.Spans < 24 || c.FailedPayment < 0 || c.ExtraAttempts < 0 || c.FailedPayment > c.Spans || c.ExtraAttempts > c.Spans || !valid(c.Metrics.SuccessRate) || *c.Metrics.SuccessRate > 1 || !valid(c.Metrics.P95) || !valid(c.ClientP95) || !valid(c.ServerP95) {
			return nil, errors.New("invalid lab case")
		}
		by[c.Case] = c
		spans += c.Spans
	}
	if spans != r.SpanCount {
		return nil, errors.New("span count mismatch")
	}
	for _, k := range []string{"baseline", "outage", "latency", "outage_retry"} {
		if _, ok := by[k]; !ok {
			return nil, errors.New("missing lab case")
		}
	}
	b, o, l, t := by["baseline"], by["outage"], by["latency"], by["outage_retry"]
	return []LabFinding{
		{"Dependency outage impact", fmt.Sprintf("Payment calls failed %d times during outage; request success %.1f%% → %.1f%%.", o.FailedPayment, 100**b.Metrics.SuccessRate, 100**o.Metrics.SuccessRate), "Investigate independent dependency redundancy and graceful degradation. Test in simulation before deployment."},
		{"Client versus server latency", fmt.Sprintf("Payment client P95 %.2f → %.2f ms; server P95 %.2f → %.2f ms.", *b.ClientP95, *l.ClientP95, *b.ServerP95, *l.ServerP95), "Inspect proxy/network/scheduling overhead; client duration is not pure network latency. Compare repeated runs."},
		{"Retry trade-off", fmt.Sprintf("Outage success %.1f%% → %.1f%% with retry; successful request P95 %.2f → %.2f ms; %d extra attempts.", 100**o.Metrics.SuccessRate, 100**t.Metrics.SuccessRate, *o.Metrics.P95, *t.Metrics.P95, t.ExtraAttempts), "Evaluate bounded retry and backoff for idempotent operations; compare amplification, latency and reliability."},
	}, nil
}
