package codesign

import (
	"encoding/json"
	"fmt"

	"github.com/dop251/goja"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

func (m *moduleRuntime) callToSpec(v goja.Value) (goja.Value, error) {
	if goja.IsUndefined(v) || goja.IsNull(v) {
		return v, nil
	}
	obj := v.ToObject(m.vm)
	if obj == nil {
		return v, nil
	}
	fn, ok := goja.AssertFunction(obj.Get("toSpec"))
	if !ok {
		return v, nil
	}
	return fn(v)
}

func (m *moduleRuntime) valueToRunSpec(v goja.Value) (*codesignspec.RunSpec, error) {
	v, err := m.callToSpec(v)
	if err != nil {
		return nil, err
	}
	payload, err := m.stringify(v)
	if err != nil {
		return nil, fmt.Errorf("decode CodesignRun: %w", err)
	}
	var run codesignspec.RunSpec
	if err := json.Unmarshal([]byte(payload), &run); err != nil {
		return nil, fmt.Errorf("decode CodesignRun: %w", err)
	}
	return &run, nil
}

func (m *moduleRuntime) stringify(v goja.Value) (string, error) {
	jsonObj := m.vm.Get("JSON").ToObject(m.vm)
	if jsonObj == nil {
		return "", fmt.Errorf("JSON global is unavailable")
	}
	stringify, ok := goja.AssertFunction(jsonObj.Get("stringify"))
	if !ok {
		return "", fmt.Errorf("JSON.stringify is unavailable")
	}
	out, err := stringify(jsonObj, v)
	if err != nil {
		return "", err
	}
	if goja.IsUndefined(out) {
		return "", fmt.Errorf("value is not JSON serializable")
	}
	return out.String(), nil
}

func (m *moduleRuntime) decodeOptions(v goja.Value, out any) error {
	if goja.IsUndefined(v) || goja.IsNull(v) {
		return nil
	}
	payload, err := m.stringify(v)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(payload), out)
}

func (m *moduleRuntime) toJS(v any) (goja.Value, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return m.vm.RunString("(" + string(b) + ")")
}

func (m *moduleRuntime) toJSExport(v any) (any, error) {
	value, err := m.toJS(v)
	if err != nil {
		return nil, err
	}
	return value.Export(), nil
}
