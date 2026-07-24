// Package experimentplanjs loads pure JavaScript experiment-plan authoring files.
package experimentplanjs

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dop251/goja"
	"github.com/go-go-golems/go-go-goja/pkg/engine"
	"github.com/go-go-golems/researchctl/pkg/experimentplan"
	_ "github.com/go-go-golems/researchctl/pkg/gojamodules/researchctl"
)

func Load(ctx context.Context, path string) (*experimentplan.ExperimentPlan, error) {
	entry, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve experiment plan path: %w", err)
	}
	if strings.ToLower(filepath.Ext(entry)) != ".js" {
		return nil, fmt.Errorf("experiment plan loader only accepts .js files, got %q", filepath.Ext(entry))
	}
	source, err := os.ReadFile(entry)
	if err != nil {
		return nil, err
	}
	requireOption, err := engine.RequireOptionWithModuleRootsFromScript(entry, engine.DefaultModuleRootsOptions())
	if err != nil {
		return nil, err
	}
	factory, err := engine.NewRuntimeFactoryBuilder().WithRequireOptions(requireOption).UseModuleMiddleware(engine.MiddlewareOnly("researchctl")).Build()
	if err != nil {
		return nil, err
	}
	runtime, err := factory.NewRuntime(engine.WithStartupContext(ctx), engine.WithLifetimeContext(ctx))
	if err != nil {
		return nil, err
	}
	defer func() { _ = runtime.Close(context.Background()) }()
	var payload []byte
	_, err = runtime.Owner.Call(ctx, "researchctl.experiment-plan.load", func(_ context.Context, vm *goja.Runtime) (any, error) {
		wrapped := "var module = { exports: {} }; var exports = module.exports;\n" + string(source) + "\n;globalThis.__researchctlExperimentPlan = module.exports;"
		if _, runErr := vm.RunScript(entry, wrapped); runErr != nil {
			return nil, runErr
		}
		value := vm.Get("__researchctlExperimentPlan")
		if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
			return nil, fmt.Errorf("experiment plan script must export one plan or builder")
		}
		object := value.ToObject(vm)
		if function, ok := goja.AssertFunction(object.Get("toSpec")); ok {
			built, callErr := function(value)
			if callErr != nil {
				return nil, callErr
			}
			value = built
		}
		jsonObject := vm.Get("JSON").ToObject(vm)
		stringify, ok := goja.AssertFunction(jsonObject.Get("stringify"))
		if !ok {
			return nil, fmt.Errorf("JSON.stringify is unavailable")
		}
		encoded, stringifyErr := stringify(jsonObject, value)
		if stringifyErr != nil {
			return nil, stringifyErr
		}
		payload = []byte(encoded.String())
		return nil, nil
	})
	if err != nil {
		return nil, fmt.Errorf("load experiment plan %s: %w", entry, err)
	}
	// Round-trip through generic JSON first so malformed JavaScript exports do not
	// rely on Goja's Go-value conversion semantics.
	if !json.Valid(payload) {
		return nil, fmt.Errorf("experiment plan export is not valid JSON")
	}
	plan, err := experimentplan.DecodeBytes(payload)
	if err != nil {
		return nil, fmt.Errorf("validate experiment plan %s: %w", entry, err)
	}
	return plan, nil
}
