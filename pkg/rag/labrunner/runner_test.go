package labrunner_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-go-golems/researchctl/internal/labsqlite"
	"github.com/go-go-golems/researchctl/pkg/lab"
	"github.com/go-go-golems/researchctl/pkg/rag/labrunner"
	ragspec "github.com/go-go-golems/researchctl/pkg/rag/spec"
)

type fixtureExecutor struct {
	failure    error
	panic      bool
	omitMetric string
	failFirst  bool
	calls      int
}

func (*fixtureExecutor) Capabilities() labrunner.Capabilities {
	return labrunner.Capabilities{EmbedderConfigured: true, RerankerConfigured: true}
}

func (e *fixtureExecutor) Execute(ctx context.Context, request labrunner.ExecutionRequest, observer labrunner.Observer) error {
	e.calls++
	if e.panic {
		panic("fixture panic")
	}
	if err := observer.Event(ctx, labrunner.Event{Type: ragspec.EventExecutionStarted, Payload: json.RawMessage(`{"queryCount":1}`)}); err != nil {
		return err
	}
	trace := ragspec.QueryTrace{
		SchemaVersion: ragspec.TraceSchemaVersion, QueryCardID: "q-1", Query: "fixture", DatasetSplit: request.DatasetSplit,
		Channels:  []ragspec.ChannelTrace{{Name: "lexical", Backend: ragspec.BackendBM25, Hits: []ragspec.Hit{{Rank: 1, ChunkID: "chunk-1", DocumentRevisionID: "doc-1", Score: 1}}}},
		Results:   []ragspec.Hit{{Rank: 1, ChunkID: "chunk-1", DocumentRevisionID: "doc-1", Score: 1}},
		Relevance: ragspec.RelevanceTrace{ExpectedDocumentRevisionIDs: []string{"doc-1"}, FirstRelevantRank: 1, RelevantDocumentRecall: 1},
	}
	if err := observer.QueryTrace(ctx, trace); err != nil {
		return err
	}
	if e.failure != nil || (e.failFirst && e.calls == 1) {
		if e.failure != nil {
			return e.failure
		}
		return errors.New("retryable fixture failure")
	}
	for _, metric := range []labrunner.Metric{
		numericMetric("rag.query_count", 1, "queries"),
		numericMetric("rag.answerable_query_count", 1, "queries"),
		numericMetric("rag.mean_reciprocal_rank", 1, "ratio"),
		numericMetric("rag.mean_relevant_document_recall_at_10", 1, "ratio"),
		numericMetric("rag.wall_clock_duration_ms", 2, "ms"),
	} {
		if metric.Name == e.omitMetric {
			continue
		}
		if err := observer.Metric(ctx, metric); err != nil {
			return err
		}
	}
	if err := observer.Artifact(ctx, labrunner.Artifact{Role: ragspec.ArtifactRoleMetrics, Kind: ragspec.ArtifactKindMetrics, Name: "metrics.json", SchemaVersion: "rag-metrics/v1", MediaType: "application/json", Data: []byte("{\"queries\":1}\n")}); err != nil {
		return err
	}
	return observer.Event(ctx, labrunner.Event{Type: ragspec.EventExecutionCompleted, Payload: json.RawMessage(`{"queryCount":1}`)})
}

func numericMetric(name string, value float64, unit string) labrunner.Metric {
	raw, _ := json.Marshal(value)
	return labrunner.Metric{Name: name, Value: raw, Numeric: &value, Unit: unit, Metadata: json.RawMessage(`{}`)}
}

func TestRunnerExecutesThroughLaboratorySink(t *testing.T) {
	ctx := context.Background()
	laboratory, store, specification := setup(t, ctx)
	defer func() { _ = store.Close() }()
	result, err := laboratory.Execute(ctx, specification, "PRJ-RAG-FIXTURE", "EXP-RAG", labrunner.New(&labrunner.VerifiedInputResolver{ArtifactRoot: store.ArtifactRoot()}, &fixtureExecutor{}), lab.ExecuteOptions{Environment: labrunner.Environment()})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "succeeded" || len(result.Attempts) != 1 || result.Export == nil {
		t.Fatalf("result = %#v", result)
	}
	attempt := result.Export.Attempts[0]
	if len(attempt.Traces) != 1 || attempt.Traces[0].Kind != ragspec.TraceKindQuery {
		t.Fatalf("traces = %#v", attempt.Traces)
	}
	if len(attempt.Metrics) != 5 || len(attempt.Artifacts) != 2 || attempt.Artifacts[0].Verification.Status != "verified" || attempt.Artifacts[0].Role != ragspec.ArtifactRoleSpecification {
		t.Fatalf("attempt evidence = %#v", attempt)
	}
	if err := lab.ValidateRunExport(*result.Export); err != nil {
		t.Fatal(err)
	}
	listed, err := store.ListRuns(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].EvidenceOrigin != "native" || listed[0].SourceNamespace != "ledger" || listed[0].EvaluationStatus != "candidate" {
		t.Fatalf("run list provenance/status = %#v", listed)
	}
}

func TestRunnerFailureKeepsPartialTraceAndCoreTerminates(t *testing.T) {
	ctx := context.Background()
	laboratory, store, specification := setup(t, ctx)
	defer func() { _ = store.Close() }()
	result, err := laboratory.Execute(ctx, specification, "PRJ-RAG-FIXTURE", "EXP-RAG", labrunner.New(&labrunner.VerifiedInputResolver{ArtifactRoot: store.ArtifactRoot()}, &fixtureExecutor{failure: errors.New("retrieval failed")}), lab.ExecuteOptions{})
	if err == nil || result == nil || result.Status != "failed" {
		t.Fatalf("result=%#v err=%v", result, err)
	}
	if len(result.Export.Attempts) != 1 || len(result.Export.Attempts[0].Traces) != 1 || result.Export.Attempts[0].TerminalSummary.Status != "failed" {
		t.Fatalf("failed attempt = %#v", result.Export.Attempts)
	}
}

func TestRunnerRetryCreatesSecondAttemptUnderSameRun(t *testing.T) {
	ctx := context.Background()
	laboratory, store, specification := setup(t, ctx)
	defer func() { _ = store.Close() }()
	executor := &fixtureExecutor{failFirst: true}
	result, err := laboratory.Execute(ctx, specification, "PRJ-RAG-FIXTURE", "EXP-RAG", labrunner.New(&labrunner.VerifiedInputResolver{ArtifactRoot: store.ArtifactRoot()}, executor), lab.ExecuteOptions{MaxAttempts: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Attempts) != 2 || result.Attempts[0].Status != "failed" || result.Attempts[1].Status != "succeeded" || result.SelectedAttemptID != result.Attempts[1].ID {
		t.Fatalf("result = %#v", result)
	}
}

func TestRunnerMissingRequiredMetricFailsAttempt(t *testing.T) {
	ctx := context.Background()
	laboratory, store, specification := setup(t, ctx)
	defer func() { _ = store.Close() }()
	result, err := laboratory.Execute(ctx, specification, "PRJ-RAG-FIXTURE", "EXP-RAG", labrunner.New(&labrunner.VerifiedInputResolver{ArtifactRoot: store.ArtifactRoot()}, &fixtureExecutor{omitMetric: "rag.mean_reciprocal_rank"}), lab.ExecuteOptions{})
	if err == nil || result == nil || result.Export.Attempts[0].TerminalSummary.Status != "failed" {
		t.Fatalf("result=%#v err=%v", result, err)
	}
}

func TestRunnerPanicIsClassifiedByCore(t *testing.T) {
	ctx := context.Background()
	laboratory, store, specification := setup(t, ctx)
	defer func() { _ = store.Close() }()
	result, err := laboratory.Execute(ctx, specification, "PRJ-RAG-FIXTURE", "EXP-RAG", labrunner.New(&labrunner.VerifiedInputResolver{ArtifactRoot: store.ArtifactRoot()}, &fixtureExecutor{panic: true}), lab.ExecuteOptions{})
	if err == nil || result == nil || result.Export.Attempts[0].TerminalSummary.Status != "failed" {
		t.Fatalf("result=%#v err=%v", result, err)
	}
}

func setup(t *testing.T, ctx context.Context) (*labsqlite.Laboratory, *labsqlite.Store, lab.SpecificationRecord) {
	t.Helper()
	database := filepath.Join(t.TempDir(), "lab.sqlite")
	if _, err := labsqlite.Migrate(ctx, database, "PRJ-RAG-FIXTURE", false); err != nil {
		t.Fatal(err)
	}
	store, err := labsqlite.Open(ctx, database, labsqlite.ModeExecute)
	if err != nil {
		t.Fatal(err)
	}
	inputs := fixtureInputs(t, store.ArtifactRoot())
	domain := ragspec.Specification{
		SchemaVersion: ragspec.SchemaVersion, Name: "rag-fixture", Dataset: ragspec.DatasetSelection{Split: "development"},
		Representations: []ragspec.Representation{{Name: "raw", Kind: ragspec.RepresentationRawChunks}},
		Retrieval:       ragspec.RetrievalPlan{Channels: []ragspec.Channel{{Name: "lexical", Backend: ragspec.BackendBM25, Representation: "raw", TopK: 10}}, Collapse: ragspec.CollapseDocument, Results: 10},
		Metrics:         ragspec.MetricPlan{RelevanceAt: "2_SUBSTANTIAL", RecallAt: []int{10}, MRR: true},
		Tags:            map[string]string{"status": "candidate", "source": "native"},
	}
	specification, err := ragspec.BuildSpecification(domain, inputs, json.RawMessage(`{"fixture":true}`))
	if err != nil {
		_ = store.Close()
		t.Fatal(err)
	}
	laboratory, err := labsqlite.NewLaboratory(store)
	if err != nil {
		_ = store.Close()
		t.Fatal(err)
	}
	return laboratory, store, specification
}

func fixtureInputs(t *testing.T, root string) []lab.ArtifactRef {
	t.Helper()
	definitions := []struct{ role, kind string }{
		{ragspec.InputRoleCorpusSnapshot, ragspec.InputKindCorpusSnapshot},
		{ragspec.InputRoleChunkSet, ragspec.InputKindChunkSet},
		{ragspec.InputRoleEvaluationDataset, ragspec.InputKindEvaluationDataset},
		{ragspec.InputRoleBM25Index, ragspec.InputKindBM25Index},
	}
	result := make([]lab.ArtifactRef, 0, len(definitions))
	for _, definition := range definitions {
		data := []byte(`{"schemaVersion":"fixture/v1"}` + "\n")
		uri := filepath.ToSlash(filepath.Join("inputs", definition.role+".json"))
		path, err := lab.PrepareArtifactPath(root, uri)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		size := int64(len(data))
		result = append(result, lab.ArtifactRef{Role: definition.role, Kind: definition.kind, Digest: lab.DigestBytes(data), SizeBytes: &size, URI: uri, MediaType: "application/json"})
	}
	return result
}
