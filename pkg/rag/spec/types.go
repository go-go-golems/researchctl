// Package spec defines the pure, versioned RAG retrieval domain contract.
//
// The types in this package describe scientific retrieval semantics only.
// Run IDs, attempts, timestamps, persistence, and artifact custody belong to
// the domain-neutral laboratory in pkg/lab.
package spec

const (
	Domain              = "rag-retrieval"
	DomainSchemaVersion = "rag-retrieval/v1"
	SchemaVersion       = "rag-retrieval-spec/v1"
	TraceSchemaVersion  = "rag-query-trace/v1"
	RunnerVersion       = "rag-retrieval-runner/v1"
)

const (
	RepresentationRawChunks = "rawChunks"
	RepresentationSummary   = "summary"
	RepresentationQuestions = "questions"

	BackendBM25   = "bm25"
	BackendVector = "vector"

	FusionRRF = "rrf"

	CollapseNone        = "none"
	CollapseDocument    = "document"
	CollapseParentChunk = "parentChunk"
)

const (
	InputRoleCorpusSnapshot    = "corpus-snapshot"
	InputRoleChunkSet          = "chunk-set"
	InputRoleBM25Index         = "bm25-index"
	InputRoleEmbeddingSet      = "embedding-set"
	InputRoleEvaluationDataset = "evaluation-dataset"
	InputRoleRepresentationSet = "representation-set"
	InputRoleRerankerModel     = "reranker-model"
)

const (
	InputKindCorpusSnapshot    = "rag-corpus-snapshot"
	InputKindChunkSet          = "rag-chunk-set"
	InputKindBM25Index         = "rag-bm25-index"
	InputKindEmbeddingSet      = "rag-embedding-set"
	InputKindEvaluationDataset = "rag-evaluation-dataset"
	InputKindRepresentationSet = "rag-representation-set"
	InputKindModel             = "model"
)

type Specification struct {
	SchemaVersion   string            `json:"schemaVersion" yaml:"schemaVersion"`
	Name            string            `json:"name" yaml:"name"`
	Dataset         DatasetSelection  `json:"dataset" yaml:"dataset"`
	Representations []Representation  `json:"representations" yaml:"representations"`
	Retrieval       RetrievalPlan     `json:"retrieval" yaml:"retrieval"`
	Metrics         MetricPlan        `json:"metrics" yaml:"metrics"`
	Tags            map[string]string `json:"tags,omitempty" yaml:"tags,omitempty"`
}

type DatasetSelection struct {
	Split string `json:"split" yaml:"split"`
}

type Representation struct {
	Name string `json:"name" yaml:"name"`
	Kind string `json:"kind" yaml:"kind"`
}

type RetrievalPlan struct {
	Filter    FilterSpec     `json:"filter,omitempty" yaml:"filter,omitempty"`
	Channels  []Channel      `json:"channels" yaml:"channels"`
	Fusion    *FusionPlan    `json:"fusion,omitempty" yaml:"fusion,omitempty"`
	Reranking *RerankingPlan `json:"reranking,omitempty" yaml:"reranking,omitempty"`
	Collapse  string         `json:"collapse" yaml:"collapse"`
	Results   int            `json:"results" yaml:"results"`
}

type Channel struct {
	Name           string     `json:"name" yaml:"name"`
	Backend        string     `json:"backend" yaml:"backend"`
	Representation string     `json:"representation" yaml:"representation"`
	TopK           int        `json:"topK" yaml:"topK"`
	Filter         FilterSpec `json:"filter,omitempty" yaml:"filter,omitempty"`
}

type FilterSpec struct {
	SourceIDs      []string          `json:"sourceIds,omitempty" yaml:"sourceIds,omitempty"`
	DocumentIDs    []string          `json:"documentIds,omitempty" yaml:"documentIds,omitempty"`
	ContentTypes   []string          `json:"contentTypes,omitempty" yaml:"contentTypes,omitempty"`
	MetadataEquals map[string]string `json:"metadataEquals,omitempty" yaml:"metadataEquals,omitempty"`
}

type FusionPlan struct {
	Kind         string             `json:"kind" yaml:"kind"`
	RankConstant int                `json:"rankConstant" yaml:"rankConstant"`
	Weights      map[string]float64 `json:"weights,omitempty" yaml:"weights,omitempty"`
}

type RerankingPlan struct {
	Kind           string `json:"kind" yaml:"kind"`
	Model          string `json:"model" yaml:"model"`
	CandidateCount int    `json:"candidateCount" yaml:"candidateCount"`
	Results        int    `json:"results" yaml:"results"`
}

type MetricPlan struct {
	RelevanceAt string `json:"relevanceAt" yaml:"relevanceAt"`
	RecallAt    []int  `json:"recallAt,omitempty" yaml:"recallAt,omitempty"`
	PrecisionAt []int  `json:"precisionAt,omitempty" yaml:"precisionAt,omitempty"`
	NDCGAt      []int  `json:"ndcgAt,omitempty" yaml:"ndcgAt,omitempty"`
	MRR         bool   `json:"mrr" yaml:"mrr"`
}

func (f FilterSpec) Empty() bool {
	return len(f.SourceIDs) == 0 && len(f.DocumentIDs) == 0 && len(f.ContentTypes) == 0 && len(f.MetadataEquals) == 0
}
