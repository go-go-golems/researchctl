package researchctl

import (
	"fmt"

	"github.com/dop251/goja_nodejs/require"
	"github.com/go-go-golems/go-go-goja/modules"
	"github.com/go-go-golems/go-go-goja/pkg/tsgen/spec"
	"github.com/go-go-golems/go-go-goja/pkg/xgoja/providerapi"
	_ "github.com/go-go-golems/researchctl/pkg/gojamodules/codesign"
	_ "github.com/go-go-golems/researchctl/pkg/gojamodules/researchctl"
	helpdoc "github.com/go-go-golems/researchctl/pkg/xgoja/providers/researchctl/doc"
)

const PackageID = "researchctl"

var runtimeModuleNames = []string{
	"researchctl",
	"codesign",
}

func Register(registry *providerapi.ProviderRegistry) error {
	entries := make([]providerapi.Entry, 0, len(runtimeModuleNames)+1)
	for _, name := range runtimeModuleNames {
		mod := modules.GetModule(name)
		if mod == nil {
			return fmt.Errorf("researchctl xgoja provider module %q is not registered", name)
		}
		entries = append(entries, nativeModuleEntry(mod))
	}
	entries = append(entries, providerapi.HelpSource{
		Name:        "runtime-api",
		Description: "researchctl and codesign JavaScript API help pages",
		FS:          helpdoc.FS(),
		Root:        ".",
	})
	return registry.Package(PackageID, entries...)
}

func nativeModuleEntry(mod modules.NativeModule) providerapi.Module {
	return providerapi.Module{
		Name:        mod.Name(),
		DefaultAs:   mod.Name(),
		Description: mod.Doc(),
		TypeScript:  nativeModuleTypeScript(mod),
		NewModuleFactory: func(providerapi.ModuleSetupContext) (require.ModuleLoader, error) {
			return mod.Loader, nil
		},
	}
}

func nativeModuleTypeScript(mod modules.NativeModule) *spec.Module {
	declarer, ok := mod.(modules.TypeScriptDeclarer)
	if !ok {
		return nil
	}
	return declarer.TypeScriptModule()
}
