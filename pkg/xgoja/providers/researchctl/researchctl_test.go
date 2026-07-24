package researchctl

import (
	"context"
	"testing"

	"github.com/dop251/goja"
	"github.com/dop251/goja_nodejs/require"
	"github.com/go-go-golems/go-go-goja/pkg/xgoja/providerapi"
)

func TestRegisterResearchctlProvider(t *testing.T) {
	registry := providerapi.NewProviderRegistry()
	if err := Register(registry); err != nil {
		t.Fatalf("register provider: %v", err)
	}
	packages := registry.Packages()
	if len(packages) != 1 {
		t.Fatalf("packages len = %d, want 1", len(packages))
	}
	if packages[0].ID != PackageID {
		t.Fatalf("package ID = %q, want %q", packages[0].ID, PackageID)
	}
	for _, name := range []string{"researchctl", "codesign"} {
		mod, ok := registry.ResolveModule(PackageID, name)
		if !ok {
			t.Fatalf("missing module %q", name)
		}
		if mod.DefaultAs != name {
			t.Fatalf("module %q default alias = %q, want %q", name, mod.DefaultAs, name)
		}
		if mod.Description == "" {
			t.Fatalf("module %q has empty description", name)
		}
		if mod.TypeScript == nil {
			t.Fatalf("module %q missing TypeScript descriptor", name)
		}
		loader, err := mod.NewModuleFactory(providerapi.ModuleSetupContext{Context: context.Background(), Name: name, As: name})
		if err != nil {
			t.Fatalf("module %q factory: %v", name, err)
		}
		if loader == nil {
			t.Fatalf("module %q returned nil loader", name)
		}
	}
	helpSource, ok := registry.ResolveHelpSource(PackageID, "runtime-api")
	if !ok {
		t.Fatalf("missing runtime-api help source")
	}
	if helpSource.FS == nil {
		t.Fatalf("help source has nil filesystem")
	}
	if _, err := helpSource.FS.Open("researchctl-js-user-guide.md"); err != nil {
		t.Fatalf("help source missing researchctl guide: %v", err)
	}
	if _, err := helpSource.FS.Open("codesign-js-api-reference.md"); err != nil {
		t.Fatalf("help source missing codesign reference: %v", err)
	}
}

func TestProviderModuleFactoriesLoadThroughGojaRequire(t *testing.T) {
	providerRegistry := providerapi.NewProviderRegistry()
	if err := Register(providerRegistry); err != nil {
		t.Fatalf("register provider: %v", err)
	}
	requireRegistry := require.NewRegistry()
	for _, name := range []string{"researchctl", "codesign"} {
		mod, ok := providerRegistry.ResolveModule(PackageID, name)
		if !ok {
			t.Fatalf("missing module %q", name)
		}
		loader, err := mod.NewModuleFactory(providerapi.ModuleSetupContext{Context: context.Background(), Name: name, As: name})
		if err != nil {
			t.Fatalf("module %q factory: %v", name, err)
		}
		requireRegistry.RegisterNativeModule(name, loader)
	}
	vm := goja.New()
	requireRegistry.Enable(vm)
	out, err := vm.RunString(`
		const researchctl = require("researchctl");
		const codesign = require("codesign");
		JSON.stringify({
			researchProject: typeof researchctl.project,
			researchValidate: typeof researchctl.validate,
			codesignRunSpec: typeof codesign.runSpec,
			codesignRun: typeof codesign.run,
		});
	`)
	if err != nil {
		t.Fatalf("require provider modules: %v", err)
	}
	want := `{"researchProject":"function","researchValidate":"function","codesignRunSpec":"function","codesignRun":"undefined"}`
	if got := out.String(); got != want {
		t.Fatalf("exports = %s, want %s", got, want)
	}
}
