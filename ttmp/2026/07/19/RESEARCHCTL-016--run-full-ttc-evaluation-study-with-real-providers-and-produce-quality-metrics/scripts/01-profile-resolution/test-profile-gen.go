package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/go-go-golems/geppetto/pkg/engineprofiles"
	"github.com/go-go-golems/geppetto/pkg/inference/engine"
	"github.com/go-go-golems/geppetto/pkg/inference/engine/factory"
	"github.com/go-go-golems/geppetto/pkg/turns"
)

func main() {
	entries, _ := engineprofiles.ParseEngineProfileRegistrySourceEntries(os.Getenv("HOME") + "/.config/pinocchio/profiles.yaml")
	specs, _ := engineprofiles.ParseRegistrySourceSpecs(entries)
	chain, _ := engineprofiles.NewChainedRegistryFromSourceSpecs(context.Background(), specs)
	defer chain.Close()

	resolved, err := chain.ResolveEngineProfile(context.Background(), engineprofiles.ResolveInput{
		EngineProfileSlug: engineprofiles.MustEngineProfileSlug("umans-glm-5.2"),
	})
	if err != nil {
		panic(err)
	}
	ss := resolved.InferenceSettings.Clone()
	ss.Chat.Stream = true
	temp := 0.0
	ss.Chat.Temperature = &temp

	fmt.Printf("engine: %s\n", *ss.Chat.Engine)
	fmt.Printf("base_url: %s\n", ss.API.BaseUrls["openai-base-url"])
	fmt.Printf("api_key: %s...\n", ss.API.APIKeys["openai-api-key"][:20])

	eng, err := factory.NewEngineFromSettings(ss)
	if err != nil {
		fmt.Printf("ENGINE ERROR: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("engine built OK")

	turn := turns.NewTurnBuilder().WithUserPrompt("Say hello in one word").Build()
	out, inference, err := engine.RunInferenceWithResult(context.Background(), eng, turn)
	if err != nil {
		fmt.Printf("INFERENCE ERROR: %v\n", err)
		os.Exit(1)
	}
	b, _ := json.Marshal(out.Blocks)
	fmt.Printf("blocks: %s\n", string(b)[:300])
	if inference != nil {
		b, _ := json.Marshal(inference.Usage)
		fmt.Printf("usage: %s\n", string(b))
	}
}
