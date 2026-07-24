package codesign

import (
	"os"
	"path/filepath"

	"github.com/dop251/goja"
	"github.com/go-go-golems/researchctl/pkg/codesign/artifacts"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
	"gopkg.in/yaml.v3"
)

func (m *moduleRuntime) validateRun(v goja.Value) (any, error) {
	runSpec, err := m.valueToRunSpec(v)
	if err != nil {
		return nil, err
	}
	return m.toJSExport(codesignspec.ValidateRun(runSpec))
}

func (m *moduleRuntime) toSpec(v goja.Value) (any, error) {
	runSpec, err := m.valueToRunSpec(v)
	if err != nil {
		return nil, err
	}
	return m.toJSExport(runSpec)
}

func (m *moduleRuntime) configHash(v goja.Value) (string, error) {
	runSpec, err := m.valueToRunSpec(v)
	if err != nil {
		return "", err
	}
	return artifacts.ConfigHash(runSpec)
}

func (m *moduleRuntime) context() any {
	value := m.vm.Get("__codesignContext")
	if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return map[string]any{}
	}
	return value.Export()
}

func (m *moduleRuntime) toYaml(v goja.Value) (string, error) {
	body, err := yaml.Marshal(v.Export())
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func (m *moduleRuntime) loadYaml(path string) (any, error) {
	body, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	var out any
	if err := yaml.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (m *moduleRuntime) registerSource(path string) error {
	return appendGlobalArray(m.vm, "__codesignRegisteredSources", path)
}

func appendGlobalArray(vm *goja.Runtime, name string, value any) error {
	current := vm.Get(name)
	var items []any
	if current != nil && !goja.IsUndefined(current) && !goja.IsNull(current) {
		if err := vm.ExportTo(current, &items); err != nil {
			return err
		}
	}
	items = append(items, value)
	return vm.Set(name, items)
}
