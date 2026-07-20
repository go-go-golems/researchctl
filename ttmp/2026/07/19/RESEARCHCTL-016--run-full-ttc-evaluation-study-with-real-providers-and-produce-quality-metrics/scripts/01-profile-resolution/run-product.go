package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/go-go-golems/rag-evaluation-system/pkg/ragoperators"
	"github.com/go-go-golems/rag-evaluation-system/pkg/ragproduct"
	"github.com/go-go-golems/rag-evaluation-system/pkg/ragproviders"
)

func main() {
	planPath := os.Args[1]
	corpusPath := os.Args[2]
	configPath := os.Args[3]
	query := os.Args[4]

	planFile, _ := os.Open(planPath)
	defer planFile.Close()
	plan, err := ragproduct.Load(planFile)
	if err != nil { panic(err) }

	corpusFile, _ := os.Open(corpusPath)
	defer corpusFile.Close()
	var corpus ragoperators.CorpusArtifact
	if err := json.NewDecoder(corpusFile).Decode(&corpus); err != nil { panic(err) }

	set, err := ragproviders.Load(context.Background(), configPath)
	if err != nil { panic(err) }
	defer set.Close()

	bindings := ragproduct.Bindings{
		Corpus:    corpus,
		Manifests: set.Manifests,
		Schemas:   set.Schemas,
		Generator:  set.Generator,
		Embedder:   set.Embedder,
		Reranker:   set.Reranker,
		Cache:      set.Cache,
	}
	runtime, err := ragproduct.New(context.Background(), plan, bindings)
	if err != nil { panic(err) }
	defer runtime.Close()

	fmt.Fprintf(os.Stderr, "plan=%s\n", runtime.PlanID())

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	req := ragproduct.Request{
		ID:     "req-001",
		Values: map[string]any{"query": query},
	}
	resp, err := runtime.Execute(ctx, req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "EXECUTE ERROR: %v\n", err)
		os.Exit(1)
	}
	encoded, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Println(string(encoded))
}
