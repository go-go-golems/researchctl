package codesign

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/dop251/goja"
	"github.com/go-go-golems/go-go-goja/pkg/engine"
)

func newRuntime(t *testing.T) *engine.Runtime {
	t.Helper()
	ctx := context.Background()
	factory, err := engine.NewRuntimeFactoryBuilder().UseModuleMiddleware(engine.MiddlewareOnly("codesign")).Build()
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := factory.NewRuntime(engine.WithStartupContext(ctx), engine.WithLifetimeContext(ctx))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runtime.Close(context.Background()) })
	return runtime
}
func evalJSON[T any](t *testing.T, runtime *engine.Runtime, name, script string) T {
	t.Helper()
	value, err := runtime.Owner.Call(context.Background(), name, func(_ context.Context, vm *goja.Runtime) (any, error) {
		result, err := vm.RunString(`JSON.stringify((()=>{` + script + `})())`)
		if err != nil {
			return nil, err
		}
		return result.String(), nil
	})
	if err != nil {
		t.Fatalf("run JS %s: %v", name, err)
	}
	var out T
	if err := json.Unmarshal([]byte(value.(string)), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestCodesignModuleIsDescriptorOnly(t *testing.T) {
	runtime := newRuntime(t)
	exports := evalJSON[map[string]string](t, runtime, "codesign.exports", `const c=require("codesign");return {runSpec:typeof c.runSpec,toSpec:typeof c.toSpec,run:typeof c.run,writeArtifacts:typeof c.writeArtifacts,writeYamlArtifact:typeof c.writeYamlArtifact,compareMetric:typeof c.compareMetric};`)
	if exports["runSpec"] != "function" || exports["toSpec"] != "function" {
		t.Fatalf("missing descriptor exports: %#v", exports)
	}
	for _, name := range []string{"run", "writeArtifacts", "writeYamlArtifact", "compareMetric"} {
		if exports[name] != "undefined" {
			t.Fatalf("legacy lifecycle export %s returned", name)
		}
	}
}

func TestCodesignBuilderProducesCanonicalSpecification(t *testing.T) {
	runtime := newRuntime(t)
	spec := evalJSON[map[string]any](t, runtime, "codesign.spec", `const c=require("codesign");const b=c.runSpec("descriptor").experiment("EXP-001").backend("cpu-sim").topology(t=>t.cpu("cpu0",{speed:2})).workload(w=>w.fixed({count:2}).stage("infer",{computeUnits:10,supportedDevices:["cpu0"]})).policy("first_available").metrics(m=>m.requestCount("requests"));return {spec:b.toSpec(),validation:b.validate(),hasRun:typeof b.run};`)
	if spec["hasRun"] != "undefined" {
		t.Fatal("builder run lifecycle returned")
	}
	body, _ := json.Marshal(spec["spec"])
	if !json.Valid(body) || !contains(string(body), `"experimentId":"EXP-001"`) {
		t.Fatalf("bad spec: %s", body)
	}
	validation := spec["validation"].(map[string]any)
	if issues, ok := validation["issues"].([]any); ok && len(issues) != 0 {
		t.Fatalf("validation issues: %#v", issues)
	}
}

func TestTypeScriptDeclarationGolden(t *testing.T) {
	want, err := os.ReadFile("testdata/codesign.d.ts.golden")
	if err != nil {
		t.Fatal(err)
	}
	if string(want) != codesignDTS+"\n" {
		t.Fatalf("dts mismatch; run descriptor generation")
	}
}
func contains(value, part string) bool {
	for i := 0; i+len(part) <= len(value); i++ {
		if value[i:i+len(part)] == part {
			return true
		}
	}
	return false
}
