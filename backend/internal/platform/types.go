package platform

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/monabadarni666/FailureVerse/backend/internal/simulation"
	"github.com/monabadarni666/FailureVerse/backend/internal/system"
)

var ErrNotFound = errors.New("resource not found")

type ProjectInput struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Services    []system.ServiceConfig `json:"services"`
}
type Project struct {
	ID int64 `json:"id"`
	ProjectInput
	CreatedAt time.Time `json:"created_at"`
}
type ScenarioInput struct {
	ProjectID     int64           `json:"project_id"`
	Name          string          `json:"name"`
	Configuration system.Scenario `json:"configuration"`
	HorizonMS     simulation.Time `json:"horizon_ms"`
	MaxEvents     int             `json:"max_events"`
}
type Scenario struct {
	ID int64 `json:"id"`
	ScenarioInput
	CreatedAt time.Time `json:"created_at"`
}
type RunInput struct {
	ScenarioID int64 `json:"scenario_id"`
	Seed       int64 `json:"seed"`
}
type Run struct {
	ID int64 `json:"id"`
	RunInput
	CreatedAt     time.Time       `json:"created_at"`
	Metrics       json.RawMessage `json:"metrics,omitempty"`
	Configuration json.RawMessage `json:"configuration,omitempty"`
	Raw           json.RawMessage `json:"-"`
}
type Store interface {
	Ping(context.Context) error
	CreateProject(context.Context, ProjectInput) (Project, error)
	Project(context.Context, int64) (Project, error)
	Projects(context.Context, int64, int) ([]Project, error)
	CreateScenario(context.Context, ScenarioInput) (Scenario, error)
	Scenario(context.Context, int64) (Scenario, error)
	Scenarios(context.Context, int64, int) ([]Scenario, error)
	CreateRun(context.Context, Run) (Run, error)
	Run(context.Context, int64) (Run, error)
	Runs(context.Context, int64, int) ([]Run, error)
}
