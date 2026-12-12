CREATE TABLE projects (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL CHECK (length(name) BETWEEN 1 AND 120),
    description text NOT NULL,
    services jsonb NOT NULL CHECK (jsonb_typeof(services) = 'array'),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE scenarios (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id bigint NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name text NOT NULL CHECK (length(name) BETWEEN 1 AND 120),
    configuration jsonb NOT NULL,
    horizon_ms bigint NOT NULL CHECK (horizon_ms BETWEEN 1 AND 86400000),
    max_events integer NOT NULL CHECK (max_events BETWEEN 1 AND 10000),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX scenarios_project_idx ON scenarios(project_id);
CREATE TABLE simulations (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    scenario_id bigint NOT NULL REFERENCES scenarios(id) ON DELETE CASCADE,
    seed bigint NOT NULL,
    configuration jsonb NOT NULL,
    metrics jsonb NOT NULL,
    raw_result jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX simulations_scenario_idx ON simulations(scenario_id);
