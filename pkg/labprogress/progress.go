// Package labprogress defines the redacted, versioned progress facts that can
// be committed as researchctl laboratory events. It intentionally contains no
// provider request or source-content fields.
package labprogress

import (
	"fmt"
	"strings"
	"time"
)

const SchemaVersionV1 = "researchctl-progress-envelope/v1"

type Counts struct {
	Pending   int64 `json:"pending,omitempty"`
	Ready     int64 `json:"ready,omitempty"`
	Running   int64 `json:"running,omitempty"`
	Succeeded int64 `json:"succeeded,omitempty"`
	Failed    int64 `json:"failed,omitempty"`
	Blocked   int64 `json:"blocked,omitempty"`
	Canceled  int64 `json:"canceled,omitempty"`
	Total     int64 `json:"total"`
}

// Envelope is safe to publish after normal application redaction. Identifiers
// are opaque workflow, operation, manifest, and digest values; raw source text,
// prompts, API keys, and provider headers are deliberately not representable.
type Envelope struct {
	SchemaVersion string    `json:"schemaVersion"`
	Type          string    `json:"type"`
	OccurredAt    time.Time `json:"occurredAt"`

	WorkflowID             string `json:"workflowId,omitempty"`
	WorkflowIdentityDigest string `json:"workflowIdentityDigest,omitempty"`
	OperationID            string `json:"operationId,omitempty"`
	OperationKind          string `json:"operationKind,omitempty"`
	Phase                  string `json:"phase,omitempty"`
	ErrorCode              string `json:"errorCode,omitempty"`

	Counts        Counts `json:"counts"`
	CacheHits     int64  `json:"cacheHits,omitempty"`
	CacheMisses   int64  `json:"cacheMisses,omitempty"`
	ProviderCalls int64  `json:"providerCalls,omitempty"`
}

func (e Envelope) Validate() error {
	if e.SchemaVersion != SchemaVersionV1 {
		return fmt.Errorf("unsupported progress schema %q", e.SchemaVersion)
	}
	if e.Type == "" || strings.ContainsAny(e.Type, " \t\n") {
		return fmt.Errorf("progress type is required and must not contain whitespace")
	}
	if e.OccurredAt.IsZero() {
		return fmt.Errorf("progress occurrence time is required")
	}
	if e.Counts.Total < 0 || e.Counts.Pending < 0 || e.Counts.Ready < 0 || e.Counts.Running < 0 || e.Counts.Succeeded < 0 || e.Counts.Failed < 0 || e.Counts.Blocked < 0 || e.Counts.Canceled < 0 {
		return fmt.Errorf("progress counts must not be negative")
	}
	observed := e.Counts.Pending + e.Counts.Ready + e.Counts.Running + e.Counts.Succeeded + e.Counts.Failed + e.Counts.Blocked + e.Counts.Canceled
	if e.Counts.Total != observed {
		return fmt.Errorf("progress total %d does not equal state count %d", e.Counts.Total, observed)
	}
	if e.CacheHits < 0 || e.CacheMisses < 0 || e.ProviderCalls < 0 {
		return fmt.Errorf("progress counters must not be negative")
	}
	return nil
}
