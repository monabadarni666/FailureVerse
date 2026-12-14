package platform

import (
	"encoding/json"
	"net/http"

	"github.com/monabadarni666/FailureVerse/backend/internal/intelligence"
	"github.com/monabadarni666/FailureVerse/backend/internal/metrics"
	"github.com/monabadarni666/FailureVerse/backend/internal/system"
)

// intelligenceRoute is routed by the existing handler, sharing its timeout,
// storage and single-simulation concurrency limit.
func (h *handler) intelligenceRoute(w http.ResponseWriter, r *http.Request, parts []string) {
	if len(parts) == 1 && parts[0] == "lab" {
		if !allowed(w, r, "POST") {
			return
		}
		var in intelligence.LabReport
		if !decode(w, r, &in) {
			return
		}
		result, err := intelligence.AnalyzeLab(in)
		if err != nil {
			problem(w, 422, err.Error())
			return
		}
		reply(w, 200, result)
		return
	}
	if len(parts) < 1 || len(parts) > 2 || (len(parts) == 2 && parts[1] != "evaluate") {
		problem(w, 404, "route not found")
		return
	}
	if len(parts) == 1 {
		if !allowed(w, r, "GET") {
			return
		}
	} else {
		if !allowed(w, r, "POST") {
			return
		}
	}
	id, err := parseID(parts[0])
	if err != nil {
		problem(w, 400, err.Error())
		return
	}
	var change intelligence.Change
	if len(parts) == 2 {
		var in struct {
			Kind   string `json:"kind"`
			Target string `json:"target"`
			Value  *int   `json:"value"`
		}
		if !decode(w, r, &in) {
			return
		}
		change.Kind, change.Target = in.Kind, in.Target
		switch in.Kind {
		case "capacity", "queue", "timeout", "rate":
			if in.Value == nil {
				problem(w, 400, "numeric change requires an explicit value")
				return
			}
		}
		if in.Value != nil {
			change.Value = *in.Value
		}
	}
	run, err := h.store.Run(r.Context(), id)
	if err != nil {
		storeError(w, err)
		return
	}
	if len(parts) == 1 {
		result, err := intelligence.Analyze(run.Configuration, run.Metrics, run.ID, run.Seed)
		if err != nil {
			problem(w, 422, "stored run cannot be analyzed: "+err.Error())
			return
		}
		reply(w, 200, result)
		return
	}
	var snapshot struct {
		Services      []system.ServiceConfig `json:"services"`
		Scenario      ScenarioInput          `json:"scenario"`
		EngineVersion string                 `json:"engine_version"`
	}
	if err = json.Unmarshal(run.Configuration, &snapshot); err != nil || snapshot.EngineVersion != "phase-7" {
		problem(w, 422, "unsupported stored engine version")
		return
	}
	proposed, err := intelligence.Apply(run.Configuration, change)
	if err != nil {
		problem(w, 422, err.Error())
		return
	}
	// Decode into a fresh struct, not the old snapshot (omitted fields must not leak).
	var variant struct {
		Services []system.ServiceConfig `json:"services"`
		Scenario ScenarioInput          `json:"scenario"`
	}
	if err = json.Unmarshal(proposed, &variant); err != nil {
		problem(w, 422, "invalid proposed configuration")
		return
	}
	p := Project{ProjectInput: ProjectInput{Name: "What-if", Services: variant.Services}}
	if err = checkProject(p.ProjectInput); err != nil {
		problem(w, 422, err.Error())
		return
	}
	if err = checkScenario(p, variant.Scenario); err != nil {
		problem(w, 422, err.Error())
		return
	}
	select {
	case h.slots <- struct{}{}:
		defer func() { <-h.slots }()
	default:
		problem(w, 429, "simulation capacity busy; retry later")
		return
	}
	if r.Context().Err() != nil {
		return
	}
	result, err := system.SimulateScenario(variant.Services, variant.Scenario.Configuration, run.Seed, variant.Scenario.HorizonMS, variant.Scenario.MaxEvents)
	if err != nil {
		problem(w, 422, "what-if simulation failed: "+err.Error())
		return
	}
	report, err := metrics.Build(variant.Services, result)
	if err != nil {
		problem(w, 500, "what-if metrics failed")
		return
	}
	if r.Context().Err() != nil {
		return
	}
	// Read-only: never mutate a stored project/scenario/run or inject a real fault.
	reply(w, 200, map[string]any{"run_id": run.ID, "seed": run.Seed, "change": change, "baseline": run.Metrics, "variant": report, "configuration": proposed, "persisted": false})
}
