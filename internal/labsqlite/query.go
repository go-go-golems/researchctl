package labsqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/go-go-golems/researchctl/pkg/experimentplan"
	"github.com/go-go-golems/researchctl/pkg/lab"
)

type ProjectRunLink struct {
	ProjectID    string `json:"projectId" yaml:"projectId"`
	ExperimentID string `json:"experimentId" yaml:"experimentId"`
	Relation     string `json:"relation" yaml:"relation"`
	CreatedAt    string `json:"createdAt" yaml:"createdAt"`
}

type RunDetails struct {
	Export       *lab.RunExport   `json:"export" yaml:"export"`
	ProjectLinks []ProjectRunLink `json:"projectLinks" yaml:"projectLinks"`
}

// RunFollowState is the minimum immutable state needed to tail an active run.
// Unlike RunDetails, it does not require attempt or run summaries, which are
// written only when execution reaches a terminal state.
type RunFollowState struct {
	Attempts       []FollowAttempt `json:"attempts" yaml:"attempts"`
	TerminalStatus string          `json:"terminalStatus,omitempty" yaml:"terminalStatus,omitempty"`
}

type FollowAttempt struct {
	ID     string            `json:"id" yaml:"id"`
	Events []lab.EventRecord `json:"events" yaml:"events"`
}

type RunListItem struct {
	RunID            string `json:"runId" yaml:"runId"`
	SpecificationID  string `json:"specificationId" yaml:"specificationId"`
	DisplayName      string `json:"displayName" yaml:"displayName"`
	Domain           string `json:"domain" yaml:"domain"`
	ReplicateIndex   int64  `json:"replicateIndex" yaml:"replicateIndex"`
	Status           string `json:"status" yaml:"status"`
	EvidenceOrigin   string `json:"evidenceOrigin" yaml:"evidenceOrigin"`
	SourceNamespace  string `json:"sourceNamespace" yaml:"sourceNamespace"`
	EvaluationStatus string `json:"evaluationStatus" yaml:"evaluationStatus"`
	CreatedAt        string `json:"createdAt" yaml:"createdAt"`
	AttemptCount     int    `json:"attemptCount" yaml:"attemptCount"`
}

func (s *Store) FindPlanRun(ctx context.Context, specificationID string, replicateIndex int64) (*experimentplan.ExistingRun, error) {
	var result experimentplan.ExistingRun
	err := s.db.QueryRowContext(ctx, `
SELECT r.id,r.specification_id,r.replicate_index,l.project_id,l.experiment_id,
       COALESCE(rs.status,'active'),
       (SELECT COUNT(*) FROM lab_run_attempts a WHERE a.run_id=r.id)
FROM lab_runs r
JOIN project_experiment_runs l ON l.run_id=r.id
LEFT JOIN lab_run_summaries rs ON rs.run_id=r.id
WHERE r.specification_id=? AND r.replicate_index=?`, specificationID, replicateIndex).Scan(
		&result.RunID, &result.SpecificationID, &result.ReplicateIndex, &result.ProjectID, &result.ExperimentID, &result.Status, &result.AttemptCount,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *Store) ListRuns(ctx context.Context) ([]RunListItem, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT r.id,r.specification_id,s.display_name,s.domain,r.replicate_index,rs.status,
       CASE WHEN i.run_id IS NULL THEN 'native' ELSE 'imported' END,
       COALESCE(i.source_namespace,'ledger'),
       COALESCE(json_extract(s.canonical_identity_json,'$.domainConfig.tags.status'),'unknown'),
       r.created_at,
       (SELECT COUNT(*) FROM lab_run_attempts a WHERE a.run_id=r.id)
FROM lab_runs r
JOIN lab_specifications s ON s.id=r.specification_id
JOIN lab_run_summaries rs ON rs.run_id=r.id
LEFT JOIN lab_run_imports i ON i.run_id=r.id
ORDER BY r.created_at DESC,r.id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var result []RunListItem
	for rows.Next() {
		var item RunListItem
		if err := rows.Scan(&item.RunID, &item.SpecificationID, &item.DisplayName, &item.Domain, &item.ReplicateIndex, &item.Status, &item.EvidenceOrigin, &item.SourceNamespace, &item.EvaluationStatus, &item.CreatedAt, &item.AttemptCount); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

// GetRunFollowState loads events for a run whether it is active or terminal.
func (s *Store) GetRunFollowState(ctx context.Context, runID string) (*RunFollowState, error) {
	var exists int
	if err := s.db.QueryRowContext(ctx, `SELECT 1 FROM lab_runs WHERE id=?`, runID).Scan(&exists); err != nil {
		return nil, err
	}
	state := &RunFollowState{Attempts: []FollowAttempt{}}
	attempts, err := s.db.QueryContext(ctx, `SELECT id FROM lab_run_attempts WHERE run_id=? ORDER BY attempt_index`, runID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = attempts.Close() }()
	for attempts.Next() {
		var attempt FollowAttempt
		if err := attempts.Scan(&attempt.ID); err != nil {
			return nil, err
		}
		events, err := s.db.QueryContext(ctx, `SELECT sequence,event_type,producer_sequence,COALESCE(producer_occurred_at,''),recorded_at,payload_json FROM lab_events WHERE attempt_id=? ORDER BY sequence`, attempt.ID)
		if err != nil {
			return nil, err
		}
		for events.Next() {
			var event lab.EventRecord
			var producerSequence sql.NullInt64
			var payload string
			if err := events.Scan(&event.Sequence, &event.Type, &producerSequence, &event.ProducerOccurredAt, &event.RecordedAt, &payload); err != nil {
				_ = events.Close()
				return nil, err
			}
			if producerSequence.Valid {
				event.ProducerSequence = &producerSequence.Int64
			}
			event.Payload = json.RawMessage(payload)
			attempt.Events = append(attempt.Events, event)
		}
		if err := events.Close(); err != nil {
			return nil, err
		}
		if err := events.Err(); err != nil {
			return nil, err
		}
		state.Attempts = append(state.Attempts, attempt)
	}
	if err := attempts.Err(); err != nil {
		return nil, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM lab_run_summaries WHERE run_id=?`, runID).Scan(&state.TerminalStatus); err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	return state, nil
}

func (s *Store) GetRunDetails(ctx context.Context, runID string) (*RunDetails, error) {
	exported, err := s.GetRunExport(ctx, runID)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT project_id,experiment_id,relation,created_at FROM project_experiment_runs WHERE run_id=? ORDER BY project_id,experiment_id,relation`, runID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	details := &RunDetails{Export: exported, ProjectLinks: []ProjectRunLink{}}
	for rows.Next() {
		var link ProjectRunLink
		if err := rows.Scan(&link.ProjectID, &link.ExperimentID, &link.Relation, &link.CreatedAt); err != nil {
			return nil, err
		}
		details.ProjectLinks = append(details.ProjectLinks, link)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return details, nil
}

func (s *Store) GetRunExport(ctx context.Context, runID string) (*lab.RunExport, error) {
	var result lab.RunExport
	result.SchemaVersion = lab.RunExportSchemaVersion
	var canonicalIdentity, provenance, labels string
	var parent sql.NullString
	err := s.db.QueryRowContext(ctx, `
SELECT r.id,r.replicate_index,r.created_at,r.parent_run_id,
       s.id,s.identity_scheme,s.canonical_identity_json,s.display_name,s.provenance_json,s.labels_json,
       COALESCE(i.source_namespace,'ledger'),COALESCE(i.external_run_id,r.id)
FROM lab_runs r
JOIN lab_specifications s ON s.id=r.specification_id
LEFT JOIN lab_run_imports i ON i.run_id=r.id
WHERE r.id=?`, runID).Scan(
		&result.Run.ID, &result.Run.ReplicateIndex, &result.Run.CreatedAt, &parent,
		&result.Specification.ID, &result.Specification.IdentityScheme, &canonicalIdentity, &result.Specification.DisplayName, &provenance, &labels,
		&result.Source.Namespace, &result.Source.ExternalRunID,
	)
	if err != nil {
		return nil, err
	}
	if parent.Valid {
		result.Run.ParentRunID = parent.String
	}
	if err := json.Unmarshal([]byte(canonicalIdentity), &result.Specification.CanonicalIdentity); err != nil {
		return nil, err
	}
	result.Specification.Provenance = json.RawMessage(provenance)
	if err := json.Unmarshal([]byte(labels), &result.Specification.Labels); err != nil {
		return nil, err
	}

	attemptRows, err := s.db.QueryContext(ctx, `SELECT id,attempt_index,runner_name,COALESCE(requested_runner_version,''),resolved_runner_version,environment_json,created_at FROM lab_run_attempts WHERE run_id=? ORDER BY attempt_index`, runID)
	if err != nil {
		return nil, err
	}
	for attemptRows.Next() {
		var attempt lab.AttemptRecord
		var environment string
		if err := attemptRows.Scan(&attempt.ID, &attempt.Index, &attempt.Runner.Name, &attempt.Runner.RequestedVersion, &attempt.Runner.ResolvedVersion, &environment, &attempt.CreatedAt); err != nil {
			_ = attemptRows.Close()
			return nil, err
		}
		attempt.Environment = json.RawMessage(environment)
		if err := s.loadAttempt(ctx, &attempt); err != nil {
			_ = attemptRows.Close()
			return nil, err
		}
		result.Attempts = append(result.Attempts, attempt)
	}
	if err := attemptRows.Close(); err != nil {
		return nil, err
	}
	if err := attemptRows.Err(); err != nil {
		return nil, err
	}
	var selected sql.NullString
	var runPayload string
	if err := s.db.QueryRowContext(ctx, `SELECT status,selected_attempt_id,recorded_at,summary_json FROM lab_run_summaries WHERE run_id=?`, runID).Scan(&result.RunSummary.Status, &selected, &result.RunSummary.RecordedAt, &runPayload); err != nil {
		return nil, err
	}
	if selected.Valid {
		result.RunSummary.SelectedAttemptID = &selected.String
	}
	result.RunSummary.Payload = json.RawMessage(runPayload)
	return &result, nil
}

func (s *Store) loadAttempt(ctx context.Context, attempt *lab.AttemptRecord) error {
	attempt.Events = []lab.EventRecord{}
	attempt.Artifacts = []lab.RunArtifact{}
	attempt.Metrics = []lab.MetricRecord{}
	attempt.Traces = []lab.TraceRecord{}
	eventRows, err := s.db.QueryContext(ctx, `SELECT sequence,event_type,producer_sequence,COALESCE(producer_occurred_at,''),recorded_at,payload_json FROM lab_events WHERE attempt_id=? ORDER BY sequence`, attempt.ID)
	if err != nil {
		return err
	}
	for eventRows.Next() {
		var item lab.EventRecord
		var producer sql.NullInt64
		var payload string
		if err := eventRows.Scan(&item.Sequence, &item.Type, &producer, &item.ProducerOccurredAt, &item.RecordedAt, &payload); err != nil {
			_ = eventRows.Close()
			return err
		}
		if producer.Valid {
			item.ProducerSequence = &producer.Int64
		}
		item.Payload = json.RawMessage(payload)
		attempt.Events = append(attempt.Events, item)
	}
	if err := closeRows(eventRows); err != nil {
		return err
	}

	artifactRows, err := s.db.QueryContext(ctx, `SELECT ordinal,role,kind,COALESCE(artifact_id,''),uri,digest,size_bytes,COALESCE(schema_version,''),COALESCE(media_type,''),metadata_json,verified_at,verification_json FROM lab_artifacts WHERE attempt_id=? ORDER BY ordinal`, attempt.ID)
	if err != nil {
		return err
	}
	for artifactRows.Next() {
		var item lab.RunArtifact
		var metadata, verification string
		if err := artifactRows.Scan(&item.Ordinal, &item.Role, &item.Kind, &item.ID, &item.URI, &item.Digest, &item.SizeBytes, &item.SchemaVersion, &item.MediaType, &metadata, &item.Verification.VerifiedAt, &verification); err != nil {
			_ = artifactRows.Close()
			return err
		}
		item.Metadata = json.RawMessage(metadata)
		if err := json.Unmarshal([]byte(verification), &item.Verification); err != nil {
			_ = artifactRows.Close()
			return err
		}
		attempt.Artifacts = append(attempt.Artifacts, item)
	}
	if err := closeRows(artifactRows); err != nil {
		return err
	}

	metricRows, err := s.db.QueryContext(ctx, `SELECT ordinal,name,COALESCE(scope,''),value_kind,value_json,numeric_projection,COALESCE(text_projection,''),COALESCE(unit,''),metadata_json,supersedes_ordinal FROM lab_metrics WHERE attempt_id=? ORDER BY ordinal`, attempt.ID)
	if err != nil {
		return err
	}
	for metricRows.Next() {
		var item lab.MetricRecord
		var numeric sql.NullFloat64
		var supersedes sql.NullInt64
		var value, metadata string
		if err := metricRows.Scan(&item.Ordinal, &item.Name, &item.Scope, &item.ValueKind, &value, &numeric, &item.TextProjection, &item.Unit, &metadata, &supersedes); err != nil {
			_ = metricRows.Close()
			return err
		}
		if numeric.Valid {
			item.NumericProjection = &numeric.Float64
		}
		if supersedes.Valid {
			item.SupersedesOrdinal = &supersedes.Int64
		}
		item.Value, item.Metadata = json.RawMessage(value), json.RawMessage(metadata)
		attempt.Metrics = append(attempt.Metrics, item)
	}
	if err := closeRows(metricRows); err != nil {
		return err
	}

	traceRows, err := s.db.QueryContext(ctx, `SELECT ordinal,trace_kind,trace_json FROM lab_traces WHERE attempt_id=? ORDER BY trace_kind,ordinal`, attempt.ID)
	if err != nil {
		return err
	}
	for traceRows.Next() {
		var item lab.TraceRecord
		var value string
		if err := traceRows.Scan(&item.Ordinal, &item.Kind, &value); err != nil {
			_ = traceRows.Close()
			return err
		}
		item.Value = json.RawMessage(value)
		attempt.Traces = append(attempt.Traces, item)
	}
	if err := closeRows(traceRows); err != nil {
		return err
	}

	var producerFinished sql.NullString
	var payload string
	if err := s.db.QueryRowContext(ctx, `SELECT status,producer_finished_at,recorded_at,summary_json FROM lab_attempt_summaries WHERE attempt_id=?`, attempt.ID).Scan(&attempt.TerminalSummary.Status, &producerFinished, &attempt.TerminalSummary.RecordedAt, &payload); err != nil {
		return err
	}
	if producerFinished.Valid {
		attempt.TerminalSummary.ProducerFinishedAt = producerFinished.String
	}
	attempt.TerminalSummary.Payload = json.RawMessage(payload)
	return nil
}

func closeRows(rows *sql.Rows) error {
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	return rows.Close()
}

func (s *Store) RequireProject(ctx context.Context, projectID string) error {
	owned, err := s.ProjectID(ctx)
	if err != nil {
		return err
	}
	if owned != projectID {
		return fmt.Errorf("laboratory belongs to project %q, not %q", owned, projectID)
	}
	return nil
}
