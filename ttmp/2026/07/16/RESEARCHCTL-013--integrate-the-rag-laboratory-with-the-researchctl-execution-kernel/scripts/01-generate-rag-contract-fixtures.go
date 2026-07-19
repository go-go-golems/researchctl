//go:build ignore

// Command 01-generate-rag-contract-fixtures regenerates the frozen Phase 1 RAG
// domain and execution-identity fixtures. Run it from the researchctl root.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-go-golems/researchctl/pkg/lab"
	ragspec "github.com/go-go-golems/researchctl/pkg/rag/spec"
)

func main() {
	root := "ttmp/2026/07/16/RESEARCHCTL-013--integrate-the-rag-laboratory-with-the-researchctl-execution-kernel/fixtures/rag-contract-v1"
	if err := os.MkdirAll(root, 0o755); err != nil {
		panic(err)
	}
	domain := ragspec.Specification{
		SchemaVersion:   ragspec.SchemaVersion,
		Name:            "ttc-raw-hybrid",
		Dataset:         ragspec.DatasetSelection{Split: "development"},
		Representations: []ragspec.Representation{{Name: "raw", Kind: ragspec.RepresentationRawChunks}},
		Retrieval: ragspec.RetrievalPlan{
			Channels: []ragspec.Channel{
				{Name: "lexical", Backend: ragspec.BackendBM25, Representation: "raw", TopK: 50},
				{Name: "semantic", Backend: ragspec.BackendVector, Representation: "raw", TopK: 50},
			},
			Fusion:   &ragspec.FusionPlan{Kind: ragspec.FusionRRF, RankConstant: 60, Weights: map[string]float64{"semantic": 1.25}},
			Collapse: ragspec.CollapseDocument,
			Results:  10,
		},
		Metrics: ragspec.MetricPlan{RelevanceAt: "2_SUBSTANTIAL", RecallAt: []int{10}, PrecisionAt: []int{1, 3, 10}, NDCGAt: []int{10}, MRR: true},
		Tags:    map[string]string{"corpus": "ttc", "status": "candidate"},
	}
	inputs := []lab.ArtifactRef{
		{Role: ragspec.InputRoleCorpusSnapshot, Kind: ragspec.InputKindCorpusSnapshot, Digest: "sha256:be434a1422487d33e324b5f3833067dcc530efab2df0fea2f7e7bfa9ca86f409"},
		{Role: ragspec.InputRoleChunkSet, Kind: ragspec.InputKindChunkSet, Digest: "sha256:ef7bdab76583f092d7bc50c9f501fe8c17739d395fcb37d0eaaba5a09c7c9392"},
		{Role: ragspec.InputRoleBM25Index, Kind: ragspec.InputKindBM25Index, Digest: "sha256:cf6491873ec521135ade41000800751dc8eeaecba52dabbeacda1cf530f7b691"},
		{Role: ragspec.InputRoleEmbeddingSet, Kind: ragspec.InputKindEmbeddingSet, Digest: "sha256:2665c5249b8352ce6904fc00c934534dd179f3eeef0a6a75429a9034be0e03e0"},
		{Role: ragspec.InputRoleEvaluationDataset, Kind: ragspec.InputKindEvaluationDataset, Catalog: &lab.CatalogRef{Namespace: "rag-eval-ttc", ID: "candidate:ttc-baseline-v1"}},
	}
	provenance := json.RawMessage(`{"adapter":"rag-retrieval-runner/v1","prototypeSpecificationId":"sha256:145943f4cd1c66df2d8f96f8b5c3dd2e2b07b6d8f005d31925c3a588d6625f51","sourceRevision":"baa91cf32411d500e3bee78fb16455385315bc64"}`)
	record, err := ragspec.BuildSpecification(domain, inputs, provenance)
	if err != nil {
		panic(err)
	}
	write := func(name string, value any) {
		data, err := json.MarshalIndent(value, "", "  ")
		if err != nil {
			panic(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), append(data, '\n'), 0o644); err != nil {
			panic(err)
		}
	}
	write("rag-domain-specification.json", ragspec.Normalize(domain))
	write("researchctl-execution-specification.json", record)
	write("expected-identity.json", map[string]string{"schemaVersion": ragspec.DomainSchemaVersion, "specificationId": record.ID})
	write("rag-query-trace.json", ragspec.QueryTrace{
		SchemaVersion: ragspec.TraceSchemaVersion, QueryCardID: "ttc-eval-001", Query: "Which conditions does this plant require?", DatasetSplit: "development",
		Channels:  []ragspec.ChannelTrace{{Name: "lexical", Backend: ragspec.BackendBM25, Hits: []ragspec.Hit{{Rank: 1, ChunkID: "sha256:chunk", DocumentRevisionID: "sha256:document", Score: 12.5, Title: "Plant", URL: "https://example.invalid/plant", Channel: "lexical"}}}},
		Results:   []ragspec.Hit{{Rank: 1, ChunkID: "sha256:chunk", DocumentRevisionID: "sha256:document", Score: 12.5, Title: "Plant", URL: "https://example.invalid/plant", Channel: "lexical"}},
		Relevance: ragspec.RelevanceTrace{ExpectedDocumentRevisionIDs: []string{"sha256:document"}, FirstRelevantRank: 1, RelevantDocumentRecall: 1},
		Timing:    ragspec.TimingTrace{RetrievalMilliseconds: 8, TotalMilliseconds: 8},
	})
	fmt.Println(record.ID)
}
