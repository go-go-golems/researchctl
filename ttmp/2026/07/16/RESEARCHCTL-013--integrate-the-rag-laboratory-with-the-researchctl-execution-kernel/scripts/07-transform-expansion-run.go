//go:build ignore

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/go-go-golems/researchctl/pkg/lab"
	ragspec "github.com/go-go-golems/researchctl/pkg/rag/spec"
	"github.com/oklog/ulid"
)

type sourceFile struct {
	SchemaVersion string        `json:"schema_version"`
	GeneratedAt   time.Time     `json:"generated_at"`
	BM25Artifact  string        `json:"bm25_artifact"`
	EmbeddingSet  string        `json:"embedding_set"`
	Provider      string        `json:"provider"`
	TraceLimit    int           `json:"trace_limit"`
	Traces        []sourceTrace `json:"traces"`
}
type sourceTrace struct {
	ID          string      `json:"id"`
	Query       string      `json:"query"`
	BM25        []sourceHit `json:"bm25"`
	Vector      []sourceHit `json:"vector"`
	Hybrid      []sourceHit `json:"hybrid"`
	BM25MS      int64       `json:"bm25_duration_ms"`
	EmbeddingMS int64       `json:"embedding_duration_ms"`
	VectorMS    int64       `json:"vector_duration_ms"`
	FusionMS    int64       `json:"fusion_duration_ms"`
	TotalMS     int64       `json:"total_duration_ms"`
}
type sourceHit struct {
	Rank               int     `json:"rank"`
	ChunkID            string  `json:"chunk_id"`
	DocumentRevisionID string  `json:"document_revision_id"`
	Title              string  `json:"title"`
	URL                string  `json:"url"`
	Score              float64 `json:"score"`
	Channel            string  `json:"channel"`
}
type datasetManifest struct {
	Cards []struct {
		ID                          string   `json:"id"`
		Query                       string   `json:"query"`
		RelevantDocumentRevisionIDs []string `json:"relevantDocumentRevisionIds"`
	} `json:"cards"`
}
type sourceMetrics struct {
	Methods map[string]struct {
		Queries            int     `json:"queries"`
		Answerable         int     `json:"answerable_queries"`
		MRR                float64 `json:"mean_reciprocal_rank"`
		RelevantRecallAt10 float64 `json:"mean_relevant_recall_at_10"`
		RecallAt1          float64 `json:"recall_at_1"`
		RecallAt3          float64 `json:"recall_at_3"`
		RecallAt10         float64 `json:"recall_at_10"`
	} `json:"methods"`
	Latency map[string]any `json:"latency_ms"`
}

func main() {
	tracePath := flag.String("traces", "", "Source expansion traces")
	metricsPath := flag.String("metrics", "", "Source expansion metrics")
	datasetPath := flag.String("dataset", "", "Evaluation dataset manifest JSON")
	out := flag.String("out", "", "Run export output path")
	flag.Parse()
	var source sourceFile
	readJSON(*tracePath, &source)
	var metrics sourceMetrics
	readJSON(*metricsPath, &metrics)
	var dataset datasetManifest
	readJSON(*datasetPath, &dataset)
	cards := map[string]struct {
		query    string
		relevant []string
	}{}
	for _, card := range dataset.Cards {
		cards[card.ID] = struct {
			query    string
			relevant []string
		}{card.Query, card.RelevantDocumentRevisionIDs}
	}

	domain := ragspec.Specification{SchemaVersion: ragspec.SchemaVersion, Name: "ttc-expansion-external-rrf", Dataset: ragspec.DatasetSelection{Split: "development"}, Representations: []ragspec.Representation{{Name: "raw", Kind: ragspec.RepresentationRawChunks}}, Retrieval: ragspec.RetrievalPlan{Channels: []ragspec.Channel{{Name: "bm25", Backend: ragspec.BackendBM25, Representation: "raw", TopK: source.TraceLimit}, {Name: "vector", Backend: ragspec.BackendVector, Representation: "raw", TopK: source.TraceLimit}}, Fusion: &ragspec.FusionPlan{Kind: ragspec.FusionRRF, RankConstant: 60}, Collapse: ragspec.CollapseDocument, Results: 10}, Metrics: ragspec.MetricPlan{RelevanceAt: "2_SUBSTANTIAL", RecallAt: []int{10}, MRR: true}, Tags: map[string]string{"corpus": "ttc", "status": "candidate", "source": "external"}}
	inputs := []lab.ArtifactRef{
		catalog(ragspec.InputRoleCorpusSnapshot, ragspec.InputKindCorpusSnapshot, "sha256:be434a1422487d33e324b5f3833067dcc530efab2df0fea2f7e7bfa9ca86f409"),
		catalog(ragspec.InputRoleChunkSet, ragspec.InputKindChunkSet, "sha256:ef7bdab76583f092d7bc50c9f501fe8c17739d395fcb37d0eaaba5a09c7c9392"),
		catalog(ragspec.InputRoleBM25Index, ragspec.InputKindBM25Index, source.BM25Artifact),
		catalog(ragspec.InputRoleEmbeddingSet, ragspec.InputKindEmbeddingSet, source.EmbeddingSet),
		catalog(ragspec.InputRoleEvaluationDataset, ragspec.InputKindEvaluationDataset, "candidate:ttc-expansion-v1"),
	}
	traceDigest, traceSize := digestFile(*tracePath)
	metricsDigest, metricsSize := digestFile(*metricsPath)
	provenance, _ := lab.CanonicalJSON(map[string]any{"adapter": "rag-expansion-import/v1", "traceDigest": traceDigest, "metricsDigest": metricsDigest, "provider": source.Provider, "candidate": true})
	specification, err := ragspec.BuildSpecification(domain, inputs, provenance)
	must(err)
	runID, attemptID := stableIDs(source.GeneratedAt, traceDigest)
	finished := source.GeneratedAt.Add(time.Second).UTC().Format(time.RFC3339Nano)
	created := source.GeneratedAt.UTC().Format(time.RFC3339Nano)
	export := lab.RunExport{SchemaVersion: lab.RunExportSchemaVersion, Source: lab.ExportSource{Namespace: "rag-eval-ttc-expansion-v0", ExternalRunID: traceDigest}, Specification: specification, Run: lab.RunRecord{ID: runID, ReplicateIndex: 1, CreatedAt: created}}
	attempt := lab.AttemptRecord{ID: attemptID, Index: 1, Runner: lab.RunnerRecord{Name: "rag-eval-standalone-trace", ResolvedVersion: source.SchemaVersion}, Environment: json.RawMessage(`{"execution":"external-standalone-script","provider":"` + source.Provider + `"}`), CreatedAt: created}
	attempt.Events = []lab.EventRecord{{Sequence: 1, Type: "rag.execution.started", RecordedAt: created, Payload: json.RawMessage(fmt.Sprintf(`{"queryCount":%d}`, len(cards)))}}
	sort.Slice(source.Traces, func(i, j int) bool { return source.Traces[i].ID < source.Traces[j].ID })
	for _, item := range source.Traces {
		card, ok := cards[item.ID]
		if !ok {
			continue
		}
		trace := toTrace(source, item, card.relevant)
		value, err := lab.CanonicalJSON(trace)
		must(err)
		attempt.Traces = append(attempt.Traces, lab.TraceRecord{Ordinal: int64(len(attempt.Traces) + 1), Kind: ragspec.TraceKindQuery, Value: value})
	}
	hybrid := metrics.Methods["hybrid"]
	metricValues := []struct {
		name  string
		value float64
		unit  string
	}{
		{"rag.query_count", float64(hybrid.Queries), "queries"}, {"rag.answerable_query_count", float64(hybrid.Answerable), "queries"}, {"rag.mean_reciprocal_rank", hybrid.MRR, "ratio"}, {"rag.mean_relevant_document_recall_at_10", hybrid.RelevantRecallAt10, "ratio"},
	}
	for _, method := range []string{"bm25", "vector"} {
		m := metrics.Methods[method]
		prefix := "rag.external." + method
		metricValues = append(metricValues, struct {
			name  string
			value float64
			unit  string
		}{prefix + ".mean_reciprocal_rank", m.MRR, "ratio"}, struct {
			name  string
			value float64
			unit  string
		}{prefix + ".mean_relevant_document_recall_at_10", m.RelevantRecallAt10, "ratio"})
	}
	metricValues = append(metricValues, struct {
		name  string
		value float64
		unit  string
	}{"rag.wall_clock_duration_ms", 0, "ms"})
	for _, m := range metricValues {
		raw, _ := json.Marshal(m.value)
		projection := m.value
		attempt.Metrics = append(attempt.Metrics, lab.MetricRecord{Ordinal: int64(len(attempt.Metrics) + 1), Name: m.name, ValueKind: "number", Value: raw, NumericProjection: &projection, Unit: m.unit, Metadata: json.RawMessage(`{"source":"external"}`)})
	}
	base := filepath.Dir(*out)
	rel := func(path string) string {
		absolute, _ := filepath.Abs(path)
		value, err := filepath.Rel(base, absolute)
		must(err)
		return filepath.ToSlash(value)
	}
	attempt.Artifacts = []lab.RunArtifact{externalArtifact(1, "source-traces", "rag-expansion-traces", rel(*tracePath), traceDigest, traceSize, source.SchemaVersion, "application/json", created), externalArtifact(2, "source-metrics", "rag-expansion-metrics", rel(*metricsPath), metricsDigest, metricsSize, "rag-eval-expansion-candidate-metrics/v1", "application/json", created)}
	attempt.Events = append(attempt.Events, lab.EventRecord{Sequence: 2, Type: "rag.execution.completed", RecordedAt: finished, Payload: json.RawMessage(fmt.Sprintf(`{"queryCount":%d}`, len(attempt.Traces)))})
	attempt.TerminalSummary = lab.AttemptSummary{Status: "succeeded", RecordedAt: finished, Payload: json.RawMessage(fmt.Sprintf(`{"queryTraceCount":%d,"provisional":true}`, len(attempt.Traces)))}
	export.Attempts = []lab.AttemptRecord{attempt}
	export.RunSummary = lab.RunSummary{Status: "succeeded", SelectedAttemptID: &attemptID, RecordedAt: finished, Payload: json.RawMessage(`{"source":"external-standalone-script","provisional":true}`)}
	must(lab.ValidateRunExport(export))
	encoded, err := json.MarshalIndent(export, "", "  ")
	must(err)
	must(os.WriteFile(*out, append(encoded, '\n'), 0o644))
	fmt.Printf("%s %s traces=%d\n", runID, specification.ID, len(attempt.Traces))
}

func toTrace(source sourceFile, item sourceTrace, relevant []string) ragspec.QueryTrace {
	result := ragspec.QueryTrace{SchemaVersion: ragspec.TraceSchemaVersion, QueryCardID: item.ID, Query: item.Query, DatasetSplit: "development", Channels: []ragspec.ChannelTrace{{Name: "bm25", Backend: ragspec.BackendBM25, Hits: hits(item.BM25)}, {Name: "vector", Backend: ragspec.BackendVector, Hits: hits(item.Vector)}}, Fusion: &ragspec.FusionTrace{Kind: ragspec.FusionRRF, RankConstant: 60, Hits: hits(item.Hybrid)}, Results: hits(item.Hybrid), Relevance: ragspec.RelevanceTrace{ExpectedDocumentRevisionIDs: relevant}, Timing: ragspec.TimingTrace{EmbeddingMilliseconds: item.EmbeddingMS, RetrievalMilliseconds: item.BM25MS + item.VectorMS, FusionMilliseconds: item.FusionMS, TotalMilliseconds: item.TotalMS}}
	set := map[string]bool{}
	for _, id := range relevant {
		set[id] = true
	}
	found := map[string]bool{}
	for _, hit := range result.Results {
		if set[hit.DocumentRevisionID] {
			if result.Relevance.FirstRelevantRank == 0 {
				result.Relevance.FirstRelevantRank = hit.Rank
			}
			found[hit.DocumentRevisionID] = true
		}
	}
	if len(set) > 0 {
		result.Relevance.RelevantDocumentRecall = float64(len(found)) / float64(len(set))
	}
	return result
}
func hits(input []sourceHit) []ragspec.Hit {
	result := make([]ragspec.Hit, 0, len(input))
	for _, h := range input {
		result = append(result, ragspec.Hit{Rank: h.Rank, ChunkID: h.ChunkID, DocumentRevisionID: h.DocumentRevisionID, Score: h.Score, Title: h.Title, URL: h.URL, Channel: h.Channel})
	}
	return result
}
func catalog(role, kind, id string) lab.ArtifactRef {
	return lab.ArtifactRef{Role: role, Kind: kind, Catalog: &lab.CatalogRef{Namespace: "rag-eval-ttc", ID: id}}
}
func externalArtifact(ordinal int64, role, kind, uri, digest string, size int64, schema, media, verified string) lab.RunArtifact {
	return lab.RunArtifact{Ordinal: ordinal, Role: role, Kind: kind, URI: uri, Digest: digest, SizeBytes: size, SchemaVersion: schema, MediaType: media, Metadata: json.RawMessage(`{"source":"external"}`), Verification: lab.ArtifactVerification{Status: "verified", VerifiedAt: verified}}
}
func stableIDs(timestamp time.Time, digest string) (string, string) {
	sum := sha256.Sum256([]byte(digest))
	run := ulid.MustNew(ulid.Timestamp(timestamp), bytes.NewReader(sum[:]))
	attemptSum := sha256.Sum256([]byte("attempt\x00" + digest))
	attempt := ulid.MustNew(ulid.Timestamp(timestamp), bytes.NewReader(attemptSum[:]))
	return "run_" + run.String(), "attempt_" + attempt.String()
}
func digestFile(path string) (string, int64) {
	data, err := os.ReadFile(path)
	must(err)
	sum := sha256.Sum256(data)
	return fmt.Sprintf("sha256:%x", sum), int64(len(data))
}
func readJSON(path string, target any) {
	data, err := os.ReadFile(path)
	must(err)
	must(json.Unmarshal(data, target))
}
func must(err error) {
	if err != nil {
		panic(err)
	}
}
