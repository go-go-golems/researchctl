package codesign

import (
	"fmt"

	"github.com/dop251/goja"
	"github.com/go-go-golems/go-go-goja/modules"
	ts "github.com/go-go-golems/go-go-goja/pkg/tsgen/spec"
)

const ModuleName = "codesign"

type module struct{}

var _ modules.NativeModule = (*module)(nil)
var _ modules.TypeScriptDeclarer = (*module)(nil)

func (module) Name() string { return ModuleName }
func (module) Doc() string  { return "CPU/GPU codesign descriptor authoring API" }

func (module) TypeScriptModule() *ts.Module {
	return &ts.Module{Name: ModuleName, RawDTS: []string{codesignDTS}}
}

func (module) Loader(vm *goja.Runtime, moduleObj *goja.Object) {
	rt := &moduleRuntime{vm: vm}
	exports := moduleObj.Get("exports").(*goja.Object)
	rt.mustSet(exports, "runSpec", rt.runSpec)
	rt.mustSet(exports, "validateRun", rt.validateRun)
	rt.mustSet(exports, "toSpec", rt.toSpec)
	rt.mustSet(exports, "configHash", rt.configHash)
	rt.mustSet(exports, "context", rt.context)
	rt.mustSet(exports, "toYaml", rt.toYaml)
	rt.mustSet(exports, "loadYaml", rt.loadYaml)
	rt.mustSet(exports, "registerSource", rt.registerSource)
}

func init() { modules.Register(&module{}) }

type moduleRuntime struct{ vm *goja.Runtime }

func (m *moduleRuntime) mustSet(o *goja.Object, key string, value any) {
	if err := o.Set(key, value); err != nil {
		panic(m.vm.NewGoError(fmt.Errorf("codesign: set export %s: %w", key, err)))
	}
}
