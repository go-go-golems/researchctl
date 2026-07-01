package codesign

import (
	"fmt"
	"math"

	"github.com/dop251/goja"
	"github.com/go-go-golems/researchctl/pkg/codesign/builtin"
	"github.com/go-go-golems/researchctl/pkg/codesign/events"
	"github.com/go-go-golems/researchctl/pkg/codesign/registry"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

const (
	callbackDeviceType = "js_device"
	callbackPolicyType = "js_policy"
	callbackMetricType = "js_metric"
)

type callbackDevice struct {
	m      *moduleRuntime
	id     string
	kind   string
	config codesignspec.JsonObject
	fn     goja.Callable
}

type callbackPolicy struct {
	m  *moduleRuntime
	id string
	fn goja.Callable
}

type callbackMetric struct {
	m    *moduleRuntime
	id   string
	unit string
	fn   goja.Callable
}

func (m *moduleRuntime) registry() (*registry.Registry, error) {
	reg, err := builtin.NewRegistry()
	if err != nil {
		return nil, err
	}
	if err := reg.RegisterDevice(callbackDeviceType, func(spec codesignspec.DeviceSpec) (registry.Device, error) {
		callbackID := callbackID(spec.ID, spec.Config)
		fn := m.callbackDevices[callbackID]
		if fn == nil {
			return nil, fmt.Errorf("JavaScript device callback %q is not registered", callbackID)
		}
		callable, ok := goja.AssertFunction(fn)
		if !ok {
			return nil, fmt.Errorf("JavaScript device callback %q is not a function", callbackID)
		}
		return &callbackDevice{m: m, id: spec.ID, kind: spec.Type, config: spec.Config, fn: callable}, nil
	}); err != nil {
		return nil, err
	}
	if err := reg.RegisterPolicy(callbackPolicyType, func(spec codesignspec.PolicySpec) (registry.Policy, error) {
		callbackID := callbackID(spec.ID, spec.Config)
		fn := m.callbackPolicies[callbackID]
		if fn == nil {
			return nil, fmt.Errorf("JavaScript policy callback %q is not registered", callbackID)
		}
		callable, ok := goja.AssertFunction(fn)
		if !ok {
			return nil, fmt.Errorf("JavaScript policy callback %q is not a function", callbackID)
		}
		return &callbackPolicy{m: m, id: spec.ID, fn: callable}, nil
	}); err != nil {
		return nil, err
	}
	if err := reg.RegisterMetric(callbackMetricType, func(spec codesignspec.MetricSpec) (registry.Metric, error) {
		callbackID := callbackID(spec.ID, spec.Config)
		fn := m.callbackMetrics[callbackID]
		if fn == nil {
			return nil, fmt.Errorf("JavaScript metric callback %q is not registered", callbackID)
		}
		callable, ok := goja.AssertFunction(fn)
		if !ok {
			return nil, fmt.Errorf("JavaScript metric callback %q is not a function", callbackID)
		}
		unit := ""
		if spec.Config != nil {
			unit, _ = spec.Config["unit"].(string)
		}
		return &callbackMetric{m: m, id: spec.ID, unit: unit, fn: callable}, nil
	}); err != nil {
		return nil, err
	}
	return reg, nil
}

func callbackID(id string, config codesignspec.JsonObject) string {
	if config != nil {
		if v, ok := config["callbackId"].(string); ok && v != "" {
			return v
		}
	}
	return id
}

func (d *callbackDevice) ID() string   { return d.id }
func (d *callbackDevice) Type() string { return d.kind }
func (d *callbackDevice) CanRun(task registry.Task) bool {
	if len(task.SupportedDevices) == 0 {
		return true
	}
	for _, id := range task.SupportedDevices {
		if id == d.id {
			return true
		}
	}
	return false
}
func (d *callbackDevice) Estimate(task registry.Task, state registry.State) registry.Estimate {
	fallback := d.fallbackEstimate(task, state)
	taskValue, _ := d.m.toJS(task)
	stateValue, _ := d.m.toJS(state)
	fallbackValue, _ := d.m.toJS(fallback)
	value, err := d.fn(goja.Undefined(), d.m.vm.ToValue("estimate"), taskValue, stateValue, fallbackValue)
	if err != nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return fallback
	}
	var out registry.Estimate
	if err := d.m.decodeOptions(value, &out); err != nil {
		return fallback
	}
	if out.FinishNS == 0 {
		if out.DurationNS == 0 {
			out.DurationNS = fallback.DurationNS
		}
		if out.StartNS == 0 {
			out.StartNS = fallback.StartNS
		}
		out.FinishNS = out.StartNS + out.DurationNS
	}
	if out.Score == 0 {
		out.Score = float64(out.FinishNS)
	}
	return out
}
func (d *callbackDevice) Run(task registry.Task, state *registry.State) (registry.TaskResult, error) {
	if state.DeviceStates == nil {
		state.DeviceStates = map[string]*registry.DeviceState{}
	}
	if state.DeviceStates[d.id] == nil {
		state.DeviceStates[d.id] = &registry.DeviceState{}
	}
	estimate := d.Estimate(task, *state)
	state.DeviceStates[d.id].BusyUntilNS = estimate.FinishNS
	state.DeviceStates[d.id].TasksCompleted++
	return registry.TaskResult{TaskID: task.ID, DeviceID: d.id, StartNS: estimate.StartNS, FinishNS: estimate.FinishNS}, nil
}
func (d *callbackDevice) fallbackEstimate(task registry.Task, state registry.State) registry.Estimate {
	speed := configNumber(d.config, "speed", 1)
	setup := int64(configNumber(d.config, "setupNs", 0))
	start := state.NowNS
	if ds := state.DeviceStates[d.id]; ds != nil && ds.BusyUntilNS > start {
		start = ds.BusyUntilNS
	}
	duration := setup + int64(math.Ceil(task.ComputeUnits/speed))
	finish := start + duration
	return registry.Estimate{StartNS: start, DurationNS: duration, FinishNS: finish, Score: float64(finish)}
}

func (p *callbackPolicy) ID() string { return p.id }
func (p *callbackPolicy) Choose(task registry.Task, candidates []registry.Device, state registry.State) (registry.Decision, error) {
	ids := make([]string, 0, len(candidates))
	scores := map[string]float64{}
	for _, c := range candidates {
		ids = append(ids, c.ID())
		scores[c.ID()] = c.Estimate(task, state).Score
	}
	taskValue, _ := p.m.toJS(task)
	stateValue, _ := p.m.toJS(state)
	scoresValue, _ := p.m.toJS(scores)
	value, err := p.fn(goja.Undefined(), taskValue, p.m.vm.ToValue(ids), stateValue, scoresValue)
	if err != nil {
		return registry.Decision{}, err
	}
	chosen := value.String()
	if obj := value.ToObject(p.m.vm); obj != nil {
		if v := obj.Get("deviceId"); v != nil && !goja.IsUndefined(v) {
			chosen = v.String()
		}
	}
	return registry.Decision{ChosenDeviceID: chosen, CandidateScores: scores, Reason: "js_policy"}, nil
}

func (m *callbackMetric) ID() string { return m.id }
func (m *callbackMetric) Compute(stream events.Stream) (registry.MetricResult, error) {
	streamValue, _ := m.m.toJS(stream)
	value, err := m.fn(goja.Undefined(), streamValue)
	if err != nil {
		return registry.MetricResult{}, err
	}
	if obj := value.ToObject(m.m.vm); obj != nil {
		if v := obj.Get("value"); v != nil && !goja.IsUndefined(v) {
			unit := m.unit
			if u := obj.Get("unit"); u != nil && !goja.IsUndefined(u) {
				unit = u.String()
			}
			return registry.MetricResult{ID: m.id, Value: v.Export(), Unit: unit}, nil
		}
	}
	return registry.MetricResult{ID: m.id, Value: value.Export(), Unit: m.unit}, nil
}
