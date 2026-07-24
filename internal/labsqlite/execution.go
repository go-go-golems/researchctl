package labsqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/go-go-golems/researchctl/pkg/experimentplan"
	"github.com/go-go-golems/researchctl/pkg/lab"
)

var (
	observationNamePattern  = regexp.MustCompile(`^[a-z][a-z0-9._-]{1,127}$`)
	observationEventPattern = regexp.MustCompile(`^[a-z][a-z0-9._/-]{1,127}$`)
)
var traceKindPattern = regexp.MustCompile(`^[a-z][a-z0-9._/-]{1,127}$`)
var observationRolePattern = regexp.MustCompile(`^[a-z][a-z0-9._-]{1,63}$`)

var terminalStatus = map[string]bool{"succeeded": true, "failed": true, "cancelled": true, "abandoned": true}

type Laboratory struct {
	store *Store
}

func NewLaboratory(store *Store) (*Laboratory, error) {
	if store == nil || store.db == nil {
		return nil, fmt.Errorf("laboratory store is required")
	}
	return &Laboratory{store: store}, nil
}

func (l *Laboratory) Mode() lab.OpenMode   { return l.store.mode }
func (l *Laboratory) ArtifactRoot() string { return l.store.ArtifactRoot() }

func (l *Laboratory) FindPlanRun(ctx context.Context, specificationID string, replicateIndex int64) (*experimentplan.ExistingRun, error) {
	return l.store.FindPlanRun(ctx, specificationID, replicateIndex)
}

func (l *Laboratory) PersistSpecification(ctx context.Context, specification lab.SpecificationRecord) (string, error) {
	if err := l.requireExecute(); err != nil {
		return "", err
	}
	if err := lab.ValidateExecutionIdentity(specification.CanonicalIdentity); err != nil {
		return "", fmt.Errorf("validate execution identity: %w", err)
	}
	id, canonicalIdentity, err := lab.ExecutionID(specification.CanonicalIdentity)
	if err != nil {
		return "", err
	}
	if specification.ID != "" && specification.ID != id {
		return "", fmt.Errorf("specification id %q does not match canonical identity %q", specification.ID, id)
	}
	if specification.IdentityScheme != "" && specification.IdentityScheme != lab.ExecutionIdentityScheme {
		return "", fmt.Errorf("unsupported identity scheme %q", specification.IdentityScheme)
	}
	if strings.TrimSpace(specification.DisplayName) == "" {
		return "", fmt.Errorf("specification display name is required")
	}
	provenance, err := canonicalObject(specification.Provenance, `{}`)
	if err != nil {
		return "", fmt.Errorf("specification provenance: %w", err)
	}
	if specification.Labels == nil {
		specification.Labels = map[string]string{}
	}
	labels, err := lab.CanonicalJSON(specification.Labels)
	if err != nil {
		return "", err
	}
	tx, err := l.store.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO lab_specifications(id,identity_scheme,schema_version,domain,domain_schema_version,canonical_identity_json,display_name,provenance_json,labels_json,created_at) VALUES(?,?,?,?,?,?,?,?,?,?)`, id, lab.ExecutionIdentityScheme, specification.CanonicalIdentity.SchemaVersion, specification.CanonicalIdentity.Domain, specification.CanonicalIdentity.DomainSchemaVersion, string(canonicalIdentity), specification.DisplayName, provenance, string(labels), now()); err != nil {
		return "", err
	}
	var storedCanonical string
	if err := tx.QueryRowContext(ctx, `SELECT canonical_identity_json FROM lab_specifications WHERE id=?`, id).Scan(&storedCanonical); err != nil {
		return "", err
	}
	if storedCanonical != string(canonicalIdentity) {
		return "", fmt.Errorf("specification identity conflict for %s", id)
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return id, nil
}

func (l *Laboratory) CreateRun(ctx context.Context, specificationID, projectID, experimentID string, options lab.RunOptions) (lab.RunRecord, error) {
	if err := l.requireExecute(); err != nil {
		return lab.RunRecord{}, err
	}
	if projectID == "" || experimentID == "" {
		return lab.RunRecord{}, fmt.Errorf("project ID and experiment ID are required")
	}
	if err := l.store.RequireProject(ctx, projectID); err != nil {
		return lab.RunRecord{}, err
	}
	tx, err := l.store.db.BeginTx(ctx, nil)
	if err != nil {
		return lab.RunRecord{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM lab_specifications WHERE id=?`, specificationID).Scan(&exists); err != nil {
		return lab.RunRecord{}, err
	}
	if exists == 0 {
		return lab.RunRecord{}, fmt.Errorf("specification %q does not exist", specificationID)
	}
	replicate := options.ReplicateIndex
	if replicate == 0 {
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(replicate_index),0)+1 FROM lab_runs WHERE specification_id=?`, specificationID).Scan(&replicate); err != nil {
			return lab.RunRecord{}, err
		}
	}
	if replicate < 1 {
		return lab.RunRecord{}, fmt.Errorf("replicate index must be positive")
	}
	run := lab.RunRecord{ID: newRunID(), ReplicateIndex: replicate, CreatedAt: now(), ParentRunID: options.ParentRunID}
	if _, err := tx.ExecContext(ctx, `INSERT INTO lab_runs(id,specification_id,replicate_index,created_at,parent_run_id) VALUES(?,?,?,?,?)`, run.ID, specificationID, run.ReplicateIndex, run.CreatedAt, nullable(run.ParentRunID)); err != nil {
		return lab.RunRecord{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO project_experiment_runs(project_id,experiment_id,run_id,relation,created_at) VALUES(?,?,?,'evidence',?)`, projectID, experimentID, run.ID, now()); err != nil {
		return lab.RunRecord{}, err
	}
	if err := tx.Commit(); err != nil {
		return lab.RunRecord{}, err
	}
	return run, nil
}

func (l *Laboratory) StartAttempt(ctx context.Context, runID string, options lab.StartOptions) (lab.AttemptInfo, lab.ObservationSink, error) {
	if err := l.requireExecute(); err != nil {
		return lab.AttemptInfo{}, nil, err
	}
	if !observationNamePattern.MatchString(options.Runner.Name) || strings.TrimSpace(options.Runner.ResolvedVersion) == "" {
		return lab.AttemptInfo{}, nil, fmt.Errorf("runner name and resolved version are required")
	}
	environment, err := canonicalObject(options.Environment, `{}`)
	if err != nil {
		return lab.AttemptInfo{}, nil, fmt.Errorf("attempt environment: %w", err)
	}
	tx, err := l.store.db.BeginTx(ctx, nil)
	if err != nil {
		return lab.AttemptInfo{}, nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := ensureRunOpenTx(ctx, tx, runID); err != nil {
		return lab.AttemptInfo{}, nil, err
	}
	var active int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM lab_run_attempts a LEFT JOIN lab_attempt_summaries s ON s.attempt_id=a.id WHERE a.run_id=? AND s.attempt_id IS NULL`, runID).Scan(&active); err != nil {
		return lab.AttemptInfo{}, nil, err
	}
	if active != 0 {
		return lab.AttemptInfo{}, nil, fmt.Errorf("run %s already has an active attempt", runID)
	}
	var index int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(attempt_index),0)+1 FROM lab_run_attempts WHERE run_id=?`, runID).Scan(&index); err != nil {
		return lab.AttemptInfo{}, nil, err
	}
	attempt := lab.AttemptInfo{ID: newAttemptID(), Index: index, CreatedAt: now()}
	if _, err := tx.ExecContext(ctx, `INSERT INTO lab_run_attempts(id,run_id,attempt_index,runner_name,requested_runner_version,resolved_runner_version,environment_json,created_at) VALUES(?,?,?,?,?,?,?,?)`, attempt.ID, runID, attempt.Index, options.Runner.Name, nullable(options.Runner.RequestedVersion), options.Runner.ResolvedVersion, environment, attempt.CreatedAt); err != nil {
		return lab.AttemptInfo{}, nil, err
	}
	if err := tx.Commit(); err != nil {
		return lab.AttemptInfo{}, nil, err
	}
	return attempt, &observationSink{laboratory: l, attemptID: attempt.ID}, nil
}

func (l *Laboratory) CloseRun(ctx context.Context, runID, status, selectedAttemptID string, payload json.RawMessage) error {
	if err := l.requireExecute(); err != nil {
		return err
	}
	if !terminalStatus[status] {
		return fmt.Errorf("invalid run status %q", status)
	}
	if status == "succeeded" && selectedAttemptID == "" {
		return fmt.Errorf("succeeded run requires a selected attempt")
	}
	if status != "succeeded" && selectedAttemptID != "" {
		return fmt.Errorf("only a succeeded run may select an attempt")
	}
	canonicalPayload, err := canonicalRaw(payload, `{}`)
	if err != nil {
		return fmt.Errorf("run summary payload: %w", err)
	}
	tx, err := l.store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := ensureRunOpenTx(ctx, tx, runID); err != nil {
		return err
	}
	var active int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM lab_run_attempts a LEFT JOIN lab_attempt_summaries s ON s.attempt_id=a.id WHERE a.run_id=? AND s.attempt_id IS NULL`, runID).Scan(&active); err != nil {
		return err
	}
	if active != 0 {
		return fmt.Errorf("run %s has %d non-terminal attempt(s)", runID, active)
	}
	if selectedAttemptID != "" {
		var selectedStatus string
		if err := tx.QueryRowContext(ctx, `SELECT s.status FROM lab_run_attempts a JOIN lab_attempt_summaries s ON s.attempt_id=a.id WHERE a.run_id=? AND a.id=?`, runID, selectedAttemptID).Scan(&selectedStatus); err != nil {
			return fmt.Errorf("selected attempt: %w", err)
		}
		if selectedStatus != "succeeded" {
			return fmt.Errorf("selected attempt %s has status %q", selectedAttemptID, selectedStatus)
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO lab_run_summaries(run_id,selected_attempt_id,status,summary_json,recorded_at) VALUES(?,?,?,?,?)`, runID, nullable(selectedAttemptID), status, canonicalPayload, now()); err != nil {
		if isConstraint(err) {
			return fmt.Errorf("%w: %s", lab.ErrRunClosed, runID)
		}
		return err
	}
	return tx.Commit()
}

func (l *Laboratory) AttemptSummary(ctx context.Context, attemptID string) (lab.AttemptSummary, error) {
	var summary lab.AttemptSummary
	var producer sql.NullString
	var payload string
	err := l.store.db.QueryRowContext(ctx, `SELECT status,producer_finished_at,recorded_at,summary_json FROM lab_attempt_summaries WHERE attempt_id=?`, attemptID).Scan(&summary.Status, &producer, &summary.RecordedAt, &payload)
	if producer.Valid {
		summary.ProducerFinishedAt = producer.String
	}
	summary.Payload = json.RawMessage(payload)
	return summary, err
}

func (l *Laboratory) ExportRun(ctx context.Context, runID string) (*lab.RunExport, error) {
	export, err := l.store.GetRunExport(ctx, runID)
	if err != nil {
		return nil, err
	}
	if err := lab.ValidateRunExport(*export); err != nil {
		return nil, fmt.Errorf("validate exported run: %w", err)
	}
	return export, nil
}

func (l *Laboratory) requireExecute() error {
	if l.store.mode != ModeExecute {
		return fmt.Errorf("laboratory mode %q does not permit execution", l.store.mode)
	}
	return nil
}

type observationSink struct {
	laboratory *Laboratory
	attemptID  string
}

func (s *observationSink) AppendEvent(ctx context.Context, input lab.EventInput) (lab.EventRecord, error) {
	if !observationEventPattern.MatchString(input.Type) {
		return lab.EventRecord{}, fmt.Errorf("invalid event type %q", input.Type)
	}
	if input.ProducerSequence != nil && *input.ProducerSequence < 1 {
		return lab.EventRecord{}, fmt.Errorf("producer sequence must be positive")
	}
	if input.ProducerOccurredAt != "" {
		if _, err := time.Parse(time.RFC3339Nano, input.ProducerOccurredAt); err != nil {
			return lab.EventRecord{}, fmt.Errorf("producer timestamp: %w", err)
		}
	}
	payload, err := canonicalRaw(input.Payload, `{}`)
	if err != nil {
		return lab.EventRecord{}, fmt.Errorf("event payload: %w", err)
	}
	tx, err := s.laboratory.store.db.BeginTx(ctx, nil)
	if err != nil {
		return lab.EventRecord{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := ensureAttemptWritableTx(ctx, tx, s.attemptID); err != nil {
		return lab.EventRecord{}, err
	}
	sequence, err := nextValueTx(ctx, tx, `SELECT COALESCE(MAX(sequence),0)+1 FROM lab_events WHERE attempt_id=?`, s.attemptID)
	if err != nil {
		return lab.EventRecord{}, err
	}
	event := lab.EventRecord{Sequence: sequence, Type: input.Type, ProducerSequence: input.ProducerSequence, ProducerOccurredAt: input.ProducerOccurredAt, RecordedAt: now(), Payload: json.RawMessage(payload)}
	if _, err := tx.ExecContext(ctx, `INSERT INTO lab_events(attempt_id,sequence,event_type,producer_sequence,producer_occurred_at,recorded_at,payload_json) VALUES(?,?,?,?,?,?,?)`, s.attemptID, event.Sequence, event.Type, nullableInt(event.ProducerSequence), nullable(event.ProducerOccurredAt), event.RecordedAt, payload); err != nil {
		return lab.EventRecord{}, err
	}
	if err := tx.Commit(); err != nil {
		return lab.EventRecord{}, err
	}
	return event, nil
}

func (s *observationSink) RecordArtifact(ctx context.Context, input lab.ArtifactInput) (lab.RunArtifact, error) {
	if !observationRolePattern.MatchString(input.Role) || !observationNamePattern.MatchString(input.Kind) {
		return lab.RunArtifact{}, fmt.Errorf("invalid artifact role or kind")
	}
	metadata, err := canonicalObject(input.Metadata, `{}`)
	if err != nil {
		return lab.RunArtifact{}, fmt.Errorf("artifact metadata: %w", err)
	}
	resolved, err := lab.ResolveArtifactPath(s.laboratory.ArtifactRoot(), input.URI)
	if err != nil {
		return lab.RunArtifact{}, err
	}
	var digest string
	var size int64
	if input.SchemaVersion == lab.ArtifactTreeSchemaVersion {
		digest, size, err = lab.VerifyArtifactTree(resolved)
	} else {
		var info os.FileInfo
		info, err = os.Stat(resolved)
		if err == nil && !info.Mode().IsRegular() {
			err = fmt.Errorf("artifact is not a regular file")
		}
		if err == nil {
			size = info.Size()
			digest, err = lab.DigestFile(resolved)
		}
	}
	if err != nil {
		return lab.RunArtifact{}, fmt.Errorf("verify artifact %q: %w", input.URI, err)
	}
	tx, err := s.laboratory.store.db.BeginTx(ctx, nil)
	if err != nil {
		return lab.RunArtifact{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := ensureAttemptWritableTx(ctx, tx, s.attemptID); err != nil {
		return lab.RunArtifact{}, err
	}
	ordinal, err := nextValueTx(ctx, tx, `SELECT COALESCE(MAX(ordinal),0)+1 FROM lab_artifacts WHERE attempt_id=?`, s.attemptID)
	if err != nil {
		return lab.RunArtifact{}, err
	}
	artifact := lab.RunArtifact{Ordinal: ordinal, Role: input.Role, Kind: input.Kind, ID: input.ID, URI: input.URI, Digest: digest, SizeBytes: size, SchemaVersion: input.SchemaVersion, MediaType: input.MediaType, Metadata: json.RawMessage(metadata), Verification: lab.ArtifactVerification{Status: "verified", VerifiedAt: now()}}
	verification, err := lab.CanonicalJSON(artifact.Verification)
	if err != nil {
		return lab.RunArtifact{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO lab_artifacts(attempt_id,ordinal,role,kind,artifact_id,uri,digest,size_bytes,schema_version,media_type,metadata_json,verified_at,verification_json) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`, s.attemptID, artifact.Ordinal, artifact.Role, artifact.Kind, nullable(artifact.ID), artifact.URI, artifact.Digest, artifact.SizeBytes, nullable(artifact.SchemaVersion), nullable(artifact.MediaType), metadata, artifact.Verification.VerifiedAt, string(verification)); err != nil {
		return lab.RunArtifact{}, err
	}
	if err := tx.Commit(); err != nil {
		return lab.RunArtifact{}, err
	}
	return artifact, nil
}

func (s *observationSink) RecordMetric(ctx context.Context, input lab.MetricInput) (lab.MetricRecord, error) {
	if !observationNamePattern.MatchString(input.Name) {
		return lab.MetricRecord{}, fmt.Errorf("invalid metric name %q", input.Name)
	}
	kind, err := lab.JSONValueKind(input.Value)
	if err != nil {
		return lab.MetricRecord{}, fmt.Errorf("metric value: %w", err)
	}
	if input.NumericProjection != nil && (math.IsInf(*input.NumericProjection, 0) || math.IsNaN(*input.NumericProjection)) {
		return lab.MetricRecord{}, fmt.Errorf("numeric projection must be finite")
	}
	value, err := canonicalRaw(input.Value, `null`)
	if err != nil {
		return lab.MetricRecord{}, err
	}
	metadata, err := canonicalObject(input.Metadata, `{}`)
	if err != nil {
		return lab.MetricRecord{}, fmt.Errorf("metric metadata: %w", err)
	}
	tx, err := s.laboratory.store.db.BeginTx(ctx, nil)
	if err != nil {
		return lab.MetricRecord{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := ensureAttemptWritableTx(ctx, tx, s.attemptID); err != nil {
		return lab.MetricRecord{}, err
	}
	ordinal, err := nextValueTx(ctx, tx, `SELECT COALESCE(MAX(ordinal),0)+1 FROM lab_metrics WHERE attempt_id=?`, s.attemptID)
	if err != nil {
		return lab.MetricRecord{}, err
	}
	metric := lab.MetricRecord{Ordinal: ordinal, Name: input.Name, Scope: input.Scope, ValueKind: kind, Value: json.RawMessage(value), NumericProjection: input.NumericProjection, TextProjection: input.TextProjection, Unit: input.Unit, Metadata: json.RawMessage(metadata), SupersedesOrdinal: input.SupersedesOrdinal}
	if _, err := tx.ExecContext(ctx, `INSERT INTO lab_metrics(attempt_id,ordinal,name,scope,value_kind,value_json,numeric_projection,text_projection,unit,metadata_json,supersedes_ordinal) VALUES(?,?,?,?,?,?,?,?,?,?,?)`, s.attemptID, metric.Ordinal, metric.Name, nullable(metric.Scope), metric.ValueKind, value, nullableFloat(metric.NumericProjection), nullable(metric.TextProjection), nullable(metric.Unit), metadata, nullableInt(metric.SupersedesOrdinal)); err != nil {
		return lab.MetricRecord{}, err
	}
	if err := tx.Commit(); err != nil {
		return lab.MetricRecord{}, err
	}
	return metric, nil
}

func (s *observationSink) RecordTrace(ctx context.Context, input lab.TraceInput) (lab.TraceRecord, error) {
	if !traceKindPattern.MatchString(input.Kind) {
		return lab.TraceRecord{}, fmt.Errorf("invalid trace kind %q", input.Kind)
	}
	value, err := canonicalRaw(input.Value, `null`)
	if err != nil {
		return lab.TraceRecord{}, fmt.Errorf("trace value: %w", err)
	}
	tx, err := s.laboratory.store.db.BeginTx(ctx, nil)
	if err != nil {
		return lab.TraceRecord{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := ensureAttemptWritableTx(ctx, tx, s.attemptID); err != nil {
		return lab.TraceRecord{}, err
	}
	ordinal, err := nextValueTx(ctx, tx, `SELECT COALESCE(MAX(ordinal),0)+1 FROM lab_traces WHERE attempt_id=?`, s.attemptID)
	if err != nil {
		return lab.TraceRecord{}, err
	}
	trace := lab.TraceRecord{Ordinal: ordinal, Kind: input.Kind, Value: json.RawMessage(value)}
	if _, err := tx.ExecContext(ctx, `INSERT INTO lab_traces(attempt_id,trace_kind,ordinal,trace_json) VALUES(?,?,?,?)`, s.attemptID, trace.Kind, trace.Ordinal, value); err != nil {
		return lab.TraceRecord{}, err
	}
	if err := tx.Commit(); err != nil {
		return lab.TraceRecord{}, err
	}
	return trace, nil
}

func (s *observationSink) CompleteAttempt(ctx context.Context, summary lab.AttemptSummary) error {
	if !terminalStatus[summary.Status] {
		return fmt.Errorf("invalid attempt status %q", summary.Status)
	}
	if summary.ProducerFinishedAt != "" {
		if _, err := time.Parse(time.RFC3339Nano, summary.ProducerFinishedAt); err != nil {
			return fmt.Errorf("producer finished timestamp: %w", err)
		}
	}
	payload, err := canonicalRaw(summary.Payload, `{}`)
	if err != nil {
		return fmt.Errorf("attempt summary payload: %w", err)
	}
	tx, err := s.laboratory.store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := ensureAttemptWritableTx(ctx, tx, s.attemptID); err != nil {
		return err
	}
	if summary.Status == "succeeded" {
		if err := validateRequiredMeasuresTx(ctx, tx, s.attemptID); err != nil {
			return fmt.Errorf("complete successful attempt: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO lab_attempt_summaries(attempt_id,status,summary_json,producer_finished_at,recorded_at) VALUES(?,?,?,?,?)`, s.attemptID, summary.Status, payload, nullable(summary.ProducerFinishedAt), now()); err != nil {
		if isConstraint(err) {
			return fmt.Errorf("%w: %s", lab.ErrAttemptTerminal, s.attemptID)
		}
		return err
	}
	return tx.Commit()
}

func validateRequiredMeasuresTx(ctx context.Context, tx *sql.Tx, attemptID string) error {
	var canonicalIdentity string
	if err := tx.QueryRowContext(ctx, `SELECT s.canonical_identity_json FROM lab_run_attempts a JOIN lab_runs r ON r.id=a.run_id JOIN lab_specifications s ON s.id=r.specification_id WHERE a.id=?`, attemptID).Scan(&canonicalIdentity); err != nil {
		return err
	}
	var identity lab.ExecutionIdentity
	if err := json.Unmarshal([]byte(canonicalIdentity), &identity); err != nil {
		return err
	}
	for _, measure := range identity.RequestedMeasures {
		if !measure.Required {
			continue
		}
		var valueKind string
		var unit sql.NullString
		err := tx.QueryRowContext(ctx, `SELECT value_kind,unit FROM lab_metrics WHERE attempt_id=? AND name=? ORDER BY ordinal DESC LIMIT 1`, attemptID, measure.Name).Scan(&valueKind, &unit)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("required measure %q is missing", measure.Name)
		}
		if err != nil {
			return err
		}
		if valueKind != measure.ValueKind {
			return fmt.Errorf("required measure %q has value kind %q, expected %q", measure.Name, valueKind, measure.ValueKind)
		}
		if unit.String != measure.Unit {
			return fmt.Errorf("required measure %q has unit %q, expected %q", measure.Name, unit.String, measure.Unit)
		}
	}
	return nil
}

func ensureAttemptWritableTx(ctx context.Context, tx *sql.Tx, attemptID string) error {
	var exists, terminal int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM lab_run_attempts WHERE id=?`, attemptID).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return fmt.Errorf("attempt %q does not exist", attemptID)
	}
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM lab_attempt_summaries WHERE attempt_id=?`, attemptID).Scan(&terminal); err != nil {
		return err
	}
	if terminal != 0 {
		return fmt.Errorf("%w: %s", lab.ErrAttemptTerminal, attemptID)
	}
	return nil
}

func ensureRunOpenTx(ctx context.Context, tx *sql.Tx, runID string) error {
	var exists, closed int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM lab_runs WHERE id=?`, runID).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return fmt.Errorf("run %q does not exist", runID)
	}
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM lab_run_summaries WHERE run_id=?`, runID).Scan(&closed); err != nil {
		return err
	}
	if closed != 0 {
		return fmt.Errorf("%w: %s", lab.ErrRunClosed, runID)
	}
	return nil
}

func nextValueTx(ctx context.Context, tx *sql.Tx, query string, attemptID string) (int64, error) {
	var value int64
	err := tx.QueryRowContext(ctx, query, attemptID).Scan(&value)
	return value, err
}

func canonicalObject(raw json.RawMessage, fallback string) (string, error) {
	if len(raw) == 0 {
		raw = json.RawMessage(fallback)
	}
	kind, err := lab.JSONValueKind(raw)
	if err != nil {
		return "", err
	}
	if kind != "object" {
		return "", fmt.Errorf("expected JSON object, got %s", kind)
	}
	return canonicalRaw(raw, fallback)
}

func isConstraint(err error) bool {
	return err != nil && (strings.Contains(err.Error(), "constraint failed") || strings.Contains(err.Error(), "UNIQUE constraint"))
}

func classifyAttemptFailure(err error) (string, string) {
	switch {
	case err == nil:
		return "failed", "missing-terminal-summary"
	case errors.Is(err, context.Canceled):
		return "cancelled", "cancelled"
	case errors.Is(err, context.DeadlineExceeded):
		return "failed", "timeout"
	case errors.Is(err, lab.ErrLaunchFailure):
		return "failed", "launch-failure"
	default:
		return "failed", "runner-error"
	}
}
