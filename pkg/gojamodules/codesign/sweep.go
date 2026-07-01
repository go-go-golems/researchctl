package codesign

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/dop251/goja"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
	"github.com/go-go-golems/researchctl/pkg/codesign/sweeps"
)

type sweepBuilderState struct {
	obj   *goja.Object
	sweep sweeps.SweepSpec
}

func (m *moduleRuntime) sweepSpec(name string) *goja.Object {
	state := &sweepBuilderState{sweep: sweeps.SweepSpec{SchemaVersion: codesignspec.SupportedSchemaVersion, Kind: sweeps.KindCodesignSweep, Name: name, SweepID: name}}
	obj := m.vm.NewObject()
	state.obj = obj
	set := func(key string, value any) { m.mustSet(obj, key, value) }
	set("id", func(id string) *goja.Object { state.sweep.SweepID = id; return obj })
	set("base", func(input goja.Value) (*goja.Object, error) {
		run, err := m.valueToRunSpec(input)
		if err != nil {
			return nil, err
		}
		state.sweep.Base = *run
		return obj, nil
	})
	set("axis", func(name, path string, values []any) *goja.Object {
		state.sweep.Axes = append(state.sweep.Axes, sweeps.AxisSpec{Name: name, Path: path, Values: values})
		return obj
	})
	set("use", func(callback goja.Value) (*goja.Object, error) {
		if err := m.applyBuilderCallback(obj, callback); err != nil {
			return nil, err
		}
		return obj, nil
	})
	set("toSpec", func() sweeps.SweepSpec { return state.sweep })
	set("expand", func() (any, error) { return m.expandSweep(m.vm.ToValue(state.sweep)) })
	set("run", func(options goja.Value) (any, error) { return m.runSweep(m.vm.ToValue(state.sweep), options) })
	return obj
}

func (m *moduleRuntime) expandSweep(input goja.Value) (any, error) {
	sweep, err := m.valueToSweepSpec(input)
	if err != nil {
		return nil, err
	}
	cases, err := sweeps.Expand(sweep)
	if err != nil {
		return nil, err
	}
	return m.toJS(cases)
}

func (m *moduleRuntime) runSweep(input, optionsValue goja.Value) (any, error) {
	sweep, err := m.valueToSweepSpec(input)
	if err != nil {
		return nil, err
	}
	var opts struct {
		Out    string `json:"out"`
		Events bool   `json:"events"`
	}
	if err := m.decodeOptions(optionsValue, &opts); err != nil {
		return nil, err
	}
	result, err := sweeps.Execute(context.Background(), sweep, sweeps.ExecuteOptions{OutDir: opts.Out, WriteEvents: opts.Events})
	if err != nil {
		return nil, err
	}
	return m.toJS(result)
}

func (m *moduleRuntime) valueToSweepSpec(v goja.Value) (*sweeps.SweepSpec, error) {
	if v == nil || goja.IsUndefined(v) || goja.IsNull(v) {
		return nil, fmt.Errorf("sweep spec is required")
	}
	if obj := v.ToObject(m.vm); obj != nil {
		if toSpec := obj.Get("toSpec"); toSpec != nil && !goja.IsUndefined(toSpec) {
			if fn, ok := goja.AssertFunction(toSpec); ok {
				out, err := fn(obj)
				if err != nil {
					return nil, err
				}
				v = out
			}
		}
	}
	payload, err := m.stringify(v)
	if err != nil {
		return nil, err
	}
	var sweep sweeps.SweepSpec
	if err := json.Unmarshal([]byte(payload), &sweep); err != nil {
		return nil, err
	}
	return &sweep, nil
}
