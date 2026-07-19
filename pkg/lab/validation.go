package lab

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
)

var (
	digestPattern        = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)
	domainPattern        = regexp.MustCompile(`^[a-z][a-z0-9-]{1,63}$`)
	domainVersionPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,63}/v[1-9][0-9]*$`)
	namePattern          = regexp.MustCompile(`^[a-z][a-z0-9._-]{1,127}$`)
	// Event types are versioned, namespaced contracts such as
	// "rag.query.progress/v1". Unlike names of metrics and artifacts they may
	// therefore contain a slash before the version component.
	eventTypePattern = regexp.MustCompile(`^[a-z][a-z0-9._/-]{1,127}$`)
	traceKindPattern = regexp.MustCompile(`^[a-z][a-z0-9._/-]{1,127}$`)
	rolePattern      = regexp.MustCompile(`^[a-z][a-z0-9._-]{1,63}$`)
	runIDPattern     = regexp.MustCompile(`^run_[0-9A-HJKMNP-TV-Z]{26}$`)
	attemptIDPattern = regexp.MustCompile(`^attempt_[0-9A-HJKMNP-TV-Z]{26}$`)
)

var terminalStatuses = map[string]bool{
	"succeeded": true,
	"failed":    true,
	"cancelled": true,
	"abandoned": true,
}

var valueKinds = map[string]bool{
	"null": true, "boolean": true, "number": true, "string": true, "object": true, "array": true,
}

func ValidateExecutionIdentity(identity ExecutionIdentity) error {
	if identity.SchemaVersion != ExecutionSpecSchemaVersion {
		return fmt.Errorf("schemaVersion: expected %q, got %q", ExecutionSpecSchemaVersion, identity.SchemaVersion)
	}
	if identity.IdentityScheme != ExecutionIdentityScheme {
		return fmt.Errorf("identityScheme: expected %q, got %q", ExecutionIdentityScheme, identity.IdentityScheme)
	}
	if !domainPattern.MatchString(identity.Domain) {
		return fmt.Errorf("domain: invalid domain %q", identity.Domain)
	}
	if !domainVersionPattern.MatchString(identity.DomainSchemaVersion) {
		return fmt.Errorf("domainSchemaVersion: invalid version %q", identity.DomainSchemaVersion)
	}
	if err := requireJSONObject(identity.DomainConfig, "domainConfig"); err != nil {
		return err
	}
	if len(identity.Factors) > 0 {
		if err := requireJSONObject(identity.Factors, "factors"); err != nil {
			return err
		}
	}
	for index, input := range identity.Inputs {
		path := fmt.Sprintf("inputs[%d]", index)
		if !rolePattern.MatchString(input.Role) || !namePattern.MatchString(input.Kind) {
			return fmt.Errorf("%s: invalid role or kind", path)
		}
		if input.URI != "" {
			if err := validateRelativeArtifactURI(input.URI); err != nil {
				return fmt.Errorf("%s.uri: %w", path, err)
			}
		}
		if input.Digest == "" && input.Catalog == nil {
			return fmt.Errorf("%s: digest or catalog is required", path)
		}
		if input.Digest != "" && !digestPattern.MatchString(input.Digest) {
			return fmt.Errorf("%s.digest: invalid SHA-256 digest", path)
		}
		if input.SizeBytes != nil && *input.SizeBytes < 0 {
			return fmt.Errorf("%s.sizeBytes: must be non-negative", path)
		}
		if input.Catalog != nil && (strings.TrimSpace(input.Catalog.Namespace) == "" || strings.TrimSpace(input.Catalog.ID) == "") {
			return fmt.Errorf("%s.catalog: namespace and id are required", path)
		}
	}
	seenMeasures := map[string]bool{}
	for index, measure := range identity.RequestedMeasures {
		path := fmt.Sprintf("requestedMeasures[%d]", index)
		if !namePattern.MatchString(measure.Name) {
			return fmt.Errorf("%s.name: invalid measure name", path)
		}
		if seenMeasures[measure.Name] {
			return fmt.Errorf("%s.name: duplicate measure %q", path, measure.Name)
		}
		seenMeasures[measure.Name] = true
		if !valueKinds[measure.ValueKind] {
			return fmt.Errorf("%s.valueKind: unsupported value kind %q", path, measure.ValueKind)
		}
		if len(measure.Config) > 0 {
			if err := requireJSONObject(measure.Config, path+".config"); err != nil {
				return err
			}
		}
	}
	_, _, err := ExecutionID(identity)
	return err
}

func ValidateRunExport(export RunExport) error {
	if export.SchemaVersion != RunExportSchemaVersion {
		return fmt.Errorf("schemaVersion: expected %q, got %q", RunExportSchemaVersion, export.SchemaVersion)
	}
	if strings.TrimSpace(export.Source.Namespace) == "" || strings.TrimSpace(export.Source.ExternalRunID) == "" {
		return fmt.Errorf("source: namespace and externalRunId are required")
	}
	if export.Specification.IdentityScheme != ExecutionIdentityScheme {
		return fmt.Errorf("specification.identityScheme: unsupported %q", export.Specification.IdentityScheme)
	}
	if strings.TrimSpace(export.Specification.DisplayName) == "" {
		return fmt.Errorf("specification.displayName: required")
	}
	if len(export.Specification.Provenance) > 0 {
		if err := requireJSONObject(export.Specification.Provenance, "specification.provenance"); err != nil {
			return err
		}
	}
	if err := ValidateExecutionIdentity(export.Specification.CanonicalIdentity); err != nil {
		return fmt.Errorf("specification.canonicalIdentity: %w", err)
	}
	specificationID, _, err := ExecutionID(export.Specification.CanonicalIdentity)
	if err != nil {
		return err
	}
	if export.Specification.ID != specificationID {
		return fmt.Errorf("specification.id: expected %q from canonical identity, got %q", specificationID, export.Specification.ID)
	}
	if !runIDPattern.MatchString(export.Run.ID) {
		return fmt.Errorf("run.id: invalid run ID %q", export.Run.ID)
	}
	if export.Run.ParentRunID != "" && !runIDPattern.MatchString(export.Run.ParentRunID) {
		return fmt.Errorf("run.parentRunId: invalid run ID %q", export.Run.ParentRunID)
	}
	if export.Run.ReplicateIndex < 1 {
		return fmt.Errorf("run.replicateIndex: must be positive")
	}
	if err := validateTimestamp(export.Run.CreatedAt, "run.createdAt"); err != nil {
		return err
	}
	if len(export.Attempts) == 0 {
		return fmt.Errorf("attempts: at least one attempt is required")
	}
	attempts := map[string]AttemptRecord{}
	for index, attempt := range export.Attempts {
		path := fmt.Sprintf("attempts[%d]", index)
		if attempt.Index != int64(index+1) {
			return fmt.Errorf("%s.index: expected %d, got %d", path, index+1, attempt.Index)
		}
		if !attemptIDPattern.MatchString(attempt.ID) {
			return fmt.Errorf("%s.id: invalid attempt ID %q", path, attempt.ID)
		}
		if _, exists := attempts[attempt.ID]; exists {
			return fmt.Errorf("%s.id: duplicate attempt ID %q", path, attempt.ID)
		}
		attempts[attempt.ID] = attempt
		if !namePattern.MatchString(attempt.Runner.Name) || strings.TrimSpace(attempt.Runner.ResolvedVersion) == "" {
			return fmt.Errorf("%s.runner: valid name and resolvedVersion are required", path)
		}
		if err := requireJSONObject(attempt.Environment, path+".environment"); err != nil {
			return err
		}
		if err := validateTimestamp(attempt.CreatedAt, path+".createdAt"); err != nil {
			return err
		}
		for eventIndex, event := range attempt.Events {
			if event.Sequence != int64(eventIndex+1) {
				return fmt.Errorf("%s.events[%d].sequence: expected %d, got %d", path, eventIndex, eventIndex+1, event.Sequence)
			}
			if !eventTypePattern.MatchString(event.Type) {
				return fmt.Errorf("%s.events[%d].type: invalid event type", path, eventIndex)
			}
			if err := validateTimestamp(event.RecordedAt, fmt.Sprintf("%s.events[%d].recordedAt", path, eventIndex)); err != nil {
				return err
			}
			if event.ProducerOccurredAt != "" {
				if err := validateTimestamp(event.ProducerOccurredAt, fmt.Sprintf("%s.events[%d].producerOccurredAt", path, eventIndex)); err != nil {
					return err
				}
			}
			if !validJSON(event.Payload) {
				return fmt.Errorf("%s.events[%d].payload: valid JSON is required", path, eventIndex)
			}
		}
		for artifactIndex, artifact := range attempt.Artifacts {
			artifactPath := fmt.Sprintf("%s.artifacts[%d]", path, artifactIndex)
			if artifact.Ordinal != int64(artifactIndex+1) {
				return fmt.Errorf("%s.ordinal: expected %d", artifactPath, artifactIndex+1)
			}
			if !rolePattern.MatchString(artifact.Role) || !namePattern.MatchString(artifact.Kind) {
				return fmt.Errorf("%s: invalid role or kind", artifactPath)
			}
			if err := validateRelativeArtifactURI(artifact.URI); err != nil {
				return fmt.Errorf("%s.uri: %w", artifactPath, err)
			}
			if !digestPattern.MatchString(artifact.Digest) || artifact.SizeBytes < 0 {
				return fmt.Errorf("%s: SHA-256 digest and non-negative size are required", artifactPath)
			}
			if artifact.Verification.Status != "verified" {
				return fmt.Errorf("%s.verification.status: expected verified", artifactPath)
			}
			if err := validateTimestamp(artifact.Verification.VerifiedAt, artifactPath+".verification.verifiedAt"); err != nil {
				return err
			}
			if len(artifact.Metadata) > 0 {
				if err := requireJSONObject(artifact.Metadata, artifactPath+".metadata"); err != nil {
					return err
				}
			}
		}
		for metricIndex, metric := range attempt.Metrics {
			metricPath := fmt.Sprintf("%s.metrics[%d]", path, metricIndex)
			if metric.Ordinal != int64(metricIndex+1) {
				return fmt.Errorf("%s.ordinal: expected %d", metricPath, metricIndex+1)
			}
			if !namePattern.MatchString(metric.Name) || !valueKinds[metric.ValueKind] {
				return fmt.Errorf("%s: invalid name or valueKind", metricPath)
			}
			kind, err := JSONValueKind(metric.Value)
			if err != nil {
				return fmt.Errorf("%s.value: %w", metricPath, err)
			}
			if kind != metric.ValueKind {
				return fmt.Errorf("%s.valueKind: declared %q, actual %q", metricPath, metric.ValueKind, kind)
			}
			if metric.SupersedesOrdinal != nil && (*metric.SupersedesOrdinal < 1 || *metric.SupersedesOrdinal >= metric.Ordinal) {
				return fmt.Errorf("%s.supersedesOrdinal: must refer to an earlier metric", metricPath)
			}
			if len(metric.Metadata) > 0 {
				if err := requireJSONObject(metric.Metadata, metricPath+".metadata"); err != nil {
					return err
				}
			}
		}
		for traceIndex, trace := range attempt.Traces {
			if trace.Ordinal != int64(traceIndex+1) || !traceKindPattern.MatchString(trace.Kind) || !validJSON(trace.Value) {
				return fmt.Errorf("%s.traces[%d]: invalid ordinal, kind, or value", path, traceIndex)
			}
		}
		if !terminalStatuses[attempt.TerminalSummary.Status] {
			return fmt.Errorf("%s.terminalSummary.status: invalid status", path)
		}
		if err := validateTimestamp(attempt.TerminalSummary.RecordedAt, path+".terminalSummary.recordedAt"); err != nil {
			return err
		}
		if attempt.TerminalSummary.ProducerFinishedAt != "" {
			if err := validateTimestamp(attempt.TerminalSummary.ProducerFinishedAt, path+".terminalSummary.producerFinishedAt"); err != nil {
				return err
			}
		}
		if !validJSON(attempt.TerminalSummary.Payload) {
			return fmt.Errorf("%s.terminalSummary.payload: valid JSON is required", path)
		}
	}
	if !terminalStatuses[export.RunSummary.Status] {
		return fmt.Errorf("runSummary.status: invalid status")
	}
	if err := validateTimestamp(export.RunSummary.RecordedAt, "runSummary.recordedAt"); err != nil {
		return err
	}
	if !validJSON(export.RunSummary.Payload) {
		return fmt.Errorf("runSummary.payload: valid JSON is required")
	}
	if export.RunSummary.SelectedAttemptID == nil {
		if export.RunSummary.Status == "succeeded" {
			return fmt.Errorf("runSummary.selectedAttemptId: required for succeeded run")
		}
		return nil
	}
	if export.RunSummary.Status != "succeeded" {
		return fmt.Errorf("runSummary.selectedAttemptId: must be null unless the run succeeded")
	}
	selected, ok := attempts[*export.RunSummary.SelectedAttemptID]
	if !ok {
		return fmt.Errorf("runSummary.selectedAttemptId: unknown attempt %q", *export.RunSummary.SelectedAttemptID)
	}
	if selected.TerminalSummary.Status != export.RunSummary.Status {
		return fmt.Errorf("runSummary.status: selected attempt status is %q", selected.TerminalSummary.Status)
	}
	return nil
}

func JSONValueKind(raw json.RawMessage) (string, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return "", err
	}
	switch value.(type) {
	case nil:
		return "null", nil
	case bool:
		return "boolean", nil
	case json.Number:
		if _, err := CanonicalizeJSON(raw); err != nil {
			return "", err
		}
		return "number", nil
	case string:
		if _, err := CanonicalizeJSON(raw); err != nil {
			return "", err
		}
		return "string", nil
	case map[string]any:
		if _, err := CanonicalizeJSON(raw); err != nil {
			return "", err
		}
		return "object", nil
	case []any:
		if _, err := CanonicalizeJSON(raw); err != nil {
			return "", err
		}
		return "array", nil
	default:
		return "", fmt.Errorf("unsupported JSON value %T", value)
	}
}

func requireJSONObject(raw json.RawMessage, path string) error {
	if len(raw) == 0 {
		return fmt.Errorf("%s: JSON object is required", path)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var object map[string]any
	if err := decoder.Decode(&object); err != nil || object == nil {
		return fmt.Errorf("%s: JSON object is required", path)
	}
	_, err := CanonicalizeJSON(raw)
	return err
}

func validJSON(raw json.RawMessage) bool {
	if len(raw) == 0 || !json.Valid(raw) {
		return false
	}
	_, err := CanonicalizeJSON(raw)
	return err == nil
}

func validateRelativeArtifactURI(value string) error {
	parsed, err := url.Parse(value)
	if err != nil {
		return err
	}
	if parsed.Scheme != "" || parsed.Host != "" || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.Path == "" {
		return fmt.Errorf("must be a non-empty relative path")
	}
	if strings.ContainsRune(parsed.Path, '\x00') || strings.Contains(parsed.Path, "\\") {
		return fmt.Errorf("contains an invalid path character")
	}
	clean := path.Clean(parsed.Path)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") {
		return fmt.Errorf("escapes the artifact root")
	}
	return nil
}

func validateTimestamp(value, path string) error {
	if _, err := time.Parse(time.RFC3339Nano, value); err != nil {
		return fmt.Errorf("%s: invalid RFC3339 timestamp: %w", path, err)
	}
	return nil
}
