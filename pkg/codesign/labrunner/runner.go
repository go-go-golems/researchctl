package labrunner

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/go-go-golems/researchctl/pkg/codesign/builtin"
	"github.com/go-go-golems/researchctl/pkg/codesign/metrics"
	"github.com/go-go-golems/researchctl/pkg/codesign/simulator"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
	"github.com/go-go-golems/researchctl/pkg/lab"
)

const (
	Domain              = "codesign-reference"
	DomainSchemaVersion = "codesign-reference/v1"
	RunnerVersion       = "codesign-reference/v1"
)

type Runner struct{}

func New() *Runner              { return &Runner{} }
func (*Runner) Name() string    { return "codesign-reference" }
func (*Runner) Version() string { return RunnerVersion }
func (*Runner) Domains() []lab.DomainVersion {
	return []lab.DomainVersion{{Domain: Domain, SchemaVersion: DomainSchemaVersion}}
}

func Specification(runSpec *codesignspec.RunSpec, input lab.ArtifactRef) (lab.SpecificationRecord, error) {
	if validation := codesignspec.ValidateRun(runSpec); !validation.OK() {
		return lab.SpecificationRecord{}, fmt.Errorf("codesign run validation failed with %d issue(s): %v", len(validation.Issues), validation.Issues)
	}
	domainConfig, err := lab.CanonicalJSON(runSpec)
	if err != nil {
		return lab.SpecificationRecord{}, err
	}
	measures := make([]lab.MeasureDefinition, 0, len(runSpec.Metrics))
	for _, metric := range runSpec.Metrics {
		kind, unit := measureContract(metric.Type)
		measures = append(measures, lab.MeasureDefinition{Name: metric.ID, ValueKind: kind, Unit: unit, Required: true})
	}
	inputs := []lab.ArtifactRef{}
	if input.Role != "" {
		inputs = append(inputs, input)
	}
	identity := lab.ExecutionIdentity{
		SchemaVersion: lab.ExecutionSpecSchemaVersion, IdentityScheme: lab.ExecutionIdentityScheme,
		Domain: Domain, DomainSchemaVersion: DomainSchemaVersion,
		Inputs: inputs, DomainConfig: domainConfig, RequestedMeasures: measures, Factors: json.RawMessage(`{}`),
	}
	id, _, err := lab.ExecutionID(identity)
	if err != nil {
		return lab.SpecificationRecord{}, err
	}
	provenance, _ := json.Marshal(map[string]any{"adapter": RunnerVersion})
	return lab.SpecificationRecord{ID: id, IdentityScheme: lab.ExecutionIdentityScheme, CanonicalIdentity: identity, DisplayName: runSpec.Name, Provenance: provenance, Labels: map[string]string{"experimentId": runSpec.ExperimentID}}, nil
}

func (r *Runner) Start(ctx context.Context, request lab.AttemptRequest, sink lab.ObservationSink) error {
	if request.Specification.CanonicalIdentity.Domain != Domain || request.Specification.CanonicalIdentity.DomainSchemaVersion != DomainSchemaVersion {
		return fmt.Errorf("unsupported codesign domain contract")
	}
	var runSpec codesignspec.RunSpec
	if err := json.Unmarshal(request.Specification.CanonicalIdentity.DomainConfig, &runSpec); err != nil {
		return fmt.Errorf("decode codesign domain config: %w", err)
	}
	registry, err := builtin.NewRegistry()
	if err != nil {
		return err
	}
	result, err := simulator.New(registry, simulator.WithRunID(request.Run.ID)).Run(ctx, &runSpec)
	if err != nil {
		return err
	}
	producerBase, err := time.Parse(time.RFC3339Nano, request.Run.CreatedAt)
	if err != nil {
		return fmt.Errorf("parse core run timestamp: %w", err)
	}
	for index, event := range result.Events {
		producerSequence := int64(index + 1)
		producerOccurredAt := producerBase.Add(time.Duration(event.TsNS)).UTC().Format(time.RFC3339Nano)
		payload, err := lab.CanonicalJSON(map[string]any{
			"simulatedTimeNs": event.TsNS,
			"requestId":       event.RequestID,
			"taskId":          event.TaskID,
			"deviceId":        event.DeviceID,
			"metadata":        event.Metadata,
		})
		if err != nil {
			return err
		}
		if _, err := sink.AppendEvent(ctx, lab.EventInput{Type: event.EventType, ProducerSequence: &producerSequence, ProducerOccurredAt: producerOccurredAt, Payload: payload}); err != nil {
			return err
		}
	}

	relativeDir := filepath.ToSlash(filepath.Join("runs", request.Run.ID, request.AttemptID))
	runSpecBytes, err := lab.CanonicalJSON(&runSpec)
	if err != nil {
		return err
	}
	runSpecURI := filepath.ToSlash(filepath.Join(relativeDir, "codesign-run-spec.json"))
	runSpecPath, err := lab.PrepareArtifactPath(request.ArtifactRoot, runSpecURI)
	if err != nil {
		return err
	}
	if err := os.WriteFile(runSpecPath, append(runSpecBytes, '\n'), 0o644); err != nil {
		return err
	}
	if _, err := sink.RecordArtifact(ctx, lab.ArtifactInput{Role: "run-spec", Kind: "codesign-run-spec", URI: runSpecURI, SchemaVersion: DomainSchemaVersion, MediaType: "application/json", Metadata: json.RawMessage(`{}`)}); err != nil {
		return err
	}
	eventsBytes, err := lab.CanonicalJSON(result.Events)
	if err != nil {
		return err
	}
	eventsURI := filepath.ToSlash(filepath.Join(relativeDir, "events.json"))
	eventsPath, err := lab.PrepareArtifactPath(request.ArtifactRoot, eventsURI)
	if err != nil {
		return err
	}
	if err := os.WriteFile(eventsPath, append(eventsBytes, '\n'), 0o644); err != nil {
		return err
	}
	if _, err := sink.RecordArtifact(ctx, lab.ArtifactInput{Role: "event-stream", Kind: "codesign-events", URI: eventsURI, SchemaVersion: "codesign-events/v1", MediaType: "application/json", Metadata: json.RawMessage(`{}`)}); err != nil {
		return err
	}

	for _, metric := range result.Metrics {
		value, err := lab.CanonicalJSON(metric.Value)
		if err != nil {
			return err
		}
		if _, err := sink.RecordMetric(ctx, lab.MetricInput{Name: metric.ID, Value: value, NumericProjection: numericProjection(metric.Value), Unit: metric.Unit, Metadata: json.RawMessage(`{}`)}); err != nil {
			return err
		}
	}
	deviceTypes := map[string]string{}
	for _, device := range runSpec.Topology.Devices {
		deviceTypes[device.ID] = device.Type
	}
	trace, err := lab.CanonicalJSON(map[string]any{"eventCount": len(result.Events), "deviceTypes": deviceTypes})
	if err != nil {
		return err
	}
	if _, err := sink.RecordTrace(ctx, lab.TraceInput{Kind: "codesign-summary", Value: trace}); err != nil {
		return err
	}
	summary, _ := json.Marshal(map[string]any{"eventCount": len(result.Events), "metricCount": len(result.Metrics), "requiredArtifactsVerified": true})
	return sink.CompleteAttempt(ctx, lab.AttemptSummary{Status: "succeeded", Payload: summary})
}

func Environment() json.RawMessage {
	value, _ := json.Marshal(map[string]any{"os": runtime.GOOS, "arch": runtime.GOARCH, "secrets": []string{}})
	return value
}

func measureContract(metricType string) (string, string) {
	switch metricType {
	case metrics.TypeRequestCount:
		return "number", "requests"
	case metrics.TypeLatencyP95:
		return "number", "ns"
	case metrics.TypeTasksByDevice:
		return "object", "tasks"
	case metrics.TypeTaskTimeByDevice:
		return "object", "ns"
	case metrics.TypeDeviceUtilization:
		return "object", "ratio"
	default:
		return "object", ""
	}
}

func numericProjection(value any) *float64 {
	var converted float64
	switch typed := value.(type) {
	case int:
		converted = float64(typed)
	case int64:
		converted = float64(typed)
	case float64:
		converted = typed
	case float32:
		converted = float64(typed)
	default:
		return nil
	}
	return &converted
}

func SafeInputURI(digest string) string {
	return filepath.ToSlash(filepath.Join("inputs", strings.TrimPrefix(digest, "sha256:"), "experiment.js"))
}
