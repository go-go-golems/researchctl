package spec

const (
	EventExecutionStarted   = "rag.execution.started"
	EventQueryStarted       = "rag.query.started"
	EventQueryCompleted     = "rag.query.completed"
	EventRerankerStarted    = "rag.reranker.started"
	EventRerankerCompleted  = "rag.reranker.completed"
	EventExecutionCompleted = "rag.execution.completed"
)

const (
	TraceKindQuery = "rag-query-trace.v1"

	ArtifactRoleSpecification = "rag-specification"
	ArtifactRoleTraceBundle   = "rag-query-traces"
	ArtifactRoleMetrics       = "rag-metrics"

	ArtifactKindSpecification = "rag-retrieval-specification"
	ArtifactKindTraceBundle   = "rag-query-trace-bundle"
	ArtifactKindMetrics       = "rag-metrics"
)
