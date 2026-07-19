package labsqlite

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/go-go-golems/researchctl/pkg/lab"
	_ "github.com/mattn/go-sqlite3"
)

const CurrentSchemaVersion = 1

const (
	ModeReadOnly  = lab.ModeReadOnly
	ModeReadWrite = lab.ModeReadWrite
	ModeExecute   = lab.ModeExecute
)

type Store struct {
	db   *sql.DB
	path string
	mode lab.OpenMode
}

type MigrationPlan struct {
	Database       string `json:"database" yaml:"database"`
	ProjectID      string `json:"projectId" yaml:"projectId"`
	CurrentVersion int    `json:"currentVersion" yaml:"currentVersion"`
	TargetVersion  int    `json:"targetVersion" yaml:"targetVersion"`
	Pending        []int  `json:"pending" yaml:"pending"`
	Applied        bool   `json:"applied" yaml:"applied"`
}

type Status struct {
	Database      string         `json:"database" yaml:"database"`
	ProjectID     string         `json:"projectId" yaml:"projectId"`
	SchemaVersion int            `json:"schemaVersion" yaml:"schemaVersion"`
	ReadOnly      bool           `json:"readOnly" yaml:"readOnly"`
	Mode          lab.OpenMode   `json:"mode" yaml:"mode"`
	Counts        map[string]int `json:"counts" yaml:"counts"`
}

func DefaultDatabasePath(projectPath string) (string, error) {
	absolute, err := filepath.Abs(projectPath)
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(absolute), ".researchctl", "lab.sqlite"), nil
}

func Init(ctx context.Context, path, projectID string) (*Store, MigrationPlan, error) {
	if _, err := os.Stat(path); err == nil {
		return nil, MigrationPlan{}, fmt.Errorf("laboratory database already exists: %s", path)
	} else if !os.IsNotExist(err) {
		return nil, MigrationPlan{}, err
	}
	plan, err := Migrate(ctx, path, projectID, false)
	if err != nil {
		return nil, MigrationPlan{}, err
	}
	store, err := Open(ctx, path, ModeReadWrite)
	return store, plan, err
}

func Open(ctx context.Context, path string, mode lab.OpenMode) (*Store, error) {
	return open(ctx, path, mode, false)
}

func open(ctx context.Context, path string, mode lab.OpenMode, allowCreate bool) (*Store, error) {
	if mode != ModeReadOnly && mode != ModeReadWrite && mode != ModeExecute {
		return nil, fmt.Errorf("unsupported laboratory open mode %q", mode)
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(absolute); err != nil && (!allowCreate || !os.IsNotExist(err)) {
		return nil, fmt.Errorf("open laboratory: %w", err)
	}
	db, err := sql.Open("sqlite3", sqliteDSN(absolute, mode == ModeReadOnly))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(4)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	if mode == ModeReadOnly {
		if _, err := db.ExecContext(ctx, `PRAGMA query_only = ON`); err != nil {
			_ = db.Close()
			return nil, err
		}
	}
	return &Store{db: db, path: absolute, mode: mode}, nil
}

func Migrate(ctx context.Context, path, projectID string, dryRun bool) (MigrationPlan, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return MigrationPlan{}, err
	}
	current, err := inspectVersion(ctx, absolute)
	if err != nil {
		return MigrationPlan{}, err
	}
	plan := MigrationPlan{Database: absolute, ProjectID: projectID, CurrentVersion: current, TargetVersion: CurrentSchemaVersion}
	for version := current + 1; version <= CurrentSchemaVersion; version++ {
		plan.Pending = append(plan.Pending, version)
	}
	if current > 0 {
		store, openErr := Open(ctx, absolute, ModeReadOnly)
		if openErr != nil {
			return plan, openErr
		}
		ownedProject, projectErr := store.ProjectID(ctx)
		_ = store.Close()
		if projectErr != nil {
			return plan, projectErr
		}
		if ownedProject != projectID {
			return plan, fmt.Errorf("laboratory belongs to project %q, not %q", ownedProject, projectID)
		}
	}
	if dryRun || len(plan.Pending) == 0 {
		return plan, nil
	}
	if projectID == "" {
		return plan, fmt.Errorf("project ID is required to migrate laboratory")
	}
	if err := os.MkdirAll(filepath.Dir(absolute), 0o755); err != nil {
		return plan, err
	}
	store, err := open(ctx, absolute, ModeReadWrite, true)
	if err != nil {
		return plan, err
	}
	defer func() { _ = store.Close() }()
	for _, version := range plan.Pending {
		apply, ok := migrationRegistry[version]
		if !ok {
			return plan, fmt.Errorf("no registered laboratory migration for version %d", version)
		}
		if err := apply(ctx, store, projectID); err != nil {
			return plan, err
		}
	}
	plan.Applied = true
	return plan, nil
}

func inspectVersion(ctx context.Context, path string) (int, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return 0, nil
	} else if err != nil {
		return 0, err
	}
	store, err := Open(ctx, path, ModeReadOnly)
	if err != nil {
		return 0, err
	}
	defer func() { _ = store.Close() }()
	var raw string
	err = store.db.QueryRowContext(ctx, `SELECT value FROM lab_metadata WHERE key='schema_version'`).Scan(&raw)
	if err != nil {
		return 0, fmt.Errorf("read laboratory schema version: %w", err)
	}
	version, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("parse laboratory schema version %q: %w", raw, err)
	}
	if version > CurrentSchemaVersion {
		return 0, fmt.Errorf("laboratory schema version %d is newer than supported version %d", version, CurrentSchemaVersion)
	}
	return version, nil
}

func (s *Store) Status(ctx context.Context) (Status, error) {
	if s == nil || s.db == nil {
		return Status{}, fmt.Errorf("laboratory store is closed")
	}
	var schemaRaw, projectID string
	if err := s.db.QueryRowContext(ctx, `SELECT value FROM lab_metadata WHERE key='schema_version'`).Scan(&schemaRaw); err != nil {
		return Status{}, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT value FROM lab_metadata WHERE key='project_id'`).Scan(&projectID); err != nil {
		return Status{}, err
	}
	schemaVersion, err := strconv.Atoi(schemaRaw)
	if err != nil {
		return Status{}, err
	}
	status := Status{Database: s.path, ProjectID: projectID, SchemaVersion: schemaVersion, ReadOnly: s.mode == ModeReadOnly, Mode: s.mode, Counts: map[string]int{}}
	tables := []string{"lab_specifications", "lab_runs", "lab_run_attempts", "lab_events", "lab_artifacts", "lab_metrics", "lab_traces", "lab_attempt_summaries", "lab_run_summaries", "lab_reviews", "lab_run_imports", "project_experiment_runs"}
	for _, table := range tables {
		var count int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table).Scan(&count); err != nil {
			return Status{}, err
		}
		status.Counts[table] = count
	}
	return status, nil
}

func (s *Store) ProjectID(ctx context.Context) (string, error) {
	var value string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM lab_metadata WHERE key='project_id'`).Scan(&value)
	return value, err
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) DB() *sql.DB { return s.db }

func (s *Store) Mode() lab.OpenMode { return s.mode }

func (s *Store) ArtifactRoot() string { return filepath.Join(filepath.Dir(s.path), "artifacts") }

func sqliteDSN(path string, readOnly bool) string {
	uri := (&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String()
	query := "?_foreign_keys=on&_busy_timeout=5000"
	if readOnly {
		// mode=ro + query_only prevents writes, but immutable=1 must NOT be used:
		// it tells SQLite the database never changes, so a read-only store ignores
		// uncheckpointed WAL state from a concurrent writer and can return stale
		// data or fail on schema objects that exist only in the WAL. Keep mode=ro
		// so the live database (including its WAL) is observed.
		return uri + query + "&mode=ro&_query_only=on"
	}
	return uri + query + "&_journal_mode=WAL&_synchronous=NORMAL&_txlock=immediate"
}

func now() string { return time.Now().UTC().Format(time.RFC3339Nano) }
