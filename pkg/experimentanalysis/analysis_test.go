package experimentanalysis

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/lab"
	"github.com/stretchr/testify/require"
)

func TestDatasetAnalysisPublicationIsDeterministicAndMissingAware(t *testing.T) {
	exports := []lab.RunExport{fixtureRun("r-b", 1, "succeeded", ptr(8), "seconds"), fixtureRun("r-a", 0, "succeeded", ptr(10), "seconds"), fixtureRun("r-c", 2, "failed", nil, "seconds")}
	first, err := BuildDataset("p", "e", exports)
	require.NoError(t, err)
	second, err := BuildDataset("p", "e", []lab.RunExport{exports[2], exports[0], exports[1]})
	require.NoError(t, err)
	require.Equal(t, first.Digest, second.Digest)
	spec := Spec{SchemaVersion: SpecSchema, ID: "fixture", Title: "Fixture", GroupBy: []string{"batch"}, Reducers: []Reducer{{Name: "elapsed", Kind: "mean-ci", Metric: "workflow.elapsed", RequiredUnit: "seconds"}, {Name: "missingElapsed", Kind: "count-missing", Metric: "workflow.elapsed"}, {Name: "failures", Kind: "count-failed"}}, Charts: []Chart{{ID: "elapsed", Title: "Elapsed", X: "batch", Y: "elapsed.mean"}}}
	first, err = SelectMetrics(first, spec)
	require.NoError(t, err)
	result, err := Analyze(first, spec, "sha256:source")
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	require.Equal(t, 3, result.Rows[0]["runsRequested"])
	require.Equal(t, 1, result.Rows[0]["runsFailed"])
	require.Equal(t, 1, result.Rows[0]["missingElapsed"])
	published, dir, err := Publish(t.TempDir(), first, result)
	require.NoError(t, err)
	require.NotEmpty(t, published.Digest)
	for _, name := range []string{"dataset.json", "table.json", "table.csv", "chart-elapsed.svg", "report.md", "result.json"} {
		path := filepath.Join(dir, name)
		body, err := os.ReadFile(path)
		require.NoError(t, err)
		require.NotContains(t, string(body), "SECRET_ANALYSIS_CANARY")
		info, err := os.Stat(path)
		require.NoError(t, err)
		require.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	}
	_, _, err = Publish(filepath.Dir(filepath.Dir(dir)), first, result)
	require.NoError(t, err)
}

func TestAnalysisAggregatesExplicitQueryScopesWithinEachRun(t *testing.T) {
	exports := []lab.RunExport{fixtureRun("a", 0, "succeeded", ptr(1), "seconds"), fixtureRun("b", 1, "succeeded", ptr(1), "seconds")}
	for index := range exports {
		one, two := float64(index+1), float64(index+3)
		for ordinal, value := range []*float64{&one, &two} {
			raw, _ := json.Marshal(*value)
			exports[index].Attempts[0].Metrics = append(exports[index].Attempts[0].Metrics, lab.MetricRecord{Ordinal: int64(10 + ordinal), Name: "rag.mrr", Scope: fmt.Sprintf("rag.query.q%d", ordinal+1), ValueKind: "number", Value: raw, NumericProjection: value, Unit: "ratio"})
		}
	}
	dataset, err := BuildDataset("p", "e", exports)
	require.NoError(t, err)
	spec := Spec{SchemaVersion: SpecSchema, ID: "scoped", Reducers: []Reducer{{Name: "mrr", Kind: "mean", Metric: "rag.mrr", ScopePrefix: "rag.query.", WithinRun: "mean"}}}
	dataset, err = SelectMetrics(dataset, spec)
	require.NoError(t, err)
	result, err := Analyze(dataset, spec, "sha256:source")
	require.NoError(t, err)
	summary := result.Rows[0]["mrr"].(map[string]any)
	require.Equal(t, 2, summary["n"])
	require.Equal(t, 2.5, summary["value"])
}

func TestAnalysisRejectsMixedUnitsAndUnknownSourceFields(t *testing.T) {
	exports := []lab.RunExport{fixtureRun("a", 0, "succeeded", ptr(1), "seconds"), fixtureRun("b", 1, "succeeded", ptr(2), "milliseconds")}
	dataset, err := BuildDataset("p", "e", exports)
	require.NoError(t, err)
	_, err = Analyze(dataset, Spec{SchemaVersion: SpecSchema, ID: "x", Reducers: []Reducer{{Name: "elapsed", Kind: "mean", Metric: "workflow.elapsed"}}}, "sha256:x")
	require.ErrorContains(t, err, "mixes units")
	path := filepath.Join(t.TempDir(), "analysis.js")
	require.NoError(t, os.WriteFile(path, []byte(`module.exports={schemaVersion:"researchctl-analysis-spec/v1",id:"x",groupBy:[],reducers:[{name:"n",kind:"count"}],unknown:true}`), 0o644))
	_, _, err = LoadSpec(context.Background(), path)
	require.ErrorContains(t, err, "unknown field")
}

func fixtureRun(id string, replicate int64, status string, value *float64, unit string) lab.RunExport {
	factor, _ := json.Marshal(map[string]any{"batch": 2})
	attemptID := "attempt-" + id
	secretRaw, _ := json.Marshal("SECRET_ANALYSIS_CANARY")
	metrics := []lab.MetricRecord{{Ordinal: 99, Name: "private.payload", ValueKind: "string", Value: secretRaw, TextProjection: "SECRET_ANALYSIS_CANARY"}}
	if value != nil {
		raw, _ := json.Marshal(*value)
		metrics = append(metrics, lab.MetricRecord{Ordinal: 1, Name: "workflow.elapsed", ValueKind: "number", Value: raw, NumericProjection: value, Unit: unit})
	}
	selected := attemptID
	return lab.RunExport{Specification: lab.SpecificationRecord{ID: "spec", Labels: map[string]string{"caseId": "case"}, CanonicalIdentity: lab.ExecutionIdentity{Factors: factor}}, Run: lab.RunRecord{ID: id, ReplicateIndex: replicate}, Attempts: []lab.AttemptRecord{{ID: attemptID, Index: 1, Metrics: metrics, Artifacts: []lab.RunArtifact{}, Traces: []lab.TraceRecord{}}}, RunSummary: lab.RunSummary{Status: status, SelectedAttemptID: &selected}}
}
func ptr(v float64) *float64 { return &v }
