package labsqlite

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

const phase0Fixtures = "../../ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/fixtures/lab-contracts/v1"

func TestExplicitMigrationsAndReadOnlyOpen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "state", "lab.sqlite")
	if _, err := Open(ctx, path, ModeReadOnly); err == nil {
		t.Fatal("read-only open unexpectedly created database")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("read-only open mutated filesystem: %v", err)
	}
	plan, err := Migrate(ctx, path, "PRJ-MINIMAL", true)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Applied || len(plan.Pending) != 1 || plan.Pending[0] != 1 {
		t.Fatalf("unexpected dry-run plan: %#v", plan)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("dry-run created database: %v", err)
	}
	plan, err = Migrate(ctx, path, "PRJ-MINIMAL", false)
	if err != nil {
		t.Fatal(err)
	}
	if !plan.Applied {
		t.Fatalf("migration was not marked applied: %#v", plan)
	}
	writeStore, err := Open(ctx, path, ModeReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	var writeJournal string
	var synchronous int
	if err := writeStore.db.QueryRowContext(ctx, `PRAGMA journal_mode`).Scan(&writeJournal); err != nil {
		t.Fatal(err)
	}
	if err := writeStore.db.QueryRowContext(ctx, `PRAGMA synchronous`).Scan(&synchronous); err != nil {
		t.Fatal(err)
	}
	if writeJournal != "wal" || synchronous != 1 {
		t.Fatalf("unexpected read-write SQLite policy journal_mode=%s synchronous=%d", writeJournal, synchronous)
	}
	if err := writeStore.Close(); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	store, err := Open(ctx, path, ModeReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	status, err := store.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var foreignKeys, busyTimeout, queryOnly int
	if err := store.db.QueryRowContext(ctx, `PRAGMA foreign_keys`).Scan(&foreignKeys); err != nil {
		t.Fatal(err)
	}
	if err := store.db.QueryRowContext(ctx, `PRAGMA busy_timeout`).Scan(&busyTimeout); err != nil {
		t.Fatal(err)
	}
	if err := store.db.QueryRowContext(ctx, `PRAGMA query_only`).Scan(&queryOnly); err != nil {
		t.Fatal(err)
	}
	if foreignKeys != 1 || busyTimeout != 5000 || queryOnly != 1 {
		t.Fatalf("unexpected read-only SQLite policy foreign_keys=%d busy_timeout=%d query_only=%d", foreignKeys, busyTimeout, queryOnly)
	}
	if status.ProjectID != "PRJ-MINIMAL" || status.SchemaVersion != CurrentSchemaVersion || !status.ReadOnly {
		t.Fatalf("unexpected status: %#v", status)
	}
	if _, err := store.db.ExecContext(ctx, `INSERT INTO lab_metadata(key,value) VALUES('forbidden','write')`); err == nil {
		t.Fatal("read-only connection accepted a write")
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(before) != len(after) {
		t.Fatalf("read-only open created a sidecar: before=%v after=%v", before, after)
	}
	for index := range before {
		if before[index].Name() != after[index].Name() {
			t.Fatalf("read-only open changed directory entries: before=%v after=%v", before, after)
		}
	}
	if _, err := Migrate(ctx, path, "PRJ-OTHER", true); err == nil {
		t.Fatal("expected project ownership mismatch")
	}
}

func TestFixtureImportIsAtomicImmutableAndIdempotent(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "lab.sqlite")
	store, _, err := Init(ctx, path, "PRJ-MINIMAL")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	exportData, err := os.ReadFile(filepath.Join(phase0Fixtures, "run-export.codesign.json"))
	if err != nil {
		t.Fatal(err)
	}
	runExport, err := lab.DecodeRunExport(bytes.NewReader(exportData))
	if err != nil {
		t.Fatal(err)
	}
	checks, err := lab.VerifyRunExportArtifacts(phase0Fixtures, *runExport)
	if err != nil {
		t.Fatal(err)
	}
	digest, _, err := lab.RunExportDigest(*runExport)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := store.PlanImport(ctx, "PRJ-MINIMAL", "EXP-001", *runExport, digest, checks)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Reused || plan.RowCounts["runs"] != 1 || plan.RowCounts["attempts"] != 2 {
		t.Fatalf("unexpected plan: %#v", plan)
	}
	plan, err = store.Import(ctx, "PRJ-MINIMAL", "EXP-001", *runExport, digest, checks)
	if err != nil {
		t.Fatal(err)
	}
	status, err := store.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if status.Counts["lab_runs"] != 1 || status.Counts["lab_run_attempts"] != 2 || status.Counts["lab_run_imports"] != 1 {
		t.Fatalf("unexpected counts: %#v", status.Counts)
	}
	listed, err := store.ListRuns(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].EvidenceOrigin != "imported" || listed[0].SourceNamespace != "codesign-prototype" || listed[0].EvaluationStatus != "unknown" {
		t.Fatalf("imported run list provenance/status = %#v", listed)
	}
	reconstructed, err := store.GetRunExport(ctx, runExport.Run.ID)
	if err != nil {
		t.Fatal(err)
	}
	reconstructedDigest, _, err := lab.RunExportDigest(*reconstructed)
	if err != nil {
		t.Fatal(err)
	}
	if reconstructedDigest != digest {
		t.Fatalf("reconstructed digest %s differs from imported %s", reconstructedDigest, digest)
	}
	plan, err = store.Import(ctx, "PRJ-MINIMAL", "EXP-001", *runExport, digest, checks)
	if err != nil {
		t.Fatal(err)
	}
	if !plan.Reused || plan.ExistingRunID != runExport.Run.ID {
		t.Fatalf("expected idempotent reuse, got %#v", plan)
	}

	conflictingIdentity := *runExport
	conflictingIdentity.Specification.DisplayName = "conflicting bytes under the same external identity"
	conflictingDigest, _, err := lab.RunExportDigest(conflictingIdentity)
	if err != nil {
		t.Fatal(err)
	}
	conflictPlan, err := store.PlanImport(ctx, "PRJ-MINIMAL", "EXP-001", conflictingIdentity, conflictingDigest, checks)
	if err != nil {
		t.Fatal(err)
	}
	if len(conflictPlan.Conflicts) != 1 {
		t.Fatalf("expected one planned conflict, got %#v", conflictPlan)
	}
	if _, err := store.Import(ctx, "PRJ-MINIMAL", "EXP-001", conflictingIdentity, conflictingDigest, checks); err == nil {
		t.Fatal("expected external identity conflict")
	}

	cloned, err := json.Marshal(runExport)
	if err != nil {
		t.Fatal(err)
	}
	var lateFailure lab.RunExport
	if err := json.Unmarshal(cloned, &lateFailure); err != nil {
		t.Fatal(err)
	}
	lateFailure.Source.ExternalRunID = "late-observation-failure"
	lateFailure.Run.ID = "run_01K0A000000000000000000001"
	lateFailure.Run.ReplicateIndex = 2
	lateFailure.Attempts[0].ID = "attempt_01K0A000000000000000000001"
	lateFailure.Attempts[1].ID = "attempt_01K0A000000000000000000002"
	lateFailure.RunSummary.SelectedAttemptID = &lateFailure.Attempts[1].ID
	lateChecks, err := lab.VerifyRunExportArtifacts(phase0Fixtures, lateFailure)
	if err != nil {
		t.Fatal(err)
	}
	lateDigest, _, err := lab.RunExportDigest(lateFailure)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(ctx, `CREATE TRIGGER test_reject_late_metric BEFORE INSERT ON lab_metrics WHEN NEW.ordinal=2 BEGIN SELECT RAISE(ABORT, 'test late observation failure'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Import(ctx, "PRJ-MINIMAL", "EXP-001", lateFailure, lateDigest, lateChecks); err == nil {
		t.Fatal("expected late-observation import failure")
	}
	status, err = store.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if status.Counts["lab_runs"] != 1 || status.Counts["lab_run_attempts"] != 2 || status.Counts["lab_metrics"] != 2 || status.Counts["lab_run_imports"] != 1 {
		t.Fatalf("failed import was not fully rolled back: %#v", status.Counts)
	}

	if _, err := store.db.ExecContext(ctx, `UPDATE lab_runs SET replicate_index=9 WHERE id=?`, runExport.Run.ID); err == nil {
		t.Fatal("expected immutable update trigger")
	}
	if _, err := store.db.ExecContext(ctx, `DELETE FROM lab_runs WHERE id=?`, runExport.Run.ID); err == nil {
		t.Fatal("expected immutable delete trigger")
	}
}
