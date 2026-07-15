package labsqlite

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-go-golems/researchctl/pkg/codesign/labrunner"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
	"github.com/go-go-golems/researchctl/pkg/lab"
)

var testRunIDPattern = regexp.MustCompile(`^run_[0-9A-HJKMNP-TV-Z]{26}$`)
var testAttemptIDPattern = regexp.MustCompile(`^attempt_[0-9A-HJKMNP-TV-Z]{26}$`)

func TestExecuteCodesignRetryAndExportImportRoundTrip(t *testing.T) {
	ctx := context.Background()
	laboratory, store, specification := newCodesignLaboratory(t)
	defer func() { _ = store.Close() }()
	runner := &failFirstRunner{delegate: labrunner.New()}
	result, err := laboratory.Execute(ctx, specification, "PRJ-EXECUTION", "EXP-001", runner, lab.ExecuteOptions{MaxAttempts: 2, Environment: labrunner.Environment()})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "succeeded" || len(result.Attempts) != 2 || result.Attempts[0].Status != "failed" || result.Attempts[1].Status != "succeeded" {
		t.Fatalf("unexpected retry result: %#v", result)
	}
	if !testRunIDPattern.MatchString(result.RunID) || !testAttemptIDPattern.MatchString(result.Attempts[0].ID) || result.Attempts[0].Index != 1 || result.Attempts[1].Index != 2 {
		t.Fatalf("core-assigned identities/indexes are invalid: %#v", result)
	}
	exported := result.Export
	if exported == nil {
		t.Fatal("execution did not return a canonical export")
	}
	if len(exported.Attempts[0].Events) != 0 || len(exported.Attempts[1].Events) == 0 {
		t.Fatalf("unexpected attempt event split: %#v", exported.Attempts)
	}
	var firstFailure map[string]any
	if err := json.Unmarshal(exported.Attempts[0].TerminalSummary.Payload, &firstFailure); err != nil || firstFailure["kind"] != "launch-failure" {
		t.Fatalf("launch failure was not represented explicitly: payload=%s err=%v", exported.Attempts[0].TerminalSummary.Payload, err)
	}
	for index, event := range exported.Attempts[1].Events {
		if event.Sequence != int64(index+1) || event.ProducerSequence == nil || *event.ProducerSequence != int64(index+1) || event.ProducerOccurredAt == "" || event.RecordedAt == "" {
			t.Fatalf("bad ledger/producer sequence at event %d: %#v", index, event)
		}
	}
	metricKinds := map[string]string{}
	for _, metric := range exported.Attempts[1].Metrics {
		metricKinds[metric.Name] = metric.ValueKind
	}
	if metricKinds["latency_p95"] != "number" || metricKinds["tasks_by_device"] != "object" {
		t.Fatalf("structured metrics were flattened or mistyped: %#v", exported.Attempts[1].Metrics)
	}
	if len(exported.Attempts[1].Artifacts) != 2 {
		t.Fatalf("expected verified run-spec and event artifacts: %#v", exported.Attempts[1].Artifacts)
	}
	for _, artifact := range exported.Attempts[1].Artifacts {
		if artifact.Verification.Status != "verified" {
			t.Fatalf("artifact not verified: %#v", artifact)
		}
		if _, err := lab.ResolveArtifactPath(laboratory.ArtifactRoot(), artifact.URI); err != nil {
			t.Fatal(err)
		}
	}
	details, err := store.GetRunDetails(ctx, result.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if len(details.ProjectLinks) != 1 || details.ProjectLinks[0].ProjectID != "PRJ-EXECUTION" || details.ProjectLinks[0].ExperimentID != "EXP-001" {
		t.Fatalf("run is not linked to the graph experiment: %#v", details.ProjectLinks)
	}
	digest, _, err := lab.RunExportDigest(*exported)
	if err != nil {
		t.Fatal(err)
	}

	targetPath := filepath.Join(t.TempDir(), ".researchctl", "lab.sqlite")
	target, _, err := Init(ctx, targetPath, "PRJ-EXECUTION")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = target.Close() }()
	if err := copyTree(laboratory.ArtifactRoot(), target.ArtifactRoot()); err != nil {
		t.Fatal(err)
	}
	checks, err := lab.VerifyRunExportArtifacts(target.ArtifactRoot(), *exported)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := target.Import(ctx, "PRJ-EXECUTION", "EXP-001", *exported, digest, checks); err != nil {
		t.Fatal(err)
	}
	roundTrip, err := target.GetRunExport(ctx, exported.Run.ID)
	if err != nil {
		t.Fatal(err)
	}
	roundTripDigest, _, err := lab.RunExportDigest(*roundTrip)
	if err != nil {
		t.Fatal(err)
	}
	if roundTripDigest != digest {
		t.Fatalf("export/import changed canonical bytes: got %s want %s", roundTripDigest, digest)
	}
}

func TestCancelledAndAbandonedAttemptsCanRetryUnderSameRun(t *testing.T) {
	for _, firstStatus := range []string{"cancelled", "abandoned"} {
		t.Run(firstStatus, func(t *testing.T) {
			laboratory, store, specification := newCodesignLaboratory(t)
			defer func() { _ = store.Close() }()
			runner := &terminalFirstRunner{firstStatus: firstStatus, delegate: labrunner.New()}
			result, err := laboratory.Execute(context.Background(), specification, "PRJ-EXECUTION", "EXP-001", runner, lab.ExecuteOptions{MaxAttempts: 2})
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Attempts) != 2 || result.Attempts[0].Status != firstStatus || result.Attempts[1].Status != "succeeded" {
				t.Fatalf("unexpected retry lifecycle: %#v", result)
			}
		})
	}
}

func TestConcurrentSequenceAllocationCompletionAndPostTerminalRejection(t *testing.T) {
	ctx := context.Background()
	laboratory, store, specification := newCodesignLaboratory(t)
	defer func() { _ = store.Close() }()
	specificationID, err := laboratory.PersistSpecification(ctx, specification)
	if err != nil {
		t.Fatal(err)
	}
	run, err := laboratory.CreateRun(ctx, specificationID, "PRJ-EXECUTION", "EXP-001", lab.RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	attempt, sink, err := laboratory.StartAttempt(ctx, run.ID, lab.StartOptions{Runner: lab.RunnerRecord{Name: "concurrency-test", ResolvedVersion: "v1"}, Environment: json.RawMessage(`{}`)})
	if err != nil {
		t.Fatal(err)
	}
	const eventCount = 48
	var wait sync.WaitGroup
	errorsCh := make(chan error, eventCount)
	for index := 0; index < eventCount; index++ {
		wait.Add(1)
		go func(producer int64) {
			defer wait.Done()
			payload, _ := json.Marshal(map[string]any{"producer": producer})
			_, appendErr := sink.AppendEvent(ctx, lab.EventInput{Type: "test.event", ProducerSequence: &producer, Payload: payload})
			errorsCh <- appendErr
		}(int64(index + 1))
	}
	wait.Wait()
	close(errorsCh)
	for appendErr := range errorsCh {
		if appendErr != nil {
			t.Fatal(appendErr)
		}
	}
	rows, err := store.db.QueryContext(ctx, `SELECT sequence FROM lab_events WHERE attempt_id=? ORDER BY sequence`, attempt.ID)
	if err != nil {
		t.Fatal(err)
	}
	var sequences []int
	for rows.Next() {
		var sequence int
		if err := rows.Scan(&sequence); err != nil {
			t.Fatal(err)
		}
		sequences = append(sequences, sequence)
	}
	_ = rows.Close()
	if len(sequences) != eventCount {
		t.Fatalf("got %d events, want %d", len(sequences), eventCount)
	}
	for index, sequence := range sequences {
		if sequence != index+1 {
			t.Fatalf("non-contiguous ledger sequences: %v", sequences)
		}
	}

	if _, err := sink.RecordMetric(ctx, lab.MetricInput{Name: "latency_p95", Value: json.RawMessage(`1`), NumericProjection: floatPointer(1), Unit: "ns", Metadata: json.RawMessage(`{}`)}); err != nil {
		t.Fatal(err)
	}
	if _, err := sink.RecordMetric(ctx, lab.MetricInput{Name: "tasks_by_device", Value: json.RawMessage(`{"cpu0":1}`), Unit: "tasks", Metadata: json.RawMessage(`{}`)}); err != nil {
		t.Fatal(err)
	}

	var completed atomic.Int64
	completionErrors := make(chan error, 12)
	for index := 0; index < 12; index++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			completeErr := sink.CompleteAttempt(ctx, lab.AttemptSummary{Status: "succeeded", Payload: json.RawMessage(`{"winner":true}`)})
			if completeErr == nil {
				completed.Add(1)
			}
			completionErrors <- completeErr
		}()
	}
	wait.Wait()
	close(completionErrors)
	if completed.Load() != 1 {
		t.Fatalf("expected one completion winner, got %d", completed.Load())
	}
	for completeErr := range completionErrors {
		if completeErr != nil && !errors.Is(completeErr, lab.ErrAttemptTerminal) {
			t.Fatalf("unexpected completion error: %v", completeErr)
		}
	}
	assertTerminalWriteRejected(t, sink, laboratory.ArtifactRoot())
	if err := laboratory.CloseRun(ctx, run.ID, "succeeded", attempt.ID, json.RawMessage(`{}`)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := laboratory.StartAttempt(ctx, run.ID, lab.StartOptions{Runner: lab.RunnerRecord{Name: "too-late", ResolvedVersion: "v1"}}); !errors.Is(err, lab.ErrRunClosed) {
		t.Fatalf("expected run-closed rejection, got %v", err)
	}
}

func TestAttemptIndexAllocationAndSingleActiveAttempt(t *testing.T) {
	ctx := context.Background()
	laboratory, store, specification := newCodesignLaboratory(t)
	defer func() { _ = store.Close() }()
	specificationID, err := laboratory.PersistSpecification(ctx, specification)
	if err != nil {
		t.Fatal(err)
	}
	run, err := laboratory.CreateRun(ctx, specificationID, "PRJ-EXECUTION", "EXP-001", lab.RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	const count = 16
	for index := 1; index <= count; index++ {
		info, sink, startErr := laboratory.StartAttempt(ctx, run.ID, lab.StartOptions{Runner: lab.RunnerRecord{Name: "attempt-index", ResolvedVersion: "v1"}})
		if startErr != nil {
			t.Fatal(startErr)
		}
		if info.Index != int64(index) {
			t.Fatalf("got attempt index %d, want %d", info.Index, index)
		}
		if _, _, concurrentErr := laboratory.StartAttempt(ctx, run.ID, lab.StartOptions{Runner: lab.RunnerRecord{Name: "attempt-index", ResolvedVersion: "v1"}}); concurrentErr == nil {
			t.Fatal("concurrent active attempt unexpectedly accepted")
		}
		if err := sink.CompleteAttempt(ctx, lab.AttemptSummary{Status: "failed", Payload: json.RawMessage(`{}`)}); err != nil {
			t.Fatal(err)
		}
	}
	if err := laboratory.CloseRun(ctx, run.ID, "failed", "", json.RawMessage(`{}`)); err != nil {
		t.Fatal(err)
	}
}

func TestSuccessfulCompletionRequiresDeclaredMeasures(t *testing.T) {
	ctx := context.Background()
	laboratory, store, specification := newCodesignLaboratory(t)
	defer func() { _ = store.Close() }()
	specificationID, err := laboratory.PersistSpecification(ctx, specification)
	if err != nil {
		t.Fatal(err)
	}
	run, err := laboratory.CreateRun(ctx, specificationID, "PRJ-EXECUTION", "EXP-001", lab.RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	_, sink, err := laboratory.StartAttempt(ctx, run.ID, lab.StartOptions{Runner: lab.RunnerRecord{Name: "measure-check", ResolvedVersion: "v1"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := sink.CompleteAttempt(ctx, lab.AttemptSummary{Status: "succeeded", Payload: json.RawMessage(`{}`)}); err == nil {
		t.Fatal("successful attempt accepted without required measures")
	}
	if err := sink.CompleteAttempt(ctx, lab.AttemptSummary{Status: "failed", Payload: json.RawMessage(`{"kind":"invalid-observation"}`)}); err != nil {
		t.Fatal(err)
	}
	if err := laboratory.CloseRun(ctx, run.ID, "failed", "", json.RawMessage(`{}`)); err != nil {
		t.Fatal(err)
	}
}

func TestExecuteCancellationTimeoutAndArtifactFailureBecomeTerminalAttempts(t *testing.T) {
	tests := []struct {
		name       string
		runner     lab.Runner
		timeout    time.Duration
		wantStatus string
		wantKind   string
	}{
		{name: "timeout", runner: &blockingRunner{}, timeout: 10 * time.Millisecond, wantStatus: "failed", wantKind: "timeout"},
		{name: "artifact verification", runner: &missingArtifactRunner{}, wantStatus: "failed", wantKind: "runner-error"},
		{name: "invalid observation", runner: &invalidObservationRunner{}, wantStatus: "failed", wantKind: "runner-error"},
		{name: "runner panic", runner: &panicRunner{}, wantStatus: "failed", wantKind: "runner-error"},
		{name: "missing terminal summary", runner: &silentRunner{}, wantStatus: "failed", wantKind: "missing-terminal-summary"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			laboratory, store, specification := newCodesignLaboratory(t)
			defer func() { _ = store.Close() }()
			result, err := laboratory.Execute(context.Background(), specification, "PRJ-EXECUTION", "EXP-001", test.runner, lab.ExecuteOptions{Timeout: test.timeout})
			if err == nil {
				t.Fatal("expected closed-failed execution error")
			}
			if result == nil || result.Status != test.wantStatus || len(result.Attempts) != 1 || result.Attempts[0].Status != test.wantStatus {
				t.Fatalf("unexpected failure result: %#v error=%v", result, err)
			}
			payload := map[string]any{}
			if unmarshalErr := json.Unmarshal(result.Export.Attempts[0].TerminalSummary.Payload, &payload); unmarshalErr != nil {
				t.Fatal(unmarshalErr)
			}
			if payload["kind"] != test.wantKind {
				t.Fatalf("got failure kind %#v, want %s", payload["kind"], test.wantKind)
			}
		})
	}
}

func TestExecuteContextCancellationClosesAttemptAndRun(t *testing.T) {
	laboratory, store, specification := newCodesignLaboratory(t)
	defer func() { _ = store.Close() }()
	runner := &cancellationRunner{started: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-runner.started
		cancel()
	}()
	result, err := laboratory.Execute(ctx, specification, "PRJ-EXECUTION", "EXP-001", runner, lab.ExecuteOptions{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got result=%#v err=%v", result, err)
	}
	if result == nil || result.Status != "cancelled" || result.Attempts[0].Status != "cancelled" || result.Export.RunSummary.Status != "cancelled" {
		t.Fatalf("cancellation was not recorded honestly: %#v", result)
	}
}

func TestExecuteModeIsRequiredForLiveWrites(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), ".researchctl", "lab.sqlite")
	store, _, err := Init(ctx, path, "PRJ-EXECUTION")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	laboratory, err := NewLaboratory(store)
	if err != nil {
		t.Fatal(err)
	}
	_, specification := codesignSpecification(t, store.ArtifactRoot())
	if _, err := laboratory.PersistSpecification(ctx, specification); err == nil {
		t.Fatal("read-write import mode unexpectedly permitted live execution write")
	}
}

func newCodesignLaboratory(t *testing.T) (*Laboratory, *Store, lab.SpecificationRecord) {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), ".researchctl", "lab.sqlite")
	initialized, _, err := Init(ctx, path, "PRJ-EXECUTION")
	if err != nil {
		t.Fatal(err)
	}
	if err := initialized.Close(); err != nil {
		t.Fatal(err)
	}
	store, err := Open(ctx, path, ModeExecute)
	if err != nil {
		t.Fatal(err)
	}
	laboratory, err := NewLaboratory(store)
	if err != nil {
		_ = store.Close()
		t.Fatal(err)
	}
	_, specification := codesignSpecification(t, store.ArtifactRoot())
	return laboratory, store, specification
}

func codesignSpecification(t *testing.T, artifactRoot string) (*codesignspec.RunSpec, lab.SpecificationRecord) {
	t.Helper()
	program := filepath.Join(t.TempDir(), "experiment.js")
	if err := os.WriteFile(program, []byte("module.exports = {};\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	input, err := labrunner.StageProgramInput(artifactRoot, program)
	if err != nil {
		t.Fatal(err)
	}
	runSpec := &codesignspec.RunSpec{
		SchemaVersion: codesignspec.SupportedSchemaVersion, Kind: codesignspec.KindCodesignRun,
		Name: "native codesign reference", ExperimentID: "EXP-001", Backend: "cpu-sim",
		Topology: codesignspec.TopologySpec{Devices: []codesignspec.DeviceSpec{{ID: "cpu0", Type: "simple_device", Config: codesignspec.JsonObject{"speed": 1}}}},
		Workload: codesignspec.WorkloadSpec{Type: "fixed", Count: 4, Stages: []codesignspec.StageSpec{{ID: "infer", ComputeUnits: 100, SupportedDevices: []string{"cpu0"}}}},
		Policy:   codesignspec.PolicySpec{ID: "first_available", Type: "first_available"},
		Metrics:  []codesignspec.MetricSpec{{ID: "latency_p95", Type: "latency_p95"}, {ID: "tasks_by_device", Type: "tasks_by_device"}},
	}
	specification, err := labrunner.Specification(runSpec, input)
	if err != nil {
		t.Fatal(err)
	}
	return runSpec, specification
}

func assertTerminalWriteRejected(t *testing.T, sink lab.ObservationSink, artifactRoot string) {
	t.Helper()
	file := filepath.Join(artifactRoot, "post-terminal.txt")
	if err := os.WriteFile(file, []byte("late"), 0o644); err != nil {
		t.Fatal(err)
	}
	operations := []func() error{
		func() error {
			_, err := sink.AppendEvent(context.Background(), lab.EventInput{Type: "late.event", Payload: json.RawMessage(`{}`)})
			return err
		},
		func() error {
			_, err := sink.RecordArtifact(context.Background(), lab.ArtifactInput{Role: "late-artifact", Kind: "text", URI: "post-terminal.txt", Metadata: json.RawMessage(`{}`)})
			return err
		},
		func() error {
			_, err := sink.RecordMetric(context.Background(), lab.MetricInput{Name: "late_metric", Value: json.RawMessage(`1`), Metadata: json.RawMessage(`{}`)})
			return err
		},
		func() error {
			_, err := sink.RecordTrace(context.Background(), lab.TraceInput{Kind: "late-trace", Value: json.RawMessage(`{}`)})
			return err
		},
		func() error {
			return sink.CompleteAttempt(context.Background(), lab.AttemptSummary{Status: "failed", Payload: json.RawMessage(`{}`)})
		},
	}
	for index, operation := range operations {
		if err := operation(); !errors.Is(err, lab.ErrAttemptTerminal) {
			t.Fatalf("operation %d: expected terminal rejection, got %v", index, err)
		}
	}
}

func floatPointer(value float64) *float64 { return &value }

func copyTree(source, target string) error {
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		destination := filepath.Join(target, relative)
		if entry.IsDir() {
			return os.MkdirAll(destination, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(destination, data, 0o644)
	})
}

type failFirstRunner struct {
	delegate lab.Runner
	calls    atomic.Int64
}

func (r *failFirstRunner) Name() string                 { return r.delegate.Name() }
func (r *failFirstRunner) Version() string              { return r.delegate.Version() }
func (r *failFirstRunner) Domains() []lab.DomainVersion { return r.delegate.Domains() }
func (r *failFirstRunner) Start(ctx context.Context, request lab.AttemptRequest, sink lab.ObservationSink) error {
	if r.calls.Add(1) == 1 {
		return fmt.Errorf("%w: injected before start", lab.ErrLaunchFailure)
	}
	return r.delegate.Start(ctx, request, sink)
}

type terminalFirstRunner struct {
	firstStatus string
	delegate    lab.Runner
	calls       atomic.Int64
}

func (r *terminalFirstRunner) Name() string                 { return r.delegate.Name() }
func (r *terminalFirstRunner) Version() string              { return r.delegate.Version() }
func (r *terminalFirstRunner) Domains() []lab.DomainVersion { return r.delegate.Domains() }
func (r *terminalFirstRunner) Start(ctx context.Context, request lab.AttemptRequest, sink lab.ObservationSink) error {
	if r.calls.Add(1) == 1 {
		return sink.CompleteAttempt(ctx, lab.AttemptSummary{Status: r.firstStatus, Payload: json.RawMessage(`{"injected":true}`)})
	}
	return r.delegate.Start(ctx, request, sink)
}

type blockingRunner struct{}

func (*blockingRunner) Name() string    { return "blocking-runner" }
func (*blockingRunner) Version() string { return "v1" }
func (*blockingRunner) Domains() []lab.DomainVersion {
	return []lab.DomainVersion{{Domain: labrunner.Domain, SchemaVersion: labrunner.DomainSchemaVersion}}
}
func (*blockingRunner) Start(ctx context.Context, _ lab.AttemptRequest, _ lab.ObservationSink) error {
	<-ctx.Done()
	return ctx.Err()
}

type cancellationRunner struct {
	started chan struct{}
}

func (*cancellationRunner) Name() string    { return "cancellation-runner" }
func (*cancellationRunner) Version() string { return "v1" }
func (*cancellationRunner) Domains() []lab.DomainVersion {
	return []lab.DomainVersion{{Domain: labrunner.Domain, SchemaVersion: labrunner.DomainSchemaVersion}}
}
func (r *cancellationRunner) Start(ctx context.Context, _ lab.AttemptRequest, _ lab.ObservationSink) error {
	close(r.started)
	<-ctx.Done()
	return ctx.Err()
}

type missingArtifactRunner struct{}

func (*missingArtifactRunner) Name() string    { return "missing-artifact-runner" }
func (*missingArtifactRunner) Version() string { return "v1" }
func (*missingArtifactRunner) Domains() []lab.DomainVersion {
	return []lab.DomainVersion{{Domain: labrunner.Domain, SchemaVersion: labrunner.DomainSchemaVersion}}
}
func (*missingArtifactRunner) Start(ctx context.Context, _ lab.AttemptRequest, sink lab.ObservationSink) error {
	_, err := sink.RecordArtifact(ctx, lab.ArtifactInput{Role: "missing-output", Kind: "test-output", URI: "missing-output.json", Metadata: json.RawMessage(`{}`)})
	return err
}

type invalidObservationRunner struct{}

func (*invalidObservationRunner) Name() string    { return "invalid-observation-runner" }
func (*invalidObservationRunner) Version() string { return "v1" }
func (*invalidObservationRunner) Domains() []lab.DomainVersion {
	return []lab.DomainVersion{{Domain: labrunner.Domain, SchemaVersion: labrunner.DomainSchemaVersion}}
}
func (*invalidObservationRunner) Start(ctx context.Context, _ lab.AttemptRequest, sink lab.ObservationSink) error {
	_, err := sink.RecordMetric(ctx, lab.MetricInput{Name: "invalid_metric", Value: json.RawMessage(`{"unterminated":`), Metadata: json.RawMessage(`{}`)})
	return err
}

type panicRunner struct{}

func (*panicRunner) Name() string    { return "panic-runner" }
func (*panicRunner) Version() string { return "v1" }
func (*panicRunner) Domains() []lab.DomainVersion {
	return []lab.DomainVersion{{Domain: labrunner.Domain, SchemaVersion: labrunner.DomainSchemaVersion}}
}
func (*panicRunner) Start(context.Context, lab.AttemptRequest, lab.ObservationSink) error {
	panic("injected runner crash")
}

type silentRunner struct{}

func (*silentRunner) Name() string    { return "silent-runner" }
func (*silentRunner) Version() string { return "v1" }
func (*silentRunner) Domains() []lab.DomainVersion {
	return []lab.DomainVersion{{Domain: labrunner.Domain, SchemaVersion: labrunner.DomainSchemaVersion}}
}
func (*silentRunner) Start(context.Context, lab.AttemptRequest, lab.ObservationSink) error {
	return nil
}
