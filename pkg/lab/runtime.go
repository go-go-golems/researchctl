package lab

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

type OpenMode string

const (
	ModeReadOnly  OpenMode = "read-only"
	ModeReadWrite OpenMode = "read-write"
	ModeExecute   OpenMode = "execute"
)

var (
	ErrAttemptTerminal = errors.New("laboratory attempt is terminal")
	ErrRunClosed       = errors.New("laboratory run is closed")
	ErrLaunchFailure   = errors.New("runner launch failure")
)

type DomainVersion struct {
	Domain        string `json:"domain" yaml:"domain"`
	SchemaVersion string `json:"schemaVersion" yaml:"schemaVersion"`
}

type AttemptRequest struct {
	Specification SpecificationRecord `json:"specification" yaml:"specification"`
	Run           RunRecord           `json:"run" yaml:"run"`
	AttemptID     string              `json:"attemptId" yaml:"attemptId"`
	AttemptIndex  int64               `json:"attemptIndex" yaml:"attemptIndex"`
	ArtifactRoot  string              `json:"artifactRoot" yaml:"artifactRoot"`
}

type EventInput struct {
	Type               string          `json:"type" yaml:"type"`
	ProducerSequence   *int64          `json:"producerSequence,omitempty" yaml:"producerSequence,omitempty"`
	ProducerOccurredAt string          `json:"producerOccurredAt,omitempty" yaml:"producerOccurredAt,omitempty"`
	Payload            json.RawMessage `json:"payload" yaml:"payload"`
}

type ArtifactInput struct {
	Role          string          `json:"role" yaml:"role"`
	Kind          string          `json:"kind" yaml:"kind"`
	ID            string          `json:"id,omitempty" yaml:"id,omitempty"`
	URI           string          `json:"uri" yaml:"uri"`
	SchemaVersion string          `json:"schemaVersion,omitempty" yaml:"schemaVersion,omitempty"`
	MediaType     string          `json:"mediaType,omitempty" yaml:"mediaType,omitempty"`
	Metadata      json.RawMessage `json:"metadata,omitempty" yaml:"metadata,omitempty"`
}

type MetricInput struct {
	Name              string          `json:"name" yaml:"name"`
	Scope             string          `json:"scope,omitempty" yaml:"scope,omitempty"`
	Value             json.RawMessage `json:"value" yaml:"value"`
	NumericProjection *float64        `json:"numericProjection,omitempty" yaml:"numericProjection,omitempty"`
	TextProjection    string          `json:"textProjection,omitempty" yaml:"textProjection,omitempty"`
	Unit              string          `json:"unit,omitempty" yaml:"unit,omitempty"`
	Metadata          json.RawMessage `json:"metadata,omitempty" yaml:"metadata,omitempty"`
	SupersedesOrdinal *int64          `json:"supersedesOrdinal,omitempty" yaml:"supersedesOrdinal,omitempty"`
}

type TraceInput struct {
	Kind  string          `json:"kind" yaml:"kind"`
	Value json.RawMessage `json:"value" yaml:"value"`
}

type Runner interface {
	Name() string
	Version() string
	Domains() []DomainVersion
	Start(context.Context, AttemptRequest, ObservationSink) error
}

type ObservationSink interface {
	AppendEvent(context.Context, EventInput) (EventRecord, error)
	RecordArtifact(context.Context, ArtifactInput) (RunArtifact, error)
	RecordMetric(context.Context, MetricInput) (MetricRecord, error)
	RecordTrace(context.Context, TraceInput) (TraceRecord, error)
	CompleteAttempt(context.Context, AttemptSummary) error
}

type RunOptions struct {
	ReplicateIndex int64  `json:"replicateIndex,omitempty" yaml:"replicateIndex,omitempty"`
	ParentRunID    string `json:"parentRunId,omitempty" yaml:"parentRunId,omitempty"`
}

type StartOptions struct {
	Runner      RunnerRecord    `json:"runner" yaml:"runner"`
	Environment json.RawMessage `json:"environment" yaml:"environment"`
}

type ExecuteOptions struct {
	Run         RunOptions      `json:"run" yaml:"run"`
	MaxAttempts int             `json:"maxAttempts,omitempty" yaml:"maxAttempts,omitempty"`
	Timeout     time.Duration   `json:"-" yaml:"-"`
	Environment json.RawMessage `json:"environment,omitempty" yaml:"environment,omitempty"`
}

type AttemptInfo struct {
	ID        string `json:"id" yaml:"id"`
	Index     int64  `json:"index" yaml:"index"`
	Status    string `json:"status" yaml:"status"`
	CreatedAt string `json:"createdAt" yaml:"createdAt"`
}

type ExecutionResult struct {
	SpecificationID   string        `json:"specificationId" yaml:"specificationId"`
	RunID             string        `json:"runId" yaml:"runId"`
	Status            string        `json:"status" yaml:"status"`
	SelectedAttemptID string        `json:"selectedAttemptId,omitempty" yaml:"selectedAttemptId,omitempty"`
	Attempts          []AttemptInfo `json:"attempts" yaml:"attempts"`
	Export            *RunExport    `json:"export,omitempty" yaml:"export,omitempty"`
}
