package codesign

import (
	"encoding/json"
	"fmt"

	"github.com/dop251/goja"
	"github.com/go-go-golems/researchctl/pkg/codesign/devicefamilies"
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
	set("policyCallback", func(id string, callback goja.Value) (*goja.Object, error) {
		if _, ok := goja.AssertFunction(callback); !ok {
			return nil, fmt.Errorf("policy callback must be a function")
		}
		m.callbackPolicies[id] = callback
		run.Policy = codesignspec.PolicySpec{ID: id, Type: callbackPolicyType, Config: codesignspec.JsonObject{"callbackId": id}}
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
	set("jsDevice", func(id string, callback goja.Value, args ...goja.Value) (*goja.Object, error) {
		if _, ok := goja.AssertFunction(callback); !ok {
			return nil, fmt.Errorf("device callback must be a function")
		}
		config, err := m.optionalConfig(args, 0)
		if err != nil {
			return nil, err
		}
		if config == nil {
			config = codesignspec.JsonObject{}
		}
		config["callbackId"] = id
		m.callbackDevices[id] = callback
		state.devices = append(state.devices, codesignspec.DeviceSpec{ID: id, Type: callbackDeviceType, Config: config})
		return state.obj, nil
	})
	set("cpu", func(id string, args ...goja.Value) (*goja.Object, error) {
		config, err := m.optionalConfig(args, 0)
		if err != nil {
			return nil, err
		}
		state.devices = append(state.devices, devicefamilies.CPU(id, config))
		return state.obj, nil
	})
	set("accelerator", func(id string, args ...goja.Value) (*goja.Object, error) {
		config, err := m.optionalConfig(args, 0)
		if err != nil {
			return nil, err
		}
		state.devices = append(state.devices, devicefamilies.GPU(id, config))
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
	set("gpu", func(id string, args ...goja.Value) (*goja.Object, error) {
		config, err := m.optionalConfig(args, 0)
		if err != nil {
			return nil, err
		}
		state.devices = append(state.devices, devicefamilies.GPU(id, config))
		return state.obj, nil
	})
	set("appleMSeries", func(id string, args ...goja.Value) (*goja.Object, error) {
		config, err := m.optionalConfig(args, 0)
		if err != nil {
			return nil, err
		}
		state.devices = append(state.devices, devicefamilies.AppleMSeries(id, config))
		return state.obj, nil
	})
	set("nvidiaBlackwell", func(id string, args ...goja.Value) (*goja.Object, error) {
		config, err := m.optionalConfig(args, 0)
		if err != nil {
			return nil, err
		}
		state.devices = append(state.devices, devicefamilies.NvidiaBlackwell(id, config))
		return state.obj, nil
	})
	set("disaggregatedMemory", func(id string, args ...goja.Value) (*goja.Object, error) {
		config, err := m.optionalConfig(args, 0)
		if err != nil {
			return nil, err
		}
		state.devices = append(state.devices, devicefamilies.DisaggregatedMemory(id, config))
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
		state.workload.Config = nil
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
	set("poisson", func(configValue goja.Value) (*goja.Object, error) {
		config, err := m.valueToConfig(configValue)
		if err != nil {
			return nil, err
		}
		state.workload.Type = "poisson"
		state.workload.Count = int(configNumber(config, "count", 0))
		state.workload.InterarrivalNS = int64(configNumber(config, "meanInterarrivalNs", 0))
		state.workload.Config = config
		return state.obj, nil
	})
	set("bursty", func(configValue goja.Value) (*goja.Object, error) {
		config, err := m.valueToConfig(configValue)
		if err != nil {
			return nil, err
		}
		state.workload.Type = "bursty"
		state.workload.Count = int(configNumber(config, "bursts", 1) * configNumber(config, "burstSize", 1))
		state.workload.Config = config
		return state.obj, nil
	})
	set("trace", func(configValue goja.Value) (*goja.Object, error) {
		config, err := m.valueToConfig(configValue)
		if err != nil {
			return nil, err
		}
		state.workload.Type = "trace"
		state.workload.Config = config
		return state.obj, nil
	})
	set("openLoop", func(configValue goja.Value) (*goja.Object, error) {
		config, err := m.valueToConfig(configValue)
		if err != nil {
			return nil, err
		}
		state.workload.Type = "open_loop"
		state.workload.Count = int(configNumber(config, "count", 0))
		state.workload.InterarrivalNS = int64(configNumber(config, "interarrivalNs", 0))
		state.workload.Config = config
		return state.obj, nil
	})
	set("closedLoop", func(configValue goja.Value) (*goja.Object, error) {
		config, err := m.valueToConfig(configValue)
		if err != nil {
			return nil, err
		}
		state.workload.Type = "closed_loop"
		state.workload.Config = config
		// Clear the builder's default Count (1) so NewClosedLoop derives the
		// request count from clients * requestsPerClient (or an explicit
		// "requests" config key) instead of emitting a single request.
		state.workload.Count = 0
		return state.obj, nil
	})
	set("type", func(kind string, configValue goja.Value) (*goja.Object, error) {
		config, err := m.valueToConfig(configValue)
		if err != nil {
			return nil, err
		}
		state.workload.Type = kind
		state.workload.Config = config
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
	set("callback", func(id string, callback goja.Value, args ...goja.Value) (*goja.Object, error) {
		if _, ok := goja.AssertFunction(callback); !ok {
			return nil, fmt.Errorf("metric callback must be a function")
		}
		config, err := m.optionalConfig(args, 0)
		if err != nil {
			return nil, err
		}
		if config == nil {
			config = codesignspec.JsonObject{}
		}
		config["callbackId"] = id
		m.callbackMetrics[id] = callback
		state.metrics = append(state.metrics, codesignspec.MetricSpec{ID: id, Type: callbackMetricType, Config: config})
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
	set("taskTimeByDevice", func(args ...goja.Value) *goja.Object {
		id := "task_time_by_device"
		if len(args) > 0 && !goja.IsUndefined(args[0]) && !goja.IsNull(args[0]) {
			id = args[0].String()
		}
		state.metrics = append(state.metrics, codesignspec.MetricSpec{ID: id, Type: "task_time_by_device"})
		return state.obj
	})
	set("deviceUtilization", func(args ...goja.Value) *goja.Object {
		id := "device_utilization"
		if len(args) > 0 && !goja.IsUndefined(args[0]) && !goja.IsNull(args[0]) {
			id = args[0].String()
		}
		state.metrics = append(state.metrics, codesignspec.MetricSpec{ID: id, Type: "device_utilization"})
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

func configNumber(config codesignspec.JsonObject, key string, fallback float64) float64 {
	if config == nil {
		return fallback
	}
	v, ok := config[key]
	if !ok || v == nil {
		return fallback
	}
	switch n := v.(type) {
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case float64:
		return n
	case float32:
		return float64(n)
	case uint64:
		return float64(n)
	case uint:
		return float64(n)
	default:
		return fallback
	}
}
