package experimentjs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dop251/goja"
	"github.com/go-go-golems/go-go-goja/pkg/engine"
	ragspec "github.com/go-go-golems/researchctl/pkg/rag/spec"
)

// LoadSpec loads one already-exported pure RAG specification from JavaScript.
// The script must assign the plain value to module.exports; authoring with
// require("rag") remains in rag-evaluation-system and produces this value.
func LoadSpec(ctx context.Context, path string) (*ragspec.Specification, error) {
	entry, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if strings.ToLower(filepath.Ext(entry)) != ".js" {
		return nil, fmt.Errorf("RAG specification loader only accepts .js files, got %q", filepath.Ext(entry))
	}
	source, err := os.ReadFile(entry)
	if err != nil {
		return nil, err
	}
	factory, err := engine.NewRuntimeFactoryBuilder().Build()
	if err != nil {
		return nil, err
	}
	runtime, err := factory.NewRuntime(engine.WithStartupContext(ctx), engine.WithLifetimeContext(ctx))
	if err != nil {
		return nil, err
	}
	defer func() { _ = runtime.Close(context.Background()) }()
	var payload []byte
	_, err = runtime.Owner.Call(ctx, "rag.experiment.load-spec", func(_ context.Context, vm *goja.Runtime) (any, error) {
		wrapped := "var module = { exports: {} }; var exports = module.exports;\n" + string(source) + "\n;globalThis.__ragSpecification = module.exports;"
		if _, runErr := vm.RunScript(entry, wrapped); runErr != nil {
			return nil, runErr
		}
		value := vm.Get("__ragSpecification")
		if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
			return nil, fmt.Errorf("script must export one pure rag-retrieval-spec/v1 value")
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
		return nil, fmt.Errorf("load RAG specification %s: %w", entry, err)
	}
	specification, err := ragspec.DecodeJSON(bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	if validation := ragspec.ValidateStructural(specification); !validation.OK() {
		issues, _ := json.Marshal(validation.Issues)
		return nil, fmt.Errorf("RAG specification validation failed: %s", issues)
	}
	return specification, nil
}
