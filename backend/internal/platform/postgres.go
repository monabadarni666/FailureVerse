package platform

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
)

//go:embed migrations/001_initial.sql
var initialSQL string

type Postgres struct{ DB *sql.DB }

func (p Postgres) Ping(ctx context.Context) error { return p.DB.PingContext(ctx) }

// Migrate serializes migration attempts and applies schema changes atomically.
func (p Postgres) Migrate(ctx context.Context) error {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(7012026)`); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version integer PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	var version int
	if err = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(version),0) FROM schema_migrations`).Scan(&version); err != nil {
		return err
	}
	switch version {
	case 0:
		if _, err = tx.ExecContext(ctx, initialSQL); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO schema_migrations(version) VALUES(1)`); err != nil {
			return err
		}
	case 1:
	default:
		return fmt.Errorf("unsupported database schema version %d", version)
	}
	return tx.Commit()
}

type scanner interface{ Scan(...any) error }

func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
func scanProject(s scanner) (Project, error) {
	var p Project
	var data []byte
	if err := s.Scan(&p.ID, &p.Name, &p.Description, &data, &p.CreatedAt); err != nil {
		return p, notFound(err)
	}
	return p, json.Unmarshal(data, &p.Services)
}
func scanScenario(s scanner) (Scenario, error) {
	var v Scenario
	var data []byte
	if err := s.Scan(&v.ID, &v.ProjectID, &v.Name, &data, &v.HorizonMS, &v.MaxEvents, &v.CreatedAt); err != nil {
		return v, notFound(err)
	}
	return v, json.Unmarshal(data, &v.Configuration)
}
func scanRun(s scanner, full bool) (Run, error) {
	var r Run
	args := []any{&r.ID, &r.ScenarioID, &r.Seed, &r.CreatedAt}
	var configuration, metrics, raw []byte
	if full {
		args = append(args, &configuration, &metrics, &raw)
	}
	err := s.Scan(args...)
	r.Configuration = configuration
	r.Metrics = metrics
	r.Raw = raw
	return r, notFound(err)
}

const projectCols = `id,name,description,services,created_at`
const scenarioCols = `id,project_id,name,configuration,horizon_ms,max_events,created_at`
const runCols = `id,scenario_id,seed,created_at`
const runFullCols = runCols + `,configuration,metrics,raw_result`

func (p Postgres) CreateProject(ctx context.Context, v ProjectInput) (Project, error) {
	b, e := json.Marshal(v.Services)
	if e != nil {
		return Project{}, e
	}
	return scanProject(p.DB.QueryRowContext(ctx, `INSERT INTO projects(name,description,services) VALUES($1,$2,$3::jsonb) RETURNING `+projectCols, v.Name, v.Description, string(b)))
}
func (p Postgres) Project(ctx context.Context, id int64) (Project, error) {
	return scanProject(p.DB.QueryRowContext(ctx, `SELECT `+projectCols+` FROM projects WHERE id=$1`, id))
}
func (p Postgres) Projects(ctx context.Context, after int64, limit int) ([]Project, error) {
	rows, e := p.DB.QueryContext(ctx, `SELECT `+projectCols+` FROM projects WHERE id>$1 ORDER BY id LIMIT $2`, after, limit)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Project{}
	for rows.Next() {
		v, e := scanProject(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (p Postgres) CreateScenario(ctx context.Context, v ScenarioInput) (Scenario, error) {
	b, e := json.Marshal(v.Configuration)
	if e != nil {
		return Scenario{}, e
	}
	return scanScenario(p.DB.QueryRowContext(ctx, `INSERT INTO scenarios(project_id,name,configuration,horizon_ms,max_events) VALUES($1,$2,$3::jsonb,$4,$5) RETURNING `+scenarioCols, v.ProjectID, v.Name, string(b), v.HorizonMS, v.MaxEvents))
}
func (p Postgres) Scenario(ctx context.Context, id int64) (Scenario, error) {
	return scanScenario(p.DB.QueryRowContext(ctx, `SELECT `+scenarioCols+` FROM scenarios WHERE id=$1`, id))
}
func (p Postgres) Scenarios(ctx context.Context, after int64, limit int) ([]Scenario, error) {
	rows, e := p.DB.QueryContext(ctx, `SELECT `+scenarioCols+` FROM scenarios WHERE id>$1 ORDER BY id LIMIT $2`, after, limit)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Scenario{}
	for rows.Next() {
		v, e := scanScenario(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (p Postgres) CreateRun(ctx context.Context, r Run) (Run, error) {
	return scanRun(p.DB.QueryRowContext(ctx, `INSERT INTO simulations(scenario_id,seed,configuration,metrics,raw_result) VALUES($1,$2,$3::jsonb,$4::jsonb,$5::jsonb) RETURNING `+runFullCols, r.ScenarioID, r.Seed, string(r.Configuration), string(r.Metrics), string(r.Raw)), true)
}
func (p Postgres) Run(ctx context.Context, id int64) (Run, error) {
	return scanRun(p.DB.QueryRowContext(ctx, `SELECT `+runFullCols+` FROM simulations WHERE id=$1`, id), true)
}
func (p Postgres) Runs(ctx context.Context, after int64, limit int) ([]Run, error) {
	rows, e := p.DB.QueryContext(ctx, `SELECT `+runCols+` FROM simulations WHERE id>$1 ORDER BY id LIMIT $2`, after, limit)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Run{}
	for rows.Next() {
		v, e := scanRun(rows, false)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
