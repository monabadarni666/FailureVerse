package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/monabadarni666/FailureVerse/backend/internal/metrics"
	"github.com/monabadarni666/FailureVerse/backend/internal/simulation"
	"github.com/monabadarni666/FailureVerse/backend/internal/system"
)

type memoryStore struct {
	p       []Project
	s       []Scenario
	r       []Run
	pingErr error
}

func (m *memoryStore) Ping(context.Context) error { return m.pingErr }
func (m *memoryStore) CreateProject(_ context.Context, v ProjectInput) (Project, error) {
	p := Project{ID: int64(len(m.p) + 1), ProjectInput: v, CreatedAt: time.Unix(1, 0)}
	m.p = append(m.p, p)
	return p, nil
}
func (m *memoryStore) Project(_ context.Context, id int64) (Project, error) {
	for _, v := range m.p {
		if v.ID == id {
			return v, nil
		}
	}
	return Project{}, ErrNotFound
}
func (m *memoryStore) Projects(_ context.Context, after int64, limit int) ([]Project, error) {
	out := []Project{}
	for _, v := range m.p {
		if v.ID > after && len(out) < limit {
			out = append(out, v)
		}
	}
	return out, nil
}
func (m *memoryStore) CreateScenario(_ context.Context, v ScenarioInput) (Scenario, error) {
	s := Scenario{ID: int64(len(m.s) + 1), ScenarioInput: v, CreatedAt: time.Unix(1, 0)}
	m.s = append(m.s, s)
	return s, nil
}
func (m *memoryStore) Scenario(_ context.Context, id int64) (Scenario, error) {
	for _, v := range m.s {
		if v.ID == id {
			return v, nil
		}
	}
	return Scenario{}, ErrNotFound
}
func (m *memoryStore) Scenarios(_ context.Context, after int64, limit int) ([]Scenario, error) {
	out := []Scenario{}
	for _, v := range m.s {
		if v.ID > after && len(out) < limit {
			out = append(out, v)
		}
	}
	return out, nil
}
func (m *memoryStore) CreateRun(_ context.Context, v Run) (Run, error) {
	v.ID = int64(len(m.r) + 1)
	v.CreatedAt = time.Unix(1, 0)
	m.r = append(m.r, v)
	return v, nil
}
func (m *memoryStore) Run(_ context.Context, id int64) (Run, error) {
	for _, v := range m.r {
		if v.ID == id {
			return v, nil
		}
	}
	return Run{}, ErrNotFound
}
func (m *memoryStore) Runs(_ context.Context, after int64, limit int) ([]Run, error) {
	out := []Run{}
	for _, v := range m.r {
		if v.ID > after && len(out) < limit {
			v.Metrics = nil
			v.Configuration = nil
			v.Raw = nil
			out = append(out, v)
		}
	}
	return out, nil
}

func request(t *testing.T, h http.Handler, method, path string, body any, status int, dst any) *httptest.ResponseRecorder {
	t.Helper()
	var b []byte
	if body != nil {
		var err error
		b, err = json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
	}
	r := httptest.NewRequest(method, path, bytes.NewReader(b))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s %s: status %d want %d: %s", method, path, w.Code, status, w.Body.String())
	}
	if dst != nil {
		if err := json.Unmarshal(w.Body.Bytes(), dst); err != nil {
			t.Fatal(err)
		}
	}
	return w
}
func exampleProject() ProjectInput {
	return ProjectInput{Name: "Integration example", Services: []system.ServiceConfig{{ID: "gateway", Capacity: 4, QueueCapacity: 4, ProcessingMS: 10, Dependencies: []string{"order"}}, {ID: "order", Capacity: 4, QueueCapacity: 4, ProcessingMS: 20, Dependencies: []string{"payment", "inventory"}}, {ID: "payment", Capacity: 2, QueueCapacity: 2, ProcessingMS: 100}, {ID: "inventory", Capacity: 2, QueueCapacity: 2, ProcessingMS: 30}}}
}
func exampleScenario(id int64) ScenarioInput {
	return ScenarioInput{ProjectID: id, Name: "Payment outage", HorizonMS: 2000, MaxEvents: 1000, Configuration: system.Scenario{Workload: system.Workload{EntryService: "gateway", Count: 6, IntervalMS: 100}, Faults: []system.Fault{{ServiceID: "payment", Kind: system.Outage, StartMS: 150, DurationMS: 250}}}}
}
func flow(t *testing.T, store Store, cleanup func(int64)) {
	t.Helper()
	h := NewHandler(store)
	request(t, h, "GET", "/health", nil, 200, nil)
	var p Project
	w := request(t, h, "POST", "/api/v1/projects", exampleProject(), 201, &p)
	if p.ID <= 0 {
		t.Fatal("invalid project ID")
	}
	if cleanup != nil {
		t.Cleanup(func() { cleanup(p.ID) })
	}
	path := w.Header().Get("Location")
	var got Project
	request(t, h, "GET", path, nil, 200, &got)
	if !reflect.DeepEqual(got.Services, p.Services) {
		t.Fatal("project configuration changed")
	}
	var services []system.ServiceConfig
	request(t, h, "GET", path+"/services", nil, 200, &services)
	if len(services) != 4 {
		t.Fatal("wrong service count")
	}
	var s Scenario
	w = request(t, h, "POST", "/api/v1/scenarios", exampleScenario(p.ID), 201, &s)
	request(t, h, "GET", w.Header().Get("Location"), nil, 200, nil)
	var run1, run2 Run
	w = request(t, h, "POST", "/api/v1/simulations", RunInput{ScenarioID: s.ID, Seed: 42}, 201, &run1)
	runPath := w.Header().Get("Location")
	request(t, h, "POST", "/api/v1/simulations", RunInput{ScenarioID: s.ID, Seed: 42}, 201, &run2)
	if run1.ID == run2.ID {
		t.Fatal("runs need independent IDs")
	}
	var report metrics.Report
	request(t, h, "GET", runPath+"/metrics", nil, 200, &report)
	if report.Business.Successful != 3 || report.Business.Failed != 3 || report.ProcessedEvents != 81 {
		t.Fatalf("unexpected metrics: %+v", report.Business)
	}
	var events []simulation.Event
	request(t, h, "GET", runPath+"/events", nil, 200, &events)
	if len(events) != 81 {
		t.Fatalf("events: %d", len(events))
	}
	var raw system.Result
	request(t, h, "GET", runPath+"/result", nil, 200, &raw)
	if raw.SuccessfulRequests != 3 || raw.PendingEvents != 0 {
		t.Fatal("unexpected raw result")
	}
	var m1, m2 any
	if err := json.Unmarshal(run1.Metrics, &m1); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(run2.Metrics, &m2); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m1, m2) {
		t.Fatal("metrics replay mismatch")
	}
	var persisted Run
	request(t, NewHandler(store), "GET", runPath, nil, 200, &persisted)
	if persisted.ID != run1.ID || len(persisted.Configuration) == 0 {
		t.Fatal("run snapshot missing")
	}
	var history []Run
	request(t, h, "GET", "/api/v1/simulations?limit=1", nil, 200, &history)
	if len(history) != 1 || len(history[0].Metrics) != 0 {
		t.Fatal("history must be paginated and lightweight")
	}
	request(t, h, "GET", "/api/v1/projects?limit=1", nil, 200, nil)
	request(t, h, "GET", "/api/v1/scenarios?limit=1", nil, 200, nil)
}
func TestHTTPWorkflow(t *testing.T) { flow(t, &memoryStore{}, nil) }
func TestInvalidRequests(t *testing.T) {
	store := &memoryStore{}
	h := NewHandler(store)
	request(t, h, "POST", "/api/v1/projects", ProjectInput{}, 400, nil)
	p := exampleProject()
	p.Services[3].Dependencies = []string{"gateway"}
	request(t, h, "POST", "/api/v1/projects", p, 400, nil)
	request(t, h, "POST", "/api/v1/scenarios", exampleScenario(999), 404, nil)
	var valid Project
	request(t, h, "POST", "/api/v1/projects", exampleProject(), 201, &valid)
	sc := exampleScenario(valid.ID)
	sc.Configuration.Workload.Count = 1001
	request(t, h, "POST", "/api/v1/scenarios", sc, 400, nil)
	sc = exampleScenario(valid.ID)
	sc.Configuration.Faults[0].ServiceID = "unknown"
	request(t, h, "POST", "/api/v1/scenarios", sc, 400, nil)
	request(t, h, "GET", "/api/v1/projects/0", nil, 400, nil)
	request(t, h, "GET", "/api/v1/projects/999", nil, 404, nil)
	request(t, h, "GET", "/api/v1/projects?limit=51", nil, 400, nil)
	request(t, h, "DELETE", "/api/v1/projects/1", nil, 405, nil)
	request(t, h, "GET", "/api/v1/unknown", nil, 404, nil)
	for _, body := range []string{`{"unknown":true}`, `{} {}`, `{"name":`, `null`} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/projects", strings.NewReader(body)))
		if w.Code != 400 {
			t.Fatalf("%s: %d", body, w.Code)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/projects", strings.NewReader(`{"name":"`+strings.Repeat("x", maxBody)+`"}`)))
	if w.Code != 413 {
		t.Fatalf("large request: %d", w.Code)
	}
	store.pingErr = errors.New("offline")
	request(t, h, "GET", "/health", nil, 503, nil)
}
func TestBudgetFailureNotPersisted(t *testing.T) {
	store := &memoryStore{}
	h := NewHandler(store)
	var p Project
	request(t, h, "POST", "/api/v1/projects", exampleProject(), 201, &p)
	s := exampleScenario(p.ID)
	s.Configuration.Faults = nil
	s.Configuration.Workload.Count = 1
	s.MaxEvents = 1
	var saved Scenario
	request(t, h, "POST", "/api/v1/scenarios", s, 201, &saved)
	request(t, h, "POST", "/api/v1/simulations", RunInput{ScenarioID: saved.ID, Seed: 42}, 422, nil)
	if len(store.r) != 0 {
		t.Fatal("failed simulation persisted as successful run")
	}
}
func TestBusySimulation(t *testing.T) {
	h := NewHandler(&memoryStore{}).(*handler)
	h.slots <- struct{}{}
	request(t, h, "POST", "/api/v1/simulations", RunInput{ScenarioID: 1}, 429, nil)
	<-h.slots
}
