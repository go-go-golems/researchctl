package spec

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

func TestBuildSpecificationIsStableAcrossSetAndInputOrder(t *testing.T) {
	left := validSpecification()
	left.Metrics.RecallAt = []int{10, 3, 10}
	left.Retrieval.Filter.SourceIDs = []string{"source-b", "source-a", "source-b"}
	right := validSpecification()
	right.Metrics.RecallAt = []int{3, 10}
	right.Retrieval.Filter.SourceIDs = []string{"source-a", "source-b"}

	// Filters are structurally valid even though the v1 runner rejects them.
	leftRecord, err := BuildSpecification(left, validInputs(), json.RawMessage(`{"prototypeSpecificationId":"sha256:old"}`))
	if err != nil {
		t.Fatal(err)
	}
	inputs := validInputs()
	for i, j := 0, len(inputs)-1; i < j; i, j = i+1, j-1 {
		inputs[i], inputs[j] = inputs[j], inputs[i]
	}
	rightRecord, err := BuildSpecification(right, inputs, json.RawMessage(`{"prototypeSpecificationId":"sha256:old"}`))
	if err != nil {
		t.Fatal(err)
	}
	if leftRecord.ID != rightRecord.ID {
		t.Fatalf("normalized identities differ: %s != %s", leftRecord.ID, rightRecord.ID)
	}
	if !bytes.Equal(leftRecord.CanonicalIdentity.DomainConfig, rightRecord.CanonicalIdentity.DomainConfig) {
		t.Fatalf("normalized domain configs differ:\n%s\n%s", leftRecord.CanonicalIdentity.DomainConfig, rightRecord.CanonicalIdentity.DomainConfig)
	}
}

func TestBuildSpecificationFrozenIdentity(t *testing.T) {
	record, err := BuildSpecification(validSpecification(), validInputs(), json.RawMessage(`{"adapter":"fixture"}`))
	if err != nil {
		t.Fatal(err)
	}
	const expected = "sha256:bc0e151dc6ce28c4eada3feefd950b0893264a5201587724ed4e808c0d3cf6f3"
	if record.ID != expected {
		t.Fatalf("identity changed: got %s, want %s", record.ID, expected)
	}
	if err := lab.ValidateExecutionIdentity(record.CanonicalIdentity); err != nil {
		t.Fatalf("core rejected RAG identity: %v", err)
	}
}

func TestStructuralValidation(t *testing.T) {
	value := validSpecification()
	value.Representations = append(value.Representations, value.Representations[0])
	value.Retrieval.Channels[0].Representation = "missing"
	value.Retrieval.Results = 0
	result := ValidateStructural(&value)
	for _, code := range []string{IssueDuplicateName, IssueUnknownReference, IssueInvalidValue} {
		if !hasIssue(result, code) {
			t.Fatalf("expected issue %s, got %+v", code, result.Issues)
		}
	}
}

func TestCapabilityValidationRejectsUnimplementedBehavior(t *testing.T) {
	value := validSpecification()
	value.Representations[0].Kind = RepresentationSummary
	value.Retrieval.Filter.SourceIDs = []string{"wp:1"}
	value.Retrieval.Collapse = CollapseParentChunk
	value.Retrieval.Reranking = &RerankingPlan{Kind: "llamacpp", Model: "model.gguf", CandidateCount: 20, Results: 10}
	result := ValidateCapabilities(&value, Capabilities{})
	if countIssues(result, IssueUnsupportedCapability) != 3 {
		t.Fatalf("expected representation, filter, and collapse capability issues, got %+v", result.Issues)
	}
	if !hasIssue(result, IssueEmbedderRequired) || !hasIssue(result, IssueRerankerRequired) {
		t.Fatalf("expected embedder and reranker requirements, got %+v", result.Issues)
	}
}

func TestCapabilityValidationAcceptsWalkingSkeleton(t *testing.T) {
	value := validSpecification()
	result := ValidateCapabilities(&value, Capabilities{EmbedderConfigured: true})
	if !result.OK() {
		t.Fatalf("walking skeleton rejected: %+v", result.Issues)
	}
}

func TestDecodeRejectsNonCanonicalOrStructurallyUnknownInput(t *testing.T) {
	for _, raw := range []string{
		`{"schemaVersion":"rag-retrieval-spec/v1","unknown":true}`,
		`{"schemaVersion":"rag-retrieval-spec/v1"} {}`,
		`{"schemaVersion":"rag-retrieval-spec/v1","schemaVersion":"rag-retrieval-spec/v1"}`,
		"{\"schemaVersion\":\"rag-retrieval-spec/v1\",\"name\":\"e\\u0301\"}",
		`{"schemaVersion":"rag-retrieval-spec/v1","name":"x","dataset":{"split":"development"},"representations":[],"retrieval":{"channels":[],"collapse":"none","results":9007199254740992},"metrics":{"relevanceAt":"2_SUBSTANTIAL","mrr":true}}`,
	} {
		if _, err := DecodeJSON(strings.NewReader(raw)); err == nil {
			t.Fatalf("expected strict decode failure for %s", raw)
		}
	}
}

func TestInputEnvelopeRequiresBackendArtifactsAndRejectsUnknownRole(t *testing.T) {
	value := validSpecification()
	inputs := validInputs()
	inputs = inputs[:len(inputs)-1]
	if err := ValidateInputEnvelope(value, inputs); err == nil || !strings.Contains(err.Error(), InputRoleEmbeddingSet) {
		t.Fatalf("expected missing embedding input, got %v", err)
	}
	inputs = validInputs()
	inputs = append(inputs, artifact("mystery", "unknown"))
	if err := ValidateInputEnvelope(value, inputs); err == nil || !strings.Contains(err.Error(), "RAG_INPUT_ROLE") {
		t.Fatalf("expected unknown role failure, got %v", err)
	}
}

func TestRequestedMeasuresAreExplicitAndStable(t *testing.T) {
	measures := RequestedMeasures(validSpecification().Metrics)
	var names []string
	for _, measure := range measures {
		names = append(names, measure.Name)
		if !measure.Required || measure.ValueKind != "number" {
			t.Fatalf("unexpected measure contract: %+v", measure)
		}
	}
	expected := []string{
		"rag.query_count", "rag.answerable_query_count", "rag.mean_reciprocal_rank",
		"rag.mean_relevant_document_recall_at_10", "rag.mean_precision_at_1",
		"rag.mean_precision_at_3", "rag.mean_precision_at_10", "rag.mean_ndcg_at_10",
		"rag.wall_clock_duration_ms",
	}
	if strings.Join(names, ",") != strings.Join(expected, ",") {
		t.Fatalf("measure order changed: got %v, want %v", names, expected)
	}
}

func validSpecification() Specification {
	return Specification{
		SchemaVersion:   SchemaVersion,
		Name:            "ttc-raw-hybrid",
		Dataset:         DatasetSelection{Split: "development"},
		Representations: []Representation{{Name: "raw", Kind: RepresentationRawChunks}},
		Retrieval: RetrievalPlan{
			Channels: []Channel{
				{Name: "lexical", Backend: BackendBM25, Representation: "raw", TopK: 50},
				{Name: "semantic", Backend: BackendVector, Representation: "raw", TopK: 50},
			},
			Fusion:   &FusionPlan{Kind: FusionRRF, RankConstant: 60, Weights: map[string]float64{"semantic": 1.25}},
			Collapse: CollapseDocument,
			Results:  10,
		},
		Metrics: MetricPlan{
			RelevanceAt: "2_SUBSTANTIAL",
			RecallAt:    []int{10},
			PrecisionAt: []int{1, 3, 10},
			NDCGAt:      []int{10},
			MRR:         true,
		},
		Tags: map[string]string{"corpus": "ttc", "status": "candidate"},
	}
}

func validInputs() []lab.ArtifactRef {
	return []lab.ArtifactRef{
		artifact(InputRoleCorpusSnapshot, InputKindCorpusSnapshot),
		artifact(InputRoleChunkSet, InputKindChunkSet),
		artifact(InputRoleEvaluationDataset, InputKindEvaluationDataset),
		artifact(InputRoleBM25Index, InputKindBM25Index),
		artifact(InputRoleEmbeddingSet, InputKindEmbeddingSet),
	}
}

func artifact(role, kind string) lab.ArtifactRef {
	digestByte := byte(len(role))
	digest := "sha256:" + strings.Repeat(string([]byte{'a' + digestByte%6}), 64)
	size := int64(100 + len(role))
	return lab.ArtifactRef{Role: role, Kind: kind, Digest: digest, SizeBytes: &size, URI: "inputs/" + role + ".json", MediaType: "application/json"}
}

func hasIssue(result ValidationResult, code string) bool { return countIssues(result, code) > 0 }
func countIssues(result ValidationResult, code string) int {
	count := 0
	for _, issue := range result.Issues {
		if issue.Code == code {
			count++
		}
	}
	return count
}
