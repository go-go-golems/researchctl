package main

import (
	"context"
	"fmt"
	"os"

	"github.com/go-go-golems/geppetto/pkg/engineprofiles"
	"github.com/go-go-golems/geppetto/pkg/steps/ai/settings"
)

func main() {
	entries, err := engineprofiles.ParseEngineProfileRegistrySourceEntries(os.Getenv("HOME") + "/.config/pinocchio/profiles.yaml")
	if err != nil {
		panic(err)
	}
	specs, err := engineprofiles.ParseRegistrySourceSpecs(entries)
	if err != nil {
		panic(err)
	}
	chain, err := engineprofiles.NewChainedRegistryFromSourceSpecs(context.Background(), specs)
	if err != nil {
		panic(err)
	}
	defer chain.Close()

	// List available profiles
	regs, _ := chain.ListRegistries(context.Background())
	for _, r := range regs {
		fmt.Printf("registry: %s (default: %s, %d profiles)\n", r.Slug, r.DefaultEngineProfileSlug, r.EngineProfileCount)
		profs, _ := chain.ListEngineProfiles(context.Background(), r.Slug)
		for _, p := range profs {
			if p.Slug == "umans-glm-5.1" || p.Slug == "umans-flash" || p.Slug == "umans-base" {
				fmt.Printf("  profile: %s\n", p.Slug)
			}
		}
	}

	// Resolve umans-glm-5.1
	resolved, err := chain.ResolveEngineProfile(context.Background(), engineprofiles.ResolveInput{
		EngineProfileSlug: engineprofiles.MustEngineProfileSlug("umans-glm-5.1"),
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("\n=== resolved umans-glm-5.1 ===")
	fmt.Printf("registry: %s, profile: %s\n", resolved.RegistrySlug, resolved.EngineProfileSlug)
	ss := resolved.InferenceSettings
	if ss.Chat != nil {
		fmt.Printf("chat.engine: %s, api_type: %s\n", *ss.Chat.Engine, *ss.Chat.ApiType)
	}
	fmt.Printf("api_key_configured: %t\n", ss.API.APIKeys["openai-api-key"] != "")

	// Build engine from settings
	_ = settings.NewInferenceSettings // just to confirm import
	fmt.Printf("metadata_entries: %d\n", len(resolved.Metadata))
}
