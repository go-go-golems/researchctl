package labrunner

import (
	"context"
	"encoding/json"

	ragspec "github.com/go-go-golems/researchctl/pkg/rag/spec"
)

const RunnerVersion = ragspec.RunnerVersion

type Capabilities struct {
	EmbedderConfigured bool `json:"embedderConfigured"`
	RerankerConfigured bool `json:"rerankerConfigured"`
}

type ResolvedInput struct {
	Role     string            `json:"role"`
	Kind     string            `json:"kind"`
	ID       string            `json:"id,omitempty"`
	Manifest json.RawMessage   `json:"manifest,omitempty"`
	Path     string            `json:"path,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

type ResolvedInputs struct {
	ByRole map[string]ResolvedInput `json:"byRole"`
}

type InputResolver interface {
	Resolve(context.Context, []InputReference) (ResolvedInputs, error)
}

type InputReference struct {
	Role          string            `json:"role"`
	Kind          string            `json:"kind"`
	ID            string            `json:"id,omitempty"`
	Digest        string            `json:"digest,omitempty"`
	SizeBytes     *int64            `json:"sizeBytes,omitempty"`
	URI           string            `json:"uri,omitempty"`
	CatalogSource string            `json:"catalogSource,omitempty"`
	CatalogID     string            `json:"catalogId,omitempty"`
	SchemaVersion string            `json:"schemaVersion,omitempty"`
	MediaType     string            `json:"mediaType,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
}

type ExecutionRequest struct {
	Specification ragspec.Specification `json:"specification"`
	Inputs        ResolvedInputs        `json:"inputs"`
	DatasetSplit  string                `json:"datasetSplit"`
}

type Executor interface {
	Capabilities() Capabilities
	Execute(context.Context, ExecutionRequest, Observer) error
}

type Observer interface {
	Event(context.Context, Event) error
	QueryTrace(context.Context, ragspec.QueryTrace) error
	Metric(context.Context, Metric) error
	Artifact(context.Context, Artifact) error
}

type Event struct {
	Type               string          `json:"type"`
	ProducerSequence   *int64          `json:"producerSequence,omitempty"`
	ProducerOccurredAt string          `json:"producerOccurredAt,omitempty"`
	Payload            json.RawMessage `json:"payload"`
}

type Metric struct {
	Name     string          `json:"name"`
	Value    json.RawMessage `json:"value"`
	Numeric  *float64        `json:"numericProjection,omitempty"`
	Text     string          `json:"textProjection,omitempty"`
	Unit     string          `json:"unit,omitempty"`
	Metadata json.RawMessage `json:"metadata,omitempty"`
}

type Artifact struct {
	Role          string          `json:"role"`
	Kind          string          `json:"kind"`
	Name          string          `json:"name"`
	SchemaVersion string          `json:"schemaVersion,omitempty"`
	MediaType     string          `json:"mediaType,omitempty"`
	Metadata      json.RawMessage `json:"metadata,omitempty"`
	Data          []byte          `json:"data"`
}
