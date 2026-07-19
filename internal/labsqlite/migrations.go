package labsqlite

import (
	"context"
	"fmt"
)

var migrationRegistry = map[int]func(context.Context, *Store, string) error{
	1: func(ctx context.Context, store *Store, projectID string) error {
		return store.applyV1(ctx, projectID)
	},
}

const migrationV1 = `
CREATE TABLE lab_metadata (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE lab_specifications (
  id TEXT PRIMARY KEY,
  identity_scheme TEXT NOT NULL,
  schema_version TEXT NOT NULL,
  domain TEXT NOT NULL,
  domain_schema_version TEXT NOT NULL,
  canonical_identity_json TEXT NOT NULL,
  display_name TEXT NOT NULL,
  provenance_json TEXT NOT NULL,
  labels_json TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE TABLE lab_runs (
  id TEXT PRIMARY KEY,
  specification_id TEXT NOT NULL REFERENCES lab_specifications(id),
  replicate_index INTEGER NOT NULL,
  created_at TEXT NOT NULL,
  parent_run_id TEXT REFERENCES lab_runs(id),
  UNIQUE(specification_id, replicate_index)
);

CREATE TABLE lab_run_attempts (
  id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL REFERENCES lab_runs(id),
  attempt_index INTEGER NOT NULL,
  runner_name TEXT NOT NULL,
  requested_runner_version TEXT,
  resolved_runner_version TEXT NOT NULL,
  environment_json TEXT NOT NULL,
  created_at TEXT NOT NULL,
  UNIQUE(run_id, attempt_index),
  UNIQUE(id, run_id)
);

CREATE TABLE lab_events (
  attempt_id TEXT NOT NULL REFERENCES lab_run_attempts(id),
  sequence INTEGER NOT NULL,
  event_type TEXT NOT NULL,
  producer_sequence INTEGER,
  producer_occurred_at TEXT,
  recorded_at TEXT NOT NULL,
  payload_json TEXT NOT NULL,
  PRIMARY KEY(attempt_id, sequence)
);

CREATE TABLE lab_artifacts (
  attempt_id TEXT NOT NULL REFERENCES lab_run_attempts(id),
  ordinal INTEGER NOT NULL,
  role TEXT NOT NULL,
  kind TEXT NOT NULL,
  artifact_id TEXT,
  uri TEXT NOT NULL,
  digest TEXT NOT NULL,
  size_bytes INTEGER NOT NULL,
  schema_version TEXT,
  media_type TEXT,
  metadata_json TEXT NOT NULL,
  verified_at TEXT NOT NULL,
  verification_json TEXT NOT NULL,
  PRIMARY KEY(attempt_id, ordinal)
);

CREATE TABLE lab_metrics (
  attempt_id TEXT NOT NULL REFERENCES lab_run_attempts(id),
  ordinal INTEGER NOT NULL,
  name TEXT NOT NULL,
  scope TEXT,
  value_kind TEXT NOT NULL,
  value_json TEXT NOT NULL,
  numeric_projection REAL,
  text_projection TEXT,
  unit TEXT,
  metadata_json TEXT NOT NULL,
  supersedes_ordinal INTEGER,
  PRIMARY KEY(attempt_id, ordinal),
  FOREIGN KEY(attempt_id, supersedes_ordinal) REFERENCES lab_metrics(attempt_id, ordinal)
);

CREATE TABLE lab_traces (
  attempt_id TEXT NOT NULL REFERENCES lab_run_attempts(id),
  trace_kind TEXT NOT NULL,
  ordinal INTEGER NOT NULL,
  trace_json TEXT NOT NULL,
  PRIMARY KEY(attempt_id, trace_kind, ordinal)
);

CREATE TABLE lab_attempt_summaries (
  attempt_id TEXT PRIMARY KEY REFERENCES lab_run_attempts(id),
  status TEXT NOT NULL CHECK(status IN ('succeeded','failed','cancelled','abandoned')),
  summary_json TEXT NOT NULL,
  producer_finished_at TEXT,
  recorded_at TEXT NOT NULL
);

CREATE TABLE lab_run_summaries (
  run_id TEXT PRIMARY KEY REFERENCES lab_runs(id),
  selected_attempt_id TEXT REFERENCES lab_run_attempts(id),
  status TEXT NOT NULL CHECK(status IN ('succeeded','failed','cancelled','abandoned')),
  summary_json TEXT NOT NULL,
  recorded_at TEXT NOT NULL,
  FOREIGN KEY(selected_attempt_id, run_id) REFERENCES lab_run_attempts(id, run_id)
);

CREATE TABLE lab_reviews (
  id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL REFERENCES lab_runs(id),
  subject_kind TEXT NOT NULL,
  subject_id TEXT NOT NULL,
  decision TEXT NOT NULL,
  supersedes_review_id TEXT REFERENCES lab_reviews(id),
  reviewer TEXT,
  review_json TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE TABLE lab_run_imports (
  source_namespace TEXT NOT NULL,
  external_run_id TEXT NOT NULL,
  run_id TEXT NOT NULL REFERENCES lab_runs(id),
  export_digest TEXT NOT NULL,
  imported_at TEXT NOT NULL,
  PRIMARY KEY(source_namespace, external_run_id),
  UNIQUE(run_id),
  UNIQUE(export_digest)
);

CREATE TABLE project_experiment_runs (
  project_id TEXT NOT NULL,
  experiment_id TEXT NOT NULL,
  run_id TEXT NOT NULL REFERENCES lab_runs(id),
  relation TEXT NOT NULL DEFAULT 'evidence',
  created_at TEXT NOT NULL,
  PRIMARY KEY(project_id, experiment_id, run_id, relation)
);

CREATE INDEX idx_lab_runs_spec_created ON lab_runs(specification_id, created_at DESC);
CREATE INDEX idx_lab_attempts_run_index ON lab_run_attempts(run_id, attempt_index);
CREATE INDEX idx_lab_events_attempt_sequence ON lab_events(attempt_id, sequence);
CREATE INDEX idx_lab_metrics_name ON lab_metrics(name, unit, value_kind);
CREATE INDEX idx_project_experiment_runs_experiment ON project_experiment_runs(project_id, experiment_id);
`

var immutableTables = []string{
	"lab_specifications",
	"lab_runs",
	"lab_run_attempts",
	"lab_events",
	"lab_artifacts",
	"lab_metrics",
	"lab_traces",
	"lab_attempt_summaries",
	"lab_run_summaries",
	"lab_reviews",
	"lab_run_imports",
	"project_experiment_runs",
}

func (s *Store) applyV1(ctx context.Context, projectID string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, migrationV1); err != nil {
		return fmt.Errorf("apply laboratory migration v1: %w", err)
	}
	metadataTriggers := []string{
		`CREATE TRIGGER lab_metadata_no_delete BEFORE DELETE ON lab_metadata BEGIN SELECT RAISE(ABORT, 'laboratory metadata records cannot be deleted'); END`,
		`CREATE TRIGGER lab_metadata_key_no_update BEFORE UPDATE OF key ON lab_metadata BEGIN SELECT RAISE(ABORT, 'laboratory metadata keys are immutable'); END`,
		`CREATE TRIGGER lab_metadata_project_no_update BEFORE UPDATE OF value ON lab_metadata WHEN OLD.key='project_id' BEGIN SELECT RAISE(ABORT, 'laboratory project ownership is immutable'); END`,
	}
	for _, trigger := range metadataTriggers {
		if _, err := tx.ExecContext(ctx, trigger); err != nil {
			return err
		}
	}
	for _, table := range immutableTables {
		// table comes from the hardcoded immutableTables constant slice, not
		// from user input, so interpolating it into DDL is safe.
		updateTrigger := fmt.Sprintf(`CREATE TRIGGER %s_no_update BEFORE UPDATE ON %s BEGIN SELECT RAISE(ABORT, '%s records are immutable'); END`, table, table, table) // #nosec G201 -- table is a trusted hardcoded constant, not user input
		deleteTrigger := fmt.Sprintf(`CREATE TRIGGER %s_no_delete BEFORE DELETE ON %s BEGIN SELECT RAISE(ABORT, '%s records are immutable'); END`, table, table, table) // #nosec G201 -- table is a trusted hardcoded constant, not user input
		if _, err := tx.ExecContext(ctx, updateTrigger); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, deleteTrigger); err != nil {
			return err
		}
	}
	metadata := map[string]string{
		"schema_version":  "1",
		"project_id":      projectID,
		"created_at":      now(),
		"identity_scheme": "researchctl-execution-identity/v1",
	}
	for key, value := range metadata {
		if _, err := tx.ExecContext(ctx, `INSERT INTO lab_metadata(key,value) VALUES(?,?)`, key, value); err != nil {
			return err
		}
	}
	return tx.Commit()
}
