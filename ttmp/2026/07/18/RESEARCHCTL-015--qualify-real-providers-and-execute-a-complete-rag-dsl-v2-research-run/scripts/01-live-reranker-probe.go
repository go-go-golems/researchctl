//go:build manual

// This is a one-off investigation script from RESEARCHCTL-015. It imports
// github.com/go-go-golems/rag-evaluation-system, a sibling repo that is NOT a
// dependency of researchctl. It is excluded from the default build graph with a
// `manual` build tag so that `go build ./...`, golangci-lint, govulncheck and
// gosec do not pick it up. Build/run it explicitly with:
//
//	go run -tags manual ./ttmp/2026/07/18/RESEARCHCTL-015--.../scripts/01-live-reranker-probe.go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/go-go-golems/rag-evaluation-system/pkg/ragcontract"
	"github.com/go-go-golems/rag-evaluation-system/pkg/ragoperators"
	"github.com/go-go-golems/rag-evaluation-system/pkg/ragproviders"
)

func main() {
	config := os.Getenv("RAG_PROVIDER_CONFIG")
	if config == "" {
		panic("RAG_PROVIDER_CONFIG is required")
	}
	set, err := ragproviders.Load(context.Background(), config)
	if err != nil {
		panic(err)
	}
	defer set.Close()

	op, ok := ragoperators.NativeRegistry().Lookup(ragcontract.OperatorRef{Kind: "rerank.cross-encoder", Version: "v1"})
	if !ok {
		panic("rerank operator missing")
	}
	evidence := []ragoperators.Evidence{
		{Rank: 1, Score: 0.4, Chunk: ragoperators.Chunk{Record: ragcontract.ChunkRecord{ID: "chunk-payroll", TextDigest: "sha256:payroll"}, Text: "A payroll adjustment corrects wages or deductions."}},
		{Rank: 2, Score: 0.3, Chunk: ragoperators.Chunk{Record: ragcontract.ChunkRecord{ID: "chunk-trees", TextDigest: "sha256:trees"}, Text: "Cypress trees tolerate dry conditions."}},
	}
	node := ragcontract.Node{Config: json.RawMessage(`{"model":"reranker-primary","candidateCount":2,"results":2,"truncation":"none","tokenization":"manifest-exact/v1","inputTemplate":"query-document"}`)}
	trace := &ragcontract.QueryTrace{}
	env := &ragoperators.Environment{
		Manifests: set.Manifests,
		Reranker:  set.Reranker,
		Trace:     trace,
		QueryText: "How does TTC calculate a payroll adjustment?",
	}
	output, err := op.Execute(context.Background(), node, map[string]any{"evidence": evidence}, env)
	if err != nil {
		panic(err)
	}
	encoded, err := json.MarshalIndent(map[string]any{"output": output, "reranking": trace.Reranking}, "", "  ")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(encoded))
}
