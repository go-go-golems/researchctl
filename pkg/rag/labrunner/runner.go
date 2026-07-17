package labrunner

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"

	"github.com/go-go-golems/researchctl/pkg/lab"
	ragspec "github.com/go-go-golems/researchctl/pkg/rag/spec"
)

var artifactLeafPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)

type Runner struct {
	resolver InputResolver
	executor Executor
}

func New(resolver InputResolver, executor Executor) *Runner {
	return &Runner{resolver: resolver, executor: executor}
}

func (*Runner) Name() string    { return "rag-retrieval" }
func (*Runner) Version() string { return RunnerVersion }
func (*Runner) Domains() []lab.DomainVersion {
	return []lab.DomainVersion{{Domain: ragspec.Domain, SchemaVersion: ragspec.DomainSchemaVersion}}
}

func (r *Runner) Start(ctx context.Context, request lab.AttemptRequest, sink lab.ObservationSink) error {
	if r == nil || r.resolver == nil || r.executor == nil {
		return fmt.Errorf("RAG_RUNNER_CONFIGURATION: resolver and executor are required")
	}
	identity := request.Specification.CanonicalIdentity
	if identity.Domain != ragspec.Domain || identity.DomainSchemaVersion != ragspec.DomainSchemaVersion {
		return fmt.Errorf("RAG_RUNNER_DOMAIN: unsupported domain %q %q", identity.Domain, identity.DomainSchemaVersion)
	}
	var specification ragspec.Specification
	if err := json.Unmarshal(identity.DomainConfig, &specification); err != nil {
		return fmt.Errorf("RAG_RUNNER_DECODE: %w", err)
	}
	capabilities := r.executor.Capabilities()
	validation := ragspec.ValidateCapabilities(&specification, ragspec.Capabilities{
		EmbedderConfigured: capabilities.EmbedderConfigured,
		RerankerConfigured: capabilities.RerankerConfigured,
	})
	if !validation.OK() {
		return validation.Error()
	}
	references := make([]InputReference, 0, len(identity.Inputs))
	for _, input := range identity.Inputs {
		reference := InputReference{
			Role: input.Role, Kind: input.Kind, ID: input.ID, Digest: input.Digest,
			SizeBytes: input.SizeBytes, URI: input.URI, SchemaVersion: input.SchemaVersion,
			MediaType: input.MediaType, Metadata: input.Metadata,
		}
		if input.Catalog != nil {
			reference.CatalogSource, reference.CatalogID = input.Catalog.Namespace, input.Catalog.ID
		}
		references = append(references, reference)
	}
	inputs, err := r.resolver.Resolve(ctx, references)
	if err != nil {
		return fmt.Errorf("RAG_RUNNER_RESOLVE_INPUTS: %w", err)
	}
	if err := ValidateResolvedLineage(inputs); err != nil {
		return err
	}
	observer := &sinkObserver{sink: sink, artifactRoot: request.ArtifactRoot, runID: request.Run.ID, attemptID: request.AttemptID}
	canonicalSpecification, err := lab.CanonicalJSON(specification)
	if err != nil {
		return err
	}
	if err := observer.Artifact(ctx, Artifact{
		Role: ragspec.ArtifactRoleSpecification, Kind: ragspec.ArtifactKindSpecification,
		Name: "rag-specification.json", SchemaVersion: ragspec.SchemaVersion,
		MediaType: "application/json", Metadata: json.RawMessage(`{}`), Data: append(canonicalSpecification, '\n'),
	}); err != nil {
		return err
	}
	if err := r.executor.Execute(ctx, ExecutionRequest{Specification: specification, Inputs: inputs, DatasetSplit: specification.Dataset.Split}, observer); err != nil {
		return err
	}
	summary, err := lab.CanonicalJSON(map[string]any{
		"queryTraceCount": observer.traceCount, "metricCount": observer.metricCount,
		"artifactCount": observer.artifactCount, "requiredInputsResolved": len(inputs.ByRole),
	})
	if err != nil {
		return err
	}
	return sink.CompleteAttempt(ctx, lab.AttemptSummary{Status: "succeeded", Payload: summary})
}

type sinkObserver struct {
	sink          lab.ObservationSink
	artifactRoot  string
	runID         string
	attemptID     string
	traceCount    int
	metricCount   int
	artifactCount int
}

func (o *sinkObserver) Event(ctx context.Context, event Event) error {
	_, err := o.sink.AppendEvent(ctx, lab.EventInput{
		Type: event.Type, ProducerSequence: event.ProducerSequence,
		ProducerOccurredAt: event.ProducerOccurredAt, Payload: event.Payload,
	})
	return err
}

func (o *sinkObserver) QueryTrace(ctx context.Context, trace ragspec.QueryTrace) error {
	value, err := lab.CanonicalJSON(trace)
	if err != nil {
		return err
	}
	if _, err := o.sink.RecordTrace(ctx, lab.TraceInput{Kind: ragspec.TraceKindQuery, Value: value}); err != nil {
		return err
	}
	o.traceCount++
	return nil
}

func (o *sinkObserver) Metric(ctx context.Context, metric Metric) error {
	metadata := metric.Metadata
	if len(metadata) == 0 {
		metadata = json.RawMessage(`{}`)
	}
	if _, err := o.sink.RecordMetric(ctx, lab.MetricInput{
		Name: metric.Name, Value: metric.Value, NumericProjection: metric.Numeric,
		TextProjection: metric.Text, Unit: metric.Unit, Metadata: metadata,
	}); err != nil {
		return err
	}
	o.metricCount++
	return nil
}

func (o *sinkObserver) Artifact(ctx context.Context, artifact Artifact) error {
	if !artifactLeafPattern.MatchString(artifact.Name) {
		return fmt.Errorf("RAG_ARTIFACT_NAME: invalid artifact name %q", artifact.Name)
	}
	relative := filepath.ToSlash(filepath.Join("runs", o.runID, o.attemptID, "rag", artifact.Name))
	path, err := lab.PrepareArtifactPath(o.artifactRoot, relative)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, artifact.Data, 0o644); err != nil {
		return err
	}
	metadata := artifact.Metadata
	if len(metadata) == 0 {
		metadata = json.RawMessage(`{}`)
	}
	if _, err := o.sink.RecordArtifact(ctx, lab.ArtifactInput{
		Role: artifact.Role, Kind: artifact.Kind, URI: relative,
		SchemaVersion: artifact.SchemaVersion, MediaType: artifact.MediaType, Metadata: metadata,
	}); err != nil {
		return err
	}
	o.artifactCount++
	return nil
}

func Environment() json.RawMessage {
	value, _ := json.Marshal(map[string]any{"os": runtime.GOOS, "arch": runtime.GOARCH, "secrets": []string{}})
	return value
}
