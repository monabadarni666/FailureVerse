package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/monabadarni666/FailureVerse/backend/internal/metrics"
	"github.com/monabadarni666/FailureVerse/backend/internal/simulation"
	"github.com/monabadarni666/FailureVerse/backend/internal/system"
)

const maxBody = 256 << 10
const maxTime = 86400000

type handler struct {
	store Store
	slots chan struct{}
}

func NewHandler(store Store) http.Handler {
	return &handler{store: store, slots: make(chan struct{}, 1)}
}
func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode response: %v", err)
	}
}
func problem(w http.ResponseWriter, status int, msg string) {
	reply(w, status, map[string]string{"error": msg})
}
func storeError(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrNotFound) {
		problem(w, 404, "resource not found")
		return
	}
	log.Printf("storage error: %v", err)
	problem(w, 500, "storage operation failed")
}
func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	err := d.Decode(dst)
	if err == nil {
		var extra any
		err = d.Decode(&extra)
		if err == io.EOF {
			return true
		}
		if err == nil {
			err = errors.New("multiple JSON values")
		}
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		problem(w, 413, "request body too large")
	} else {
		problem(w, 400, "invalid JSON: "+err.Error())
	}
	return false
}
func allowed(w http.ResponseWriter, r *http.Request, methods ...string) bool {
	for _, m := range methods {
		if r.Method == m {
			return true
		}
	}
	w.Header().Set("Allow", strings.Join(methods, ", "))
	problem(w, 405, "method not allowed")
	return false
}
func parseID(s string) (int64, error) {
	n, e := strconv.ParseInt(s, 10, 64)
	if e != nil || n <= 0 {
		return 0, errors.New("invalid positive ID")
	}
	return n, nil
}
func page(r *http.Request) (int64, int, error) {
	var after int64
	limit := 20
	var e error
	if s := r.URL.Query().Get("after_id"); s != "" {
		after, e = strconv.ParseInt(s, 10, 64)
		if e != nil || after < 0 {
			return 0, 0, errors.New("invalid after_id")
		}
	}
	if s := r.URL.Query().Get("limit"); s != "" {
		limit, e = strconv.Atoi(s)
		if e != nil || limit < 1 || limit > 50 {
			return 0, 0, errors.New("limit must be 1..50")
		}
	}
	return after, limit, nil
}
func nameOK(s string) bool {
	return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= 120 && !strings.ContainsRune(s, 0)
}
func timeOK(t simulation.Time) bool { return t >= 0 && t <= maxTime }
func checkProject(v ProjectInput) error {
	if !nameOK(v.Name) || utf8.RuneCountInString(v.Description) > 2000 || strings.ContainsRune(v.Description, 0) || len(v.Services) < 1 || len(v.Services) > 64 {
		return errors.New("invalid project name, description or service count (1..64)")
	}
	for _, s := range v.Services {
		if !nameOK(s.ID) || s.Capacity > 1000 || s.QueueCapacity > 1000 || !timeOK(s.ProcessingMS) || !timeOK(s.JitterMS) || !timeOK(s.TimeoutMS) || len(s.Dependencies) > 64 {
			return errors.New("service exceeds API limits")
		}
		if p := s.Retry; p != nil && (!timeOK(p.BaseDelayMS) || !timeOK(p.MaxDelayMS) || !timeOK(p.JitterMS)) {
			return errors.New("retry delay exceeds API limits")
		}
		if p := s.Circuit; p != nil && (!timeOK(p.OpenMS) || p.FailureThreshold > 10000) {
			return errors.New("circuit policy exceeds API limits")
		}
		if p := s.RateLimit; p != nil && (!timeOK(p.WindowMS) || p.MaxCalls > 10000) {
			return errors.New("rate policy exceeds API limits")
		}
	}
	return system.ValidateScenario(v.Services, system.Scenario{Workload: system.Workload{EntryService: v.Services[0].ID, Count: 1}}, 1, 10000)
}
func checkScenario(p Project, v ScenarioInput) error {
	if !nameOK(v.Name) || v.HorizonMS < 1 || v.HorizonMS > maxTime || v.MaxEvents < 1 || v.MaxEvents > 10000 {
		return errors.New("invalid scenario name, horizon or event budget")
	}
	s := v.Configuration
	if len(s.Faults) > 100 || len(s.TrafficSpikes) > 50 || len(s.ReplicaGroups) > 64 {
		return errors.New("scenario exceeds API limits")
	}
	for _, f := range s.Faults {
		if !timeOK(f.StartMS) || !timeOK(f.DurationMS) || !timeOK(f.ExtraLatencyMS) {
			return errors.New("fault time exceeds API limits")
		}
	}
	total := 0
	for _, w := range append([]system.Workload{s.Workload}, s.TrafficSpikes...) {
		if w.Count < 1 || w.Count > 1000 || !timeOK(w.StartMS) || !timeOK(w.IntervalMS) {
			return errors.New("invalid workload or API workload limits exceeded")
		}
		total += w.Count
		if total > 1000 {
			return errors.New("maximum total workload is 1000")
		}
	}
	return system.ValidateScenario(p.Services, s, v.HorizonMS, v.MaxEvents)
}
func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	if r.URL.Path == "/" {
		if allowed(w, r, "GET") {
			reply(w, 200, map[string]string{"name": "FailureVerse", "api": "v1"})
		}
		return
	}
	if r.URL.Path == "/health" {
		if allowed(w, r, "GET") {
			if err := h.store.Ping(ctx); err != nil {
				problem(w, 503, "database unavailable")
			} else {
				reply(w, 200, map[string]string{"status": "ok", "service": "failureverse-platform", "database": "ok"})
			}
		}
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/api/v1/") {
		problem(w, 404, "route not found")
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/"), "/")
	resource := parts[0]
	if resource == "lab" {
		h.labWorkspaceRoute(w, r, parts[1:])
		return
	}
	if resource == "intelligence" {
		h.intelligenceRoute(w, r, parts[1:])
		return
	}
	if resource != "projects" && resource != "scenarios" && resource != "simulations" {
		problem(w, 404, "route not found")
		return
	}
	if len(parts) == 1 {
		if !allowed(w, r, "GET", "POST") {
			return
		}
		if r.Method == "GET" {
			after, limit, err := page(r)
			if err != nil {
				problem(w, 400, err.Error())
				return
			}
			var out any
			switch resource {
			case "projects":
				out, err = h.store.Projects(ctx, after, limit)
			case "scenarios":
				out, err = h.store.Scenarios(ctx, after, limit)
			case "simulations":
				out, err = h.store.Runs(ctx, after, limit)
			}
			if err != nil {
				storeError(w, err)
				return
			}
			reply(w, 200, out)
			return
		}
		switch resource {
		case "projects":
			var in ProjectInput
			if !decode(w, r, &in) {
				return
			}
			in.Name = strings.TrimSpace(in.Name)
			if err := checkProject(in); err != nil {
				problem(w, 400, err.Error())
				return
			}
			p, err := h.store.CreateProject(ctx, in)
			if err != nil {
				storeError(w, err)
				return
			}
			created(w, resource, p.ID, p)
		case "scenarios":
			var in ScenarioInput
			if !decode(w, r, &in) {
				return
			}
			in.Name = strings.TrimSpace(in.Name)
			if in.ProjectID <= 0 {
				problem(w, 400, "invalid project_id")
				return
			}
			p, err := h.store.Project(ctx, in.ProjectID)
			if err != nil {
				storeError(w, err)
				return
			}
			if err = checkScenario(p, in); err != nil {
				problem(w, 400, err.Error())
				return
			}
			s, err := h.store.CreateScenario(ctx, in)
			if err != nil {
				storeError(w, err)
				return
			}
			created(w, resource, s.ID, s)
		case "simulations":
			h.run(w, r)
		}
		return
	}
	if len(parts) > 3 {
		problem(w, 404, "route not found")
		return
	}
	if len(parts) == 3 && !((resource == "projects" && parts[2] == "services") || (resource == "simulations" && (parts[2] == "metrics" || parts[2] == "events" || parts[2] == "result"))) {
		problem(w, 404, "route not found")
		return
	}
	if !allowed(w, r, "GET") {
		return
	}
	id, err := parseID(parts[1])
	if err != nil {
		problem(w, 400, err.Error())
		return
	}
	var out any
	switch resource {
	case "projects":
		var p Project
		p, err = h.store.Project(ctx, id)
		out = p
		if len(parts) == 3 {
			out = p.Services
		}
	case "scenarios":
		out, err = h.store.Scenario(ctx, id)
	case "simulations":
		var v Run
		v, err = h.store.Run(ctx, id)
		out = v
		if err == nil && len(parts) == 3 {
			switch parts[2] {
			case "metrics":
				out = v.Metrics
			case "result":
				out = v.Raw
			case "events":
				var result system.Result
				if e := json.Unmarshal(v.Raw, &result); e != nil {
					err = e
				} else {
					if result.Events == nil {
						result.Events = []simulation.Event{}
					}
					out = result.Events
				}
			}
		}
	}
	if err != nil {
		storeError(w, err)
		return
	}
	reply(w, 200, out)
}
func created(w http.ResponseWriter, resource string, id int64, v any) {
	w.Header().Set("Location", fmt.Sprintf("/api/v1/%s/%d", resource, id))
	reply(w, 201, v)
}
func (h *handler) run(w http.ResponseWriter, r *http.Request) {
	var in RunInput
	if !decode(w, r, &in) {
		return
	}
	if in.ScenarioID <= 0 {
		problem(w, 400, "invalid scenario_id")
		return
	}
	select {
	case h.slots <- struct{}{}:
		defer func() { <-h.slots }()
	default:
		problem(w, 429, "simulation capacity busy; retry later")
		return
	}
	ctx := r.Context()
	s, err := h.store.Scenario(ctx, in.ScenarioID)
	if err != nil {
		storeError(w, err)
		return
	}
	p, err := h.store.Project(ctx, s.ProjectID)
	if err != nil {
		storeError(w, err)
		return
	}
	if err = checkProject(p.ProjectInput); err != nil {
		problem(w, 422, "stored project configuration invalid")
		return
	}
	if err = checkScenario(p, s.ScenarioInput); err != nil {
		problem(w, 422, "stored scenario configuration invalid")
		return
	}
	result, err := system.SimulateScenario(p.Services, s.Configuration, in.Seed, s.HorizonMS, s.MaxEvents)
	if err != nil {
		problem(w, 422, "simulation failed: "+err.Error())
		return
	}
	report, err := metrics.Build(p.Services, result)
	if err != nil {
		log.Printf("metrics error: %v", err)
		problem(w, 500, "metrics calculation failed")
		return
	}
	snapshot := struct {
		Services      []system.ServiceConfig `json:"services"`
		Scenario      ScenarioInput          `json:"scenario"`
		EngineVersion string                 `json:"engine_version"`
	}{p.Services, s.ScenarioInput, "phase-7"}
	cfg, err := json.Marshal(snapshot)
	if err != nil {
		problem(w, 500, "configuration encoding failed")
		return
	}
	m, err := json.Marshal(report)
	if err != nil {
		problem(w, 500, "metrics encoding failed")
		return
	}
	raw, err := json.Marshal(result)
	if err != nil {
		problem(w, 500, "result encoding failed")
		return
	}
	if ctx.Err() != nil {
		return
	}
	v, err := h.store.CreateRun(ctx, Run{RunInput: in, Configuration: cfg, Metrics: m, Raw: raw})
	if err != nil {
		storeError(w, err)
		return
	}
	created(w, "simulations", v.ID, v)
}
