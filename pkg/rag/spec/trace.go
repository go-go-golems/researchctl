package spec

// QueryTrace is the versioned per-card evidence emitted by a RAG runner. The
// final Results list is the exact list used for relevance metric computation.
type QueryTrace struct {
	SchemaVersion string          `json:"schemaVersion" yaml:"schemaVersion"`
	QueryCardID   string          `json:"queryCardId" yaml:"queryCardId"`
	Query         string          `json:"query" yaml:"query"`
	DatasetSplit  string          `json:"datasetSplit" yaml:"datasetSplit"`
	Channels      []ChannelTrace  `json:"channels" yaml:"channels"`
	Fusion        *FusionTrace    `json:"fusion,omitempty" yaml:"fusion,omitempty"`
	Reranking     *RerankingTrace `json:"reranking,omitempty" yaml:"reranking,omitempty"`
	Results       []Hit           `json:"results" yaml:"results"`
	Relevance     RelevanceTrace  `json:"relevance" yaml:"relevance"`
	Timing        TimingTrace     `json:"timing" yaml:"timing"`
}

type ChannelTrace struct {
	Name    string `json:"name" yaml:"name"`
	Backend string `json:"backend" yaml:"backend"`
	Hits    []Hit  `json:"hits" yaml:"hits"`
}

type Hit struct {
	Rank               int     `json:"rank" yaml:"rank"`
	ChunkID            string  `json:"chunkId" yaml:"chunkId"`
	DocumentRevisionID string  `json:"documentRevisionId" yaml:"documentRevisionId"`
	Score              float64 `json:"score" yaml:"score"`
	Title              string  `json:"title,omitempty" yaml:"title,omitempty"`
	URL                string  `json:"url,omitempty" yaml:"url,omitempty"`
	Channel            string  `json:"channel,omitempty" yaml:"channel,omitempty"`
}

type FusionTrace struct {
	Kind         string `json:"kind" yaml:"kind"`
	RankConstant int    `json:"rankConstant" yaml:"rankConstant"`
	Hits         []Hit  `json:"hits" yaml:"hits"`
}

type RerankingTrace struct {
	Kind       string               `json:"kind" yaml:"kind"`
	Model      string               `json:"model" yaml:"model"`
	Candidates []RerankingCandidate `json:"candidates" yaml:"candidates"`
	Results    []RerankingResult    `json:"results" yaml:"results"`
}

type RerankingCandidate struct {
	CandidateID    string  `json:"candidateId" yaml:"candidateId"`
	PreRerankRank  int     `json:"preRerankRank" yaml:"preRerankRank"`
	RetrievalScore float64 `json:"retrievalScore" yaml:"retrievalScore"`
}

type RerankingResult struct {
	CandidateID string  `json:"candidateId" yaml:"candidateId"`
	Rank        int     `json:"rank" yaml:"rank"`
	Score       float64 `json:"score" yaml:"score"`
}

type RelevanceTrace struct {
	ExpectedDocumentRevisionIDs []string `json:"expectedDocumentRevisionIds" yaml:"expectedDocumentRevisionIds"`
	FirstRelevantRank           int      `json:"firstRelevantRank" yaml:"firstRelevantRank"`
	RelevantDocumentRecall      float64  `json:"relevantDocumentRecallAtResults" yaml:"relevantDocumentRecallAtResults"`
}

type TimingTrace struct {
	EmbeddingMilliseconds int64 `json:"embeddingMilliseconds" yaml:"embeddingMilliseconds"`
	RetrievalMilliseconds int64 `json:"retrievalMilliseconds" yaml:"retrievalMilliseconds"`
	FusionMilliseconds    int64 `json:"fusionMilliseconds" yaml:"fusionMilliseconds"`
	RerankingMilliseconds int64 `json:"rerankingMilliseconds" yaml:"rerankingMilliseconds"`
	TotalMilliseconds     int64 `json:"totalMilliseconds" yaml:"totalMilliseconds"`
}
