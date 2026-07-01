package codesign

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/dop251/goja"
	"github.com/go-go-golems/researchctl/pkg/codesign/events"
	"github.com/go-go-golems/researchctl/pkg/codesign/registry"
	"github.com/go-go-golems/researchctl/pkg/codesign/simulator"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

type runOptions struct {
	RunID string `json:"runId"`
}

type manifestOptions struct {
	StartedAt string `json:"startedAt"`
	ProjectID string `json:"projectId"`
}

type writeArtifactsOptions struct {
	Out       string `json:"out"`
	Events    bool   `json:"events"`
	StartedAt string `json:"startedAt"`
	ProjectID string `json:"projectId"`
}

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

func (m *moduleRuntime) valueToRunResult(v goja.Value) (*simulator.RunResult, error) {
	payload, err := m.stringify(v)
	if err != nil {
		return nil, fmt.Errorf("decode RunResult: %w", err)
	}
	var raw struct {
		RunID   string                  `json:"runId"`
		Events  events.Stream           `json:"events"`
		Metrics []registry.MetricResult `json:"metrics"`
	}
	if err := json.Unmarshal([]byte(payload), &raw); err != nil {
		return nil, fmt.Errorf("decode RunResult: %w", err)
	}
	return &simulator.RunResult{RunID: raw.RunID, Events: raw.Events, Metrics: raw.Metrics}, nil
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

func startedAtOption(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("startedAt must be RFC3339: %w", err)
	}
	return parsed, nil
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
