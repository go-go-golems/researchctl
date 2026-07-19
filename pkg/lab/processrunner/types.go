// Package processrunner adapts a domain-neutral external process to lab.Runner.
//
// The process receives one researchctl-runner-stdio/v1 request on stdin and
// emits strict NDJSON observation frames on stdout. Domain configuration stays
// opaque to this package; domain workers decode their own canonical config.
package processrunner

import (
	"context"
	"encoding/json"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

const ProtocolVersion = "researchctl-runner-stdio/v1"

type ResolvedInput struct {
	Reference lab.ArtifactRef `json:"reference"`
	Path      string          `json:"path,omitempty"`
}

type InputResolver interface {
	Resolve(context.Context, string, []lab.ArtifactRef) ([]ResolvedInput, error)
}

type Request struct {
	ProtocolVersion string               `json:"protocolVersion"`
	Attempt         WorkerAttemptRequest `json:"attempt"`
	Inputs          []ResolvedInput      `json:"inputs"`
}

type WorkerAttemptRequest struct {
	Specification lab.SpecificationRecord `json:"specification"`
	Run           lab.RunRecord           `json:"run"`
	AttemptID     string                  `json:"attemptId"`
	AttemptIndex  int64                   `json:"attemptIndex"`
}

type Hello struct {
	ProtocolVersion string              `json:"protocolVersion"`
	Runner          lab.RunnerRecord    `json:"runner"`
	Domains         []lab.DomainVersion `json:"domains"`
}

type ArtifactFrame struct {
	Role          string          `json:"role"`
	Kind          string          `json:"kind"`
	ID            string          `json:"id,omitempty"`
	Name          string          `json:"name"`
	SchemaVersion string          `json:"schemaVersion,omitempty"`
	MediaType     string          `json:"mediaType,omitempty"`
	Metadata      json.RawMessage `json:"metadata,omitempty"`
	Data          []byte          `json:"data"`
}

type CompleteFrame struct {
	Status             string          `json:"status"`
	ProducerFinishedAt string          `json:"producerFinishedAt,omitempty"`
	Payload            json.RawMessage `json:"payload"`
}

type ErrorFrame struct {
	Code      string `json:"code,omitempty"`
	Message   string `json:"message"`
	Retryable bool   `json:"retryable,omitempty"`
}

type Frame struct {
	Type     string           `json:"type"`
	Hello    *Hello           `json:"hello,omitempty"`
	Event    *lab.EventInput  `json:"event,omitempty"`
	Trace    *lab.TraceInput  `json:"trace,omitempty"`
	Metric   *lab.MetricInput `json:"metric,omitempty"`
	Artifact *ArtifactFrame   `json:"artifact,omitempty"`
	Complete *CompleteFrame   `json:"complete,omitempty"`
	Error    *ErrorFrame      `json:"error,omitempty"`
}

type RemoteError struct {
	Code      string
	Message   string
	Retryable bool
}

func (e *RemoteError) Error() string {
	if e.Code == "" {
		return "external runner: " + e.Message
	}
	return "external runner " + e.Code + ": " + e.Message
}
