package experimentjs

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dop251/goja"
	"github.com/go-go-golems/go-go-goja/pkg/engine"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

func LoadSpec(ctx context.Context, path string) (*codesignspec.RunSpec, error) {
	entry, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve experiment path: %w", err)
	}
	if strings.ToLower(filepath.Ext(entry)) != ".js" {
		return nil, fmt.Errorf("codesign experiment loader only accepts .js files, got %q", filepath.Ext(entry))
	}
	source, err := os.ReadFile(entry)
	if err != nil {
		return nil, err
	}
	requireOption, err := engine.RequireOptionWithModuleRootsFromScript(entry, engine.DefaultModuleRootsOptions())
	if err != nil {
		return nil, err
	}
	factory, err := engine.NewRuntimeFactoryBuilder().
		WithRequireOptions(requireOption).
		UseModuleMiddleware(engine.MiddlewareOnly("codesign")).
		Build()
	if err != nil {
		return nil, err
	}
	runtime, err := factory.NewRuntime(engine.WithStartupContext(ctx), engine.WithLifetimeContext(ctx))
	if err != nil {
		return nil, err
	}
	defer func() { _ = runtime.Close(context.Background()) }()
	var runSpec codesignspec.RunSpec
	_, err = runtime.Owner.Call(ctx, "codesign.experiment.load-spec", func(_ context.Context, vm *goja.Runtime) (any, error) {
		wrapped := "var module = { exports: {} }; var exports = module.exports;\n" + string(source) + "\n;globalThis.__codesignExperiment = module.exports;"
		if _, runErr := vm.RunScript(entry, wrapped); runErr != nil {
			return nil, runErr
		}
		value := vm.Get("__codesignExperiment")
		if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
			return nil, fmt.Errorf("experiment script must export one codesign run specification or builder")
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
		payload, stringifyErr := stringify(jsonObject, value)
		if stringifyErr != nil {
			return nil, stringifyErr
		}
		if unmarshalErr := json.Unmarshal([]byte(payload.String()), &runSpec); unmarshalErr != nil {
			return nil, unmarshalErr
		}
		return nil, nil
	})
	if err != nil {
		return nil, fmt.Errorf("load codesign experiment %s: %w", entry, err)
	}
	if validation := codesignspec.ValidateRun(&runSpec); !validation.OK() {
		return nil, fmt.Errorf("codesign run validation failed with %d issue(s): %v", len(validation.Issues), validation.Issues)
	}
	return &runSpec, nil
}
