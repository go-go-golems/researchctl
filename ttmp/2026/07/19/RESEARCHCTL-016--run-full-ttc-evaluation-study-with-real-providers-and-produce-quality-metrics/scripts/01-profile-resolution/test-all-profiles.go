package main

import (
	"context"
	"fmt"
	"os"

	"github.com/go-go-golems/geppetto/pkg/engineprofiles"
)

func main() {
	entries, _ := engineprofiles.ParseEngineProfileRegistrySourceEntries(os.Getenv("HOME") + "/.config/pinocchio/profiles.yaml")
	specs, _ := engineprofiles.ParseRegistrySourceSpecs(entries)
	chain, _ := engineprofiles.NewChainedRegistryFromSourceSpecs(context.Background(), specs)
	defer chain.Close()

	for _, slug := range []string{
		"umans-glm-5.2", "umans-glm-5.2-no-reasoning", "umans-glm-5.2-low-reasoning",
		"umans-flash", "umans-flash-no-reasoning",
		"mac-ollama-embedding", "mac-bge-reranker",
		"gpt-5-nano-low",
	} {
		resolved, err := chain.ResolveEngineProfile(context.Background(), engineprofiles.ResolveInput{
			EngineProfileSlug: engineprofiles.MustEngineProfileSlug(slug),
		})
		if err != nil {
			fmt.Printf("%-35s ERROR: %v\n", slug, err)
			continue
		}
		ss := resolved.InferenceSettings
		engine := "nil"
		if ss.Chat != nil && ss.Chat.Engine != nil {
			engine = *ss.Chat.Engine
		}
		embType := "nil"
		if ss.Embeddings != nil {
			embType = ss.Embeddings.Type + "/" + ss.Embeddings.Engine
		}
		rerankType := "nil"
		if ss.Rerank != nil {
			rerankType = ss.Rerank.Type + "/" + ss.Rerank.Engine
		}
		reasoning := "nil"
		if ss.Inference != nil && ss.Inference.ReasoningEffort != nil {
			reasoning = *ss.Inference.ReasoningEffort
		}
		fmt.Printf("%-35s chat=%-20s emb=%-25s rerank=%-30s reasoning=%s\n", slug, engine, embType, rerankType, reasoning)
	}
}
