// Package lab defines the domain-neutral research laboratory contracts.
package lab

import "encoding/json"

const (
	ExecutionSpecSchemaVersion = "researchctl-execution-spec/v1"
	ExecutionIdentityScheme    = "researchctl-execution-identity/v1"
	RunExportSchemaVersion     = "researchctl-run-export/v1"
	ArtifactTreeSchemaVersion  = "researchctl-artifact-tree/v1"
)

type CatalogRef struct {
	Namespace string `json:"namespace" yaml:"namespace"`
	ID        string `json:"id" yaml:"id"`
}

type ArtifactRef struct {
	Role          string            `json:"role" yaml:"role"`
	Kind          string            `json:"kind" yaml:"kind"`
	ID            string            `json:"id,omitempty" yaml:"id,omitempty"`
	Digest        string            `json:"digest,omitempty" yaml:"digest,omitempty"`
	SizeBytes     *int64            `json:"sizeBytes,omitempty" yaml:"sizeBytes,omitempty"`
	SchemaVersion string            `json:"schemaVersion,omitempty" yaml:"schemaVersion,omitempty"`
	URI           string            `json:"uri,omitempty" yaml:"uri,omitempty"`
	MediaType     string            `json:"mediaType,omitempty" yaml:"mediaType,omitempty"`
	Catalog       *CatalogRef       `json:"catalog,omitempty" yaml:"catalog,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty" yaml:"metadata,omitempty"`
}

type MeasureDefinition struct {
	Name      string          `json:"name" yaml:"name"`
	ValueKind string          `json:"valueKind" yaml:"valueKind"`
	Unit      string          `json:"unit,omitempty" yaml:"unit,omitempty"`
	Required  bool            `json:"required" yaml:"required"`
	Config    json.RawMessage `json:"config,omitempty" yaml:"config,omitempty"`
}

type ExecutionIdentity struct {
	SchemaVersion       string              `json:"schemaVersion" yaml:"schemaVersion"`
	IdentityScheme      string              `json:"identityScheme" yaml:"identityScheme"`
	Domain              string              `json:"domain" yaml:"domain"`
	DomainSchemaVersion string              `json:"domainSchemaVersion" yaml:"domainSchemaVersion"`
	Inputs              []ArtifactRef       `json:"inputs" yaml:"inputs"`
	DomainConfig        json.RawMessage     `json:"domainConfig" yaml:"domainConfig"`
	RequestedMeasures   []MeasureDefinition `json:"requestedMeasures" yaml:"requestedMeasures"`
	Factors             json.RawMessage     `json:"factors,omitempty" yaml:"factors,omitempty"`
}

type SpecificationRecord struct {
	ID                string            `json:"id" yaml:"id"`
	IdentityScheme    string            `json:"identityScheme" yaml:"identityScheme"`
	CanonicalIdentity ExecutionIdentity `json:"canonicalIdentity" yaml:"canonicalIdentity"`
	DisplayName       string            `json:"displayName" yaml:"displayName"`
	Provenance        json.RawMessage   `json:"provenance,omitempty" yaml:"provenance,omitempty"`
	Labels            map[string]string `json:"labels,omitempty" yaml:"labels,omitempty"`
}

type ExportSource struct {
	Namespace     string `json:"namespace" yaml:"namespace"`
	ExternalRunID string `json:"externalRunId" yaml:"externalRunId"`
}

type RunRecord struct {
	ID             string `json:"id" yaml:"id"`
	ReplicateIndex int64  `json:"replicateIndex" yaml:"replicateIndex"`
	CreatedAt      string `json:"createdAt" yaml:"createdAt"`
	ParentRunID    string `json:"parentRunId,omitempty" yaml:"parentRunId,omitempty"`
}

type RunnerRecord struct {
	Name             string `json:"name" yaml:"name"`
	RequestedVersion string `json:"requestedVersion,omitempty" yaml:"requestedVersion,omitempty"`
	ResolvedVersion  string `json:"resolvedVersion" yaml:"resolvedVersion"`
}

type EventRecord struct {
	Sequence           int64           `json:"sequence" yaml:"sequence"`
	Type               string          `json:"type" yaml:"type"`
	ProducerSequence   *int64          `json:"producerSequence,omitempty" yaml:"producerSequence,omitempty"`
	ProducerOccurredAt string          `json:"producerOccurredAt,omitempty" yaml:"producerOccurredAt,omitempty"`
	RecordedAt         string          `json:"recordedAt" yaml:"recordedAt"`
	Payload            json.RawMessage `json:"payload" yaml:"payload"`
}

type ArtifactVerification struct {
	Status     string `json:"status" yaml:"status"`
	VerifiedAt string `json:"verifiedAt" yaml:"verifiedAt"`
}

type RunArtifact struct {
	Ordinal       int64                `json:"ordinal" yaml:"ordinal"`
	Role          string               `json:"role" yaml:"role"`
	Kind          string               `json:"kind" yaml:"kind"`
	ID            string               `json:"id,omitempty" yaml:"id,omitempty"`
	URI           string               `json:"uri" yaml:"uri"`
	Digest        string               `json:"digest" yaml:"digest"`
	SizeBytes     int64                `json:"sizeBytes" yaml:"sizeBytes"`
	SchemaVersion string               `json:"schemaVersion,omitempty" yaml:"schemaVersion,omitempty"`
	MediaType     string               `json:"mediaType,omitempty" yaml:"mediaType,omitempty"`
	Metadata      json.RawMessage      `json:"metadata,omitempty" yaml:"metadata,omitempty"`
	Verification  ArtifactVerification `json:"verification" yaml:"verification"`
}

type MetricRecord struct {
	Ordinal           int64           `json:"ordinal" yaml:"ordinal"`
	Name              string          `json:"name" yaml:"name"`
	Scope             string          `json:"scope,omitempty" yaml:"scope,omitempty"`
	ValueKind         string          `json:"valueKind" yaml:"valueKind"`
	Value             json.RawMessage `json:"value" yaml:"value"`
	NumericProjection *float64        `json:"numericProjection,omitempty" yaml:"numericProjection,omitempty"`
	TextProjection    string          `json:"textProjection,omitempty" yaml:"textProjection,omitempty"`
	Unit              string          `json:"unit,omitempty" yaml:"unit,omitempty"`
	Metadata          json.RawMessage `json:"metadata,omitempty" yaml:"metadata,omitempty"`
	SupersedesOrdinal *int64          `json:"supersedesOrdinal,omitempty" yaml:"supersedesOrdinal,omitempty"`
}

type TraceRecord struct {
	Ordinal int64           `json:"ordinal" yaml:"ordinal"`
	Kind    string          `json:"kind" yaml:"kind"`
	Value   json.RawMessage `json:"value" yaml:"value"`
}

type AttemptSummary struct {
	Status             string          `json:"status" yaml:"status"`
	ProducerFinishedAt string          `json:"producerFinishedAt,omitempty" yaml:"producerFinishedAt,omitempty"`
	RecordedAt         string          `json:"recordedAt" yaml:"recordedAt"`
	Payload            json.RawMessage `json:"payload" yaml:"payload"`
}

type AttemptRecord struct {
	ID              string          `json:"id" yaml:"id"`
	Index           int64           `json:"index" yaml:"index"`
	Runner          RunnerRecord    `json:"runner" yaml:"runner"`
	Environment     json.RawMessage `json:"environment" yaml:"environment"`
	CreatedAt       string          `json:"createdAt" yaml:"createdAt"`
	Events          []EventRecord   `json:"events" yaml:"events"`
	Artifacts       []RunArtifact   `json:"artifacts" yaml:"artifacts"`
	Metrics         []MetricRecord  `json:"metrics" yaml:"metrics"`
	Traces          []TraceRecord   `json:"traces" yaml:"traces"`
	TerminalSummary AttemptSummary  `json:"terminalSummary" yaml:"terminalSummary"`
}

type RunSummary struct {
	Status            string          `json:"status" yaml:"status"`
	SelectedAttemptID *string         `json:"selectedAttemptId" yaml:"selectedAttemptId"`
	RecordedAt        string          `json:"recordedAt" yaml:"recordedAt"`
	Payload           json.RawMessage `json:"payload" yaml:"payload"`
}

type RunExport struct {
	SchemaVersion string              `json:"schemaVersion" yaml:"schemaVersion"`
	Source        ExportSource        `json:"source" yaml:"source"`
	Specification SpecificationRecord `json:"specification" yaml:"specification"`
	Run           RunRecord           `json:"run" yaml:"run"`
	Attempts      []AttemptRecord     `json:"attempts" yaml:"attempts"`
	RunSummary    RunSummary          `json:"runSummary" yaml:"runSummary"`
}

type TreeEntry struct {
	Path      string `json:"path" yaml:"path"`
	Kind      string `json:"kind" yaml:"kind"`
	Digest    string `json:"digest" yaml:"digest"`
	SizeBytes int64  `json:"sizeBytes" yaml:"sizeBytes"`
	MediaType string `json:"mediaType,omitempty" yaml:"mediaType,omitempty"`
}

type ArtifactTree struct {
	SchemaVersion string      `json:"schemaVersion" yaml:"schemaVersion"`
	Entries       []TreeEntry `json:"entries" yaml:"entries"`
}

type ArtifactCheck struct {
	AttemptID string `json:"attemptId" yaml:"attemptId"`
	Ordinal   int64  `json:"ordinal" yaml:"ordinal"`
	URI       string `json:"uri" yaml:"uri"`
	Digest    string `json:"digest" yaml:"digest"`
	SizeBytes int64  `json:"sizeBytes" yaml:"sizeBytes"`
	OK        bool   `json:"ok" yaml:"ok"`
}

type ImportPlan struct {
	ProjectID       string          `json:"projectId" yaml:"projectId"`
	ExperimentID    string          `json:"experimentId" yaml:"experimentId"`
	SpecificationID string          `json:"specificationId" yaml:"specificationId"`
	RunID           string          `json:"runId" yaml:"runId"`
	SourceNamespace string          `json:"sourceNamespace" yaml:"sourceNamespace"`
	ExternalRunID   string          `json:"externalRunId" yaml:"externalRunId"`
	ExportDigest    string          `json:"exportDigest" yaml:"exportDigest"`
	Reused          bool            `json:"reused" yaml:"reused"`
	ExistingRunID   string          `json:"existingRunId,omitempty" yaml:"existingRunId,omitempty"`
	RowCounts       map[string]int  `json:"rowCounts" yaml:"rowCounts"`
	Artifacts       []ArtifactCheck `json:"artifacts" yaml:"artifacts"`
	Warnings        []string        `json:"warnings,omitempty" yaml:"warnings,omitempty"`
	Conflicts       []string        `json:"conflicts,omitempty" yaml:"conflicts,omitempty"`
}
