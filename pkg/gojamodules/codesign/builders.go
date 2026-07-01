package codesign

import (
	"encoding/json"
	"fmt"

	"github.com/dop251/goja"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

func (m *moduleRuntime) runSpec(name string) *goja.Object {
	run := &codesignspec.RunSpec{
		SchemaVersion: codesignspec.SupportedSchemaVersion,
		Kind:          codesignspec.KindCodesignRun,
		Name:          name,
		Workload:      codesignspec.WorkloadSpec{Type: "fixed", Count: 1, InterarrivalNS: 0},
		Policy:        codesignspec.PolicySpec{ID: "first_available", Type: "first_available"},
	}
	return m.runSpecBuilder(run)
}

func (m *moduleRuntime) runSpecBuilder(run *codesignspec.RunSpec) *goja.Object {
	obj := m.vm.NewObject()
	set := func(name string, fn any) { m.mustSet(obj, name, fn) }
	set("experiment", func(id string) *goja.Object { run.ExperimentID = id; return obj })
	set("backend", func(name string) *goja.Object { run.Backend = name; return obj })
	set("tag", func(...string) *goja.Object { return obj })
	set("meta", func(string, goja.Value) *goja.Object { return obj })
	set("policy", func(kind string, args ...goja.Value) (*goja.Object, error) {
		config, err := m.optionalConfig(args, 0)
		if err != nil {
			return nil, err
		}
		run.Policy = codesignspec.PolicySpec{ID: kind, Type: kind, Config: config}
		return obj, nil
	})
	set("topology", func(cb goja.Value) (*goja.Object, error) {
		b := m.topologyBuilder()
		if err := m.applyBuilderCallback(b.obj, cb); err != nil {
			return nil, err
		}
		run.Topology = codesignspec.TopologySpec{Devices: append([]codesignspec.DeviceSpec(nil), b.devices...)}
		return obj, nil
	})
	set("workload", func(cb goja.Value) (*goja.Object, error) {
		b := m.workloadBuilder()
		if err := m.applyBuilderCallback(b.obj, cb); err != nil {
			return nil, err
		}
		run.Workload = b.workload
		return obj, nil
	})
	set("metrics", func(cb goja.Value) (*goja.Object, error) {
		b := m.metricsBuilder()
		if err := m.applyBuilderCallback(b.obj, cb); err != nil {
			return nil, err
		}
		run.Metrics = append([]codesignspec.MetricSpec(nil), b.metrics...)
		return obj, nil
	})
	set("use", func(fragment goja.Value) (*goja.Object, error) {
		if err := m.applyBuilderCallback(obj, fragment); err != nil {
			return nil, err
		}
		return obj, nil
	})
	set("validate", func() (any, error) { return m.toJSExport(codesignspec.ValidateRun(run)) })
	set("toSpec", func() (any, error) { return m.toJSExport(run) })
	set("run", func(args ...goja.Value) (any, error) {
		return m.run(m.vm.ToValue(run), args...)
	})
	return obj
}

type topologyBuilderState struct {
	obj     *goja.Object
	devices []codesignspec.DeviceSpec
}

func (m *moduleRuntime) topologyBuilder() *topologyBuilderState {
	state := &topologyBuilderState{obj: m.vm.NewObject()}
	set := func(name string, fn any) { m.mustSet(state.obj, name, fn) }
	set("device", func(id string, kind string, args ...goja.Value) (*goja.Object, error) {
		config, err := m.optionalConfig(args, 0)
		if err != nil {
			return nil, err
		}
		state.devices = append(state.devices, codesignspec.DeviceSpec{ID: id, Type: kind, Config: config})
		return state.obj, nil
	})
	set("cpu", func(id string, args ...goja.Value) (*goja.Object, error) {
		config, err := m.optionalConfig(args, 0)
		if err != nil {
			return nil, err
		}
		if config == nil {
			config = codesignspec.JsonObject{}
		}
		if _, ok := config["speed"]; !ok {
			config["speed"] = 1
		}
		if _, ok := config["lanes"]; !ok {
			config["lanes"] = 1
		}
		state.devices = append(state.devices, codesignspec.DeviceSpec{ID: id, Type: "simple_device", Config: config})
		return state.obj, nil
	})
	set("accelerator", func(id string, args ...goja.Value) (*goja.Object, error) {
		config, err := m.optionalConfig(args, 0)
		if err != nil {
			return nil, err
		}
		if config == nil {
			config = codesignspec.JsonObject{}
		}
		if _, ok := config["speed"]; !ok {
			config["speed"] = 10
		}
		if _, ok := config["setupNs"]; !ok {
			config["setupNs"] = 0
		}
		if _, ok := config["lanes"]; !ok {
			config["lanes"] = 1
		}
		state.devices = append(state.devices, codesignspec.DeviceSpec{ID: id, Type: "simple_device", Config: config})
		return state.obj, nil
	})
	set("bandwidthDevice", func(id string, configValue goja.Value) (*goja.Object, error) {
		config, err := m.valueToConfig(configValue)
		if err != nil {
			return nil, err
		}
		state.devices = append(state.devices, codesignspec.DeviceSpec{ID: id, Type: "bandwidth_device", Config: config})
		return state.obj, nil
	})
	set("use", func(fragment goja.Value) (*goja.Object, error) {
		if err := m.applyBuilderCallback(state.obj, fragment); err != nil {
			return nil, err
		}
		return state.obj, nil
	})
	return state
}

type workloadBuilderState struct {
	obj      *goja.Object
	workload codesignspec.WorkloadSpec
}

func (m *moduleRuntime) workloadBuilder() *workloadBuilderState {
	state := &workloadBuilderState{obj: m.vm.NewObject(), workload: codesignspec.WorkloadSpec{Type: "fixed", Count: 1, InterarrivalNS: 0}}
	set := func(name string, fn any) { m.mustSet(state.obj, name, fn) }
	set("fixed", func(configValue goja.Value) (*goja.Object, error) {
		var config struct {
			Count          int   `json:"count"`
			InterarrivalNS int64 `json:"interarrivalNs"`
		}
		if err := m.decodeOptions(configValue, &config); err != nil {
			return nil, err
		}
		state.workload.Type = "fixed"
		state.workload.Count = config.Count
		state.workload.InterarrivalNS = config.InterarrivalNS
		return state.obj, nil
	})
	set("stage", func(id string, configValue goja.Value) (*goja.Object, error) {
		var stage codesignspec.StageSpec
		if err := m.decodeOptions(configValue, &stage); err != nil {
			return nil, err
		}
		stage.ID = id
		state.workload.Stages = append(state.workload.Stages, stage)
		return state.obj, nil
	})
	for _, unsupported := range []string{"poisson", "bursty", "trace", "openLoop", "closedLoop", "type"} {
		name := unsupported
		set(name, func(goja.Value) (*goja.Object, error) {
			return nil, fmt.Errorf("workload.%s is not implemented in Phase 1", name)
		})
	}
	set("use", func(fragment goja.Value) (*goja.Object, error) {
		if err := m.applyBuilderCallback(state.obj, fragment); err != nil {
			return nil, err
		}
		return state.obj, nil
	})
	return state
}

type metricsBuilderState struct {
	obj     *goja.Object
	metrics []codesignspec.MetricSpec
}

func (m *moduleRuntime) metricsBuilder() *metricsBuilderState {
	state := &metricsBuilderState{obj: m.vm.NewObject()}
	set := func(name string, fn any) { m.mustSet(state.obj, name, fn) }
	set("metric", func(id string, args ...goja.Value) (*goja.Object, error) {
		kind := id
		if len(args) > 0 && !goja.IsUndefined(args[0]) && !goja.IsNull(args[0]) {
			kind = args[0].String()
		}
		config, err := m.optionalConfig(args, 1)
		if err != nil {
			return nil, err
		}
		state.metrics = append(state.metrics, codesignspec.MetricSpec{ID: id, Type: kind, Config: config})
		return state.obj, nil
	})
	set("latencyP95", func(args ...goja.Value) *goja.Object {
		id := "latency_p95"
		if len(args) > 0 && !goja.IsUndefined(args[0]) && !goja.IsNull(args[0]) {
			id = args[0].String()
		}
		state.metrics = append(state.metrics, codesignspec.MetricSpec{ID: id, Type: "latency_p95"})
		return state.obj
	})
	set("requestCount", func(args ...goja.Value) *goja.Object {
		id := "request_count"
		if len(args) > 0 && !goja.IsUndefined(args[0]) && !goja.IsNull(args[0]) {
			id = args[0].String()
		}
		state.metrics = append(state.metrics, codesignspec.MetricSpec{ID: id, Type: "request_count"})
		return state.obj
	})
	set("tasksByDevice", func(args ...goja.Value) *goja.Object {
		id := "tasks_by_device"
		if len(args) > 0 && !goja.IsUndefined(args[0]) && !goja.IsNull(args[0]) {
			id = args[0].String()
		}
		state.metrics = append(state.metrics, codesignspec.MetricSpec{ID: id, Type: "tasks_by_device"})
		return state.obj
	})
	set("use", func(fragment goja.Value) (*goja.Object, error) {
		if err := m.applyBuilderCallback(state.obj, fragment); err != nil {
			return nil, err
		}
		return state.obj, nil
	})
	return state
}

func (m *moduleRuntime) applyBuilderCallback(builder *goja.Object, cb goja.Value) error {
	if goja.IsUndefined(cb) || goja.IsNull(cb) {
		return nil
	}
	fn, ok := goja.AssertFunction(cb)
	if !ok {
		return fmt.Errorf("builder callback must be a function")
	}
	_, err := fn(goja.Undefined(), builder)
	return err
}

func (m *moduleRuntime) optionalConfig(args []goja.Value, idx int) (codesignspec.JsonObject, error) {
	if len(args) <= idx || goja.IsUndefined(args[idx]) || goja.IsNull(args[idx]) {
		return nil, nil
	}
	return m.valueToConfig(args[idx])
}

func (m *moduleRuntime) valueToConfig(v goja.Value) (codesignspec.JsonObject, error) {
	payload, err := m.stringify(v)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(payload), &out); err != nil {
		return nil, err
	}
	return codesignspec.JsonObject(out), nil
}
