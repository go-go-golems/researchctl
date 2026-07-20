package labsqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestGetRunFollowStateReadsActiveAttemptEvents(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "lab.sqlite")
	if _, err := Migrate(ctx, path, "PRJ-FOLLOW", false); err != nil {
		t.Fatal(err)
	}
	store, err := Open(ctx, path, ModeReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	if _, err := store.db.ExecContext(ctx, `
INSERT INTO lab_specifications(id,identity_scheme,schema_version,domain,domain_schema_version,canonical_identity_json,display_name,provenance_json,labels_json,created_at)
VALUES('spec','researchctl-execution-identity/v1','researchctl-execution-spec/v1','echo','echo/v1','{}','active follow','{}','{}','now')`); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(ctx, `INSERT INTO lab_runs(id,specification_id,replicate_index,created_at) VALUES('run','spec',0,'now')`); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(ctx, `INSERT INTO lab_run_attempts(id,run_id,attempt_index,runner_name,resolved_runner_version,environment_json,created_at) VALUES('attempt','run',0,'echo','echo/v1','{}','now')`); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(ctx, `INSERT INTO lab_events(attempt_id,sequence,event_type,recorded_at,payload_json) VALUES('attempt',1,'echo.started','now','{}')`); err != nil {
		t.Fatal(err)
	}
	state, err := store.GetRunFollowState(ctx, "run")
	if err != nil {
		t.Fatal(err)
	}
	if state.TerminalStatus != "" || len(state.Attempts) != 1 || len(state.Attempts[0].Events) != 1 || state.Attempts[0].Events[0].Type != "echo.started" {
		t.Fatalf("active follow state = %#v", state)
	}
}
