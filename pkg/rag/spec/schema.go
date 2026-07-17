package spec

import _ "embed"

// DomainSchemaJSON is the frozen authoring schema for rag-retrieval/v1.
//
//go:embed schema/rag-retrieval-v1.schema.json
var DomainSchemaJSON []byte

// QueryTraceSchemaJSON is the frozen per-card evidence schema.
//
//go:embed schema/rag-query-trace-v1.schema.json
var QueryTraceSchemaJSON []byte
