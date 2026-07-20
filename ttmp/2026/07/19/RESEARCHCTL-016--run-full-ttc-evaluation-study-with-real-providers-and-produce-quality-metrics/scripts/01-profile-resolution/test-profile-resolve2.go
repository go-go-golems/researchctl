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

	for _, slug := range []string{"umans-glm-5.2", "umans-flash", "umans-glm-5.1"} {
		resolved, err := chain.ResolveEngineProfile(context.Background(), engineprofiles.ResolveInput{
			EngineProfileSlug: engineprofiles.MustEngineProfileSlug(slug),
		})
		if err != nil {
			fmt.Printf("%s: ERROR: %v\n", slug, err)
			continue
		}
		ss := resolved.InferenceSettings
		engine := "nil"
		if ss.Chat != nil && ss.Chat.Engine != nil {
			engine = *ss.Chat.Engine
		}
		fmt.Printf("%s: engine=%s base_url=%s key=%s...\n", slug, engine, ss.API.BaseUrls["openai-base-url"], ss.API.APIKeys["openai-api-key"][:20])
	}
}
