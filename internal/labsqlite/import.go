package labsqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

func (s *Store) PlanImport(ctx context.Context, projectID, experimentID string, export lab.RunExport, exportDigest string, artifacts []lab.ArtifactCheck) (lab.ImportPlan, error) {
	if err := lab.ValidateRunExport(export); err != nil {
		return lab.ImportPlan{}, fmt.Errorf("validate run export: %w", err)
	}
	computedDigest, _, err := lab.RunExportDigest(export)
	if err != nil {
		return lab.ImportPlan{}, err
	}
	if computedDigest != exportDigest {
		return lab.ImportPlan{}, fmt.Errorf("run export digest mismatch: got %s, expected %s", exportDigest, computedDigest)
	}
	if err := lab.ValidateArtifactChecks(export, artifacts); err != nil {
		return lab.ImportPlan{}, err
	}
	if projectID == "" || experimentID == "" {
		return lab.ImportPlan{}, fmt.Errorf("project ID and experiment ID are required")
	}
	if s.mode == ModeReadOnly {
		return lab.ImportPlan{}, fmt.Errorf("laboratory is read-only")
	}
	ownedProject, err := s.ProjectID(ctx)
	if err != nil {
		return lab.ImportPlan{}, err
	}
	if ownedProject != projectID {
		return lab.ImportPlan{}, fmt.Errorf("laboratory belongs to project %q, not %q", ownedProject, projectID)
	}
	plan := lab.ImportPlan{
		ProjectID: projectID, ExperimentID: experimentID,
		SpecificationID: export.Specification.ID, RunID: export.Run.ID,
		SourceNamespace: export.Source.Namespace, ExternalRunID: export.Source.ExternalRunID,
		ExportDigest: exportDigest, Artifacts: artifacts,
		RowCounts: map[string]int{
			"specifications":   1,
			"runs":             1,
			"attempts":         len(export.Attempts),
			"events":           countEvents(export),
			"artifacts":        countArtifacts(export),
			"metrics":          countMetrics(export),
			"traces":           countTraces(export),
			"attemptSummaries": len(export.Attempts),
			"runSummaries":     1,
			"imports":          1,
			"projectLinks":     1,
		},
	}
	var existingRun, existingDigest string
	err = s.db.QueryRowContext(ctx, `SELECT run_id,export_digest FROM lab_run_imports WHERE source_namespace=? AND external_run_id=?`, export.Source.Namespace, export.Source.ExternalRunID).Scan(&existingRun, &existingDigest)
	if err == nil {
		if existingDigest != exportDigest {
			plan.Conflicts = append(plan.Conflicts, fmt.Sprintf("external run %s/%s already imported with digest %s; proposed digest is %s", export.Source.Namespace, export.Source.ExternalRunID, existingDigest, exportDigest))
			plan.ExistingRunID = existingRun
			return plan, nil
		}
		plan.Reused = true
		plan.ExistingRunID = existingRun
		for key := range plan.RowCounts {
			plan.RowCounts[key] = 0
		}
		return plan, nil
	}
	if err != sql.ErrNoRows {
		return plan, err
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM lab_runs WHERE id=?`, export.Run.ID).Scan(&count); err != nil {
		return plan, err
	}
	if count != 0 {
		plan.Conflicts = append(plan.Conflicts, fmt.Sprintf("run ID %q already exists without matching import identity", export.Run.ID))
		return plan, nil
	}
	// Detect a replicate-index collision: a different run for the same
	// specification and replicate_index would violate UNIQUE(specification_id,
	// replicate_index) on insert. Surface this as a plan conflict so --dry-run
	// reports it and the non-dry-run path fails before staging artifacts.
	var replicateCount int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM lab_runs WHERE specification_id=? AND replicate_index=?`, export.Specification.ID, export.Run.ReplicateIndex).Scan(&replicateCount); err != nil {
		return plan, err
	}
	if replicateCount != 0 {
		plan.Conflicts = append(plan.Conflicts, fmt.Sprintf("specification %s replicate %d already has a run", export.Specification.ID, export.Run.ReplicateIndex))
		return plan, nil
	}
	var storedCanonical string
	err = s.db.QueryRowContext(ctx, `SELECT canonical_identity_json FROM lab_specifications WHERE id=?`, export.Specification.ID).Scan(&storedCanonical)
	if err == nil {
		_, canonical, canonicalErr := lab.ExecutionID(export.Specification.CanonicalIdentity)
		if canonicalErr != nil {
			return plan, canonicalErr
		}
		if storedCanonical != string(canonical) {
			plan.Conflicts = append(plan.Conflicts, fmt.Sprintf("specification identity conflict for %s", export.Specification.ID))
			return plan, nil
		}
		plan.RowCounts["specifications"] = 0
	} else if err != sql.ErrNoRows {
		return plan, err
	}
	var digestRun string
	err = s.db.QueryRowContext(ctx, `SELECT run_id FROM lab_run_imports WHERE export_digest=?`, exportDigest).Scan(&digestRun)
	if err == nil {
		plan.Conflicts = append(plan.Conflicts, fmt.Sprintf("export digest %s is already bound to run %s under another source identity", exportDigest, digestRun))
		plan.ExistingRunID = digestRun
		return plan, nil
	}
	if err != sql.ErrNoRows {
		return plan, err
	}
	return plan, nil
}

func (s *Store) Import(ctx context.Context, projectID, experimentID string, export lab.RunExport, exportDigest string, artifacts []lab.ArtifactCheck) (lab.ImportPlan, error) {
	plan, err := s.PlanImport(ctx, projectID, experimentID, export, exportDigest, artifacts)
	if err != nil || plan.Reused {
		return plan, err
	}
	if len(plan.Conflicts) != 0 {
		return plan, fmt.Errorf("run import has %d conflict(s): %s", len(plan.Conflicts), strings.Join(plan.Conflicts, "; "))
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return plan, err
	}
	defer func() { _ = tx.Rollback() }()
	var concurrentRun, concurrentDigest string
	concurrentErr := tx.QueryRowContext(ctx, `SELECT run_id,export_digest FROM lab_run_imports WHERE source_namespace=? AND external_run_id=?`, export.Source.Namespace, export.Source.ExternalRunID).Scan(&concurrentRun, &concurrentDigest)
	if concurrentErr == nil {
		if concurrentDigest != exportDigest {
			return plan, fmt.Errorf("external run %s/%s was concurrently imported with conflicting digest %s", export.Source.Namespace, export.Source.ExternalRunID, concurrentDigest)
		}
		plan.Reused = true
		plan.ExistingRunID = concurrentRun
		for key := range plan.RowCounts {
			plan.RowCounts[key] = 0
		}
		return plan, nil
	}
	if concurrentErr != sql.ErrNoRows {
		return plan, concurrentErr
	}
	canonicalID, canonicalIdentity, err := lab.ExecutionID(export.Specification.CanonicalIdentity)
	if err != nil {
		return plan, err
	}
	if canonicalID != export.Specification.ID {
		return plan, fmt.Errorf("specification identity changed during import")
	}
	provenance, err := canonicalRaw(export.Specification.Provenance, `{}`)
	if err != nil {
		return plan, err
	}
	if export.Specification.Labels == nil {
		export.Specification.Labels = map[string]string{}
	}
	labels, err := lab.CanonicalJSON(export.Specification.Labels)
	if err != nil {
		return plan, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO lab_specifications(id,identity_scheme,schema_version,domain,domain_schema_version,canonical_identity_json,display_name,provenance_json,labels_json,created_at) VALUES(?,?,?,?,?,?,?,?,?,?)`, export.Specification.ID, export.Specification.IdentityScheme, export.Specification.CanonicalIdentity.SchemaVersion, export.Specification.CanonicalIdentity.Domain, export.Specification.CanonicalIdentity.DomainSchemaVersion, string(canonicalIdentity), export.Specification.DisplayName, provenance, string(labels), now()); err != nil {
		return plan, err
	}
	var storedCanonical string
	if err := tx.QueryRowContext(ctx, `SELECT canonical_identity_json FROM lab_specifications WHERE id=?`, export.Specification.ID).Scan(&storedCanonical); err != nil {
		return plan, err
	}
	if storedCanonical != string(canonicalIdentity) {
		return plan, fmt.Errorf("specification identity conflict for %s", export.Specification.ID)
	}
	parent := nullable(export.Run.ParentRunID)
	if _, err := tx.ExecContext(ctx, `INSERT INTO lab_runs(id,specification_id,replicate_index,created_at,parent_run_id) VALUES(?,?,?,?,?)`, export.Run.ID, export.Specification.ID, export.Run.ReplicateIndex, export.Run.CreatedAt, parent); err != nil {
		return plan, err
	}
	for _, attempt := range export.Attempts {
		environment, err := canonicalRaw(attempt.Environment, `{}`)
		if err != nil {
			return plan, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO lab_run_attempts(id,run_id,attempt_index,runner_name,requested_runner_version,resolved_runner_version,environment_json,created_at) VALUES(?,?,?,?,?,?,?,?)`, attempt.ID, export.Run.ID, attempt.Index, attempt.Runner.Name, nullable(attempt.Runner.RequestedVersion), attempt.Runner.ResolvedVersion, environment, attempt.CreatedAt); err != nil {
			return plan, err
		}
		for _, event := range attempt.Events {
			payload, err := canonicalRaw(event.Payload, `null`)
			if err != nil {
				return plan, err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO lab_events(attempt_id,sequence,event_type,producer_sequence,producer_occurred_at,recorded_at,payload_json) VALUES(?,?,?,?,?,?,?)`, attempt.ID, event.Sequence, event.Type, nullableInt(event.ProducerSequence), nullable(event.ProducerOccurredAt), event.RecordedAt, payload); err != nil {
				return plan, err
			}
		}
		for _, artifact := range attempt.Artifacts {
			metadata, err := canonicalRaw(artifact.Metadata, `{}`)
			if err != nil {
				return plan, err
			}
			verification, err := lab.CanonicalJSON(artifact.Verification)
			if err != nil {
				return plan, err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO lab_artifacts(attempt_id,ordinal,role,kind,artifact_id,uri,digest,size_bytes,schema_version,media_type,metadata_json,verified_at,verification_json) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`, attempt.ID, artifact.Ordinal, artifact.Role, artifact.Kind, nullable(artifact.ID), artifact.URI, artifact.Digest, artifact.SizeBytes, nullable(artifact.SchemaVersion), nullable(artifact.MediaType), metadata, artifact.Verification.VerifiedAt, string(verification)); err != nil {
				return plan, err
			}
		}
		for _, metric := range attempt.Metrics {
			value, err := canonicalRaw(metric.Value, `null`)
			if err != nil {
				return plan, err
			}
			metadata, err := canonicalRaw(metric.Metadata, `{}`)
			if err != nil {
				return plan, err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO lab_metrics(attempt_id,ordinal,name,scope,value_kind,value_json,numeric_projection,text_projection,unit,metadata_json,supersedes_ordinal) VALUES(?,?,?,?,?,?,?,?,?,?,?)`, attempt.ID, metric.Ordinal, metric.Name, nullable(metric.Scope), metric.ValueKind, value, nullableFloat(metric.NumericProjection), nullable(metric.TextProjection), nullable(metric.Unit), metadata, nullableInt(metric.SupersedesOrdinal)); err != nil {
				return plan, err
			}
		}
		for _, trace := range attempt.Traces {
			value, err := canonicalRaw(trace.Value, `null`)
			if err != nil {
				return plan, err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO lab_traces(attempt_id,trace_kind,ordinal,trace_json) VALUES(?,?,?,?)`, attempt.ID, trace.Kind, trace.Ordinal, value); err != nil {
				return plan, err
			}
		}
		summary, err := canonicalRaw(attempt.TerminalSummary.Payload, `null`)
		if err != nil {
			return plan, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO lab_attempt_summaries(attempt_id,status,summary_json,producer_finished_at,recorded_at) VALUES(?,?,?,?,?)`, attempt.ID, attempt.TerminalSummary.Status, summary, nullable(attempt.TerminalSummary.ProducerFinishedAt), attempt.TerminalSummary.RecordedAt); err != nil {
			return plan, err
		}
	}
	runSummary, err := canonicalRaw(export.RunSummary.Payload, `null`)
	if err != nil {
		return plan, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO lab_run_summaries(run_id,selected_attempt_id,status,summary_json,recorded_at) VALUES(?,?,?,?,?)`, export.Run.ID, nullableStringPointer(export.RunSummary.SelectedAttemptID), export.RunSummary.Status, runSummary, export.RunSummary.RecordedAt); err != nil {
		return plan, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO lab_run_imports(source_namespace,external_run_id,run_id,export_digest,imported_at) VALUES(?,?,?,?,?)`, export.Source.Namespace, export.Source.ExternalRunID, export.Run.ID, exportDigest, now()); err != nil {
		return plan, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO project_experiment_runs(project_id,experiment_id,run_id,relation,created_at) VALUES(?,?,?,'evidence',?)`, projectID, experimentID, export.Run.ID, now()); err != nil {
		return plan, err
	}
	if err := tx.Commit(); err != nil {
		return plan, err
	}
	return plan, nil
}

func canonicalRaw(raw json.RawMessage, fallback string) (string, error) {
	if len(raw) == 0 {
		raw = json.RawMessage(fallback)
	}
	canonical, err := lab.CanonicalizeJSON(raw)
	return string(canonical), err
}

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func nullableInt(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableFloat(value *float64) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableStringPointer(value *string) any {
	if value == nil || *value == "" {
		return nil
	}
	return *value
}

func countEvents(export lab.RunExport) int {
	count := 0
	for _, attempt := range export.Attempts {
		count += len(attempt.Events)
	}
	return count
}
func countArtifacts(export lab.RunExport) int {
	count := 0
	for _, attempt := range export.Attempts {
		count += len(attempt.Artifacts)
	}
	return count
}
func countMetrics(export lab.RunExport) int {
	count := 0
	for _, attempt := range export.Attempts {
		count += len(attempt.Metrics)
	}
	return count
}
func countTraces(export lab.RunExport) int {
	count := 0
	for _, attempt := range export.Attempts {
		count += len(attempt.Traces)
	}
	return count
}
