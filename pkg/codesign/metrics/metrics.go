package metrics

import (
	"fmt"

	"github.com/go-go-golems/researchctl/pkg/codesign/events"
	"github.com/go-go-golems/researchctl/pkg/codesign/registry"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

const (
	TypeRequestCount      = "request_count"
	TypeLatencyP95        = "latency_p95"
	TypeTasksByDevice     = "tasks_by_device"
	TypeTaskTimeByDevice  = "task_time_by_device"
	TypeDeviceUtilization = "device_utilization"
)

func RegisterDefaults(r *registry.Registry) error {
	registrations := []struct {
		kind string
		f    registry.MetricFactory
	}{
		{TypeRequestCount, NewRequestCount},
		{TypeLatencyP95, NewLatencyP95},
		{TypeTasksByDevice, NewTasksByDevice},
		{TypeTaskTimeByDevice, NewTaskTimeByDevice},
		{TypeDeviceUtilization, NewDeviceUtilization},
	}
	for _, reg := range registrations {
		if err := r.RegisterMetric(reg.kind, reg.f); err != nil {
			return err
		}
	}
	return nil
}

type requestCount struct{ id string }

func NewRequestCount(spec codesignspec.MetricSpec) (registry.Metric, error) {
	return &requestCount{id: metricID(spec)}, nil
}
func (m *requestCount) ID() string { return m.id }
func (m *requestCount) Compute(stream events.Stream) (registry.MetricResult, error) {
	return registry.MetricResult{ID: m.id, Value: stream.OfType("request_completed").Count(), Unit: "requests"}, nil
}

type latencyP95 struct{ id string }

func NewLatencyP95(spec codesignspec.MetricSpec) (registry.Metric, error) {
	return &latencyP95{id: metricID(spec)}, nil
}
func (m *latencyP95) ID() string { return m.id }
func (m *latencyP95) Compute(stream events.Stream) (registry.MetricResult, error) {
	value := stream.OfType("request_completed").Percentile(func(e events.Event) float64 { return metadataNumber(e.Metadata, "latencyNs") }, 95)
	return registry.MetricResult{ID: m.id, Value: value, Unit: "ns"}, nil
}

type tasksByDevice struct{ id string }

func NewTasksByDevice(spec codesignspec.MetricSpec) (registry.Metric, error) {
	return &tasksByDevice{id: metricID(spec)}, nil
}
func (m *tasksByDevice) ID() string { return m.id }
func (m *tasksByDevice) Compute(stream events.Stream) (registry.MetricResult, error) {
	counts := stream.OfType("task_completed").GroupBy(func(e events.Event) string {
		if e.DeviceID == "" {
			return "unknown"
		}
		return e.DeviceID
	}).Count()
	return registry.MetricResult{ID: m.id, Value: counts, Unit: "tasks"}, nil
}

type taskTimeByDevice struct{ id string }

func NewTaskTimeByDevice(spec codesignspec.MetricSpec) (registry.Metric, error) {
	return &taskTimeByDevice{id: metricID(spec)}, nil
}
func (m *taskTimeByDevice) ID() string { return m.id }
func (m *taskTimeByDevice) Compute(stream events.Stream) (registry.MetricResult, error) {
	values := map[string]float64{}
	for _, event := range stream.OfType("task_completed") {
		deviceID := event.DeviceID
		if deviceID == "" {
			deviceID = "unknown"
		}
		values[deviceID] += metadataNumber(event.Metadata, "durationNs")
	}
	return registry.MetricResult{ID: m.id, Value: values, Unit: "ns"}, nil
}

type deviceUtilization struct{ id string }

func NewDeviceUtilization(spec codesignspec.MetricSpec) (registry.Metric, error) {
	return &deviceUtilization{id: metricID(spec)}, nil
}
func (m *deviceUtilization) ID() string { return m.id }
func (m *deviceUtilization) Compute(stream events.Stream) (registry.MetricResult, error) {
	busy := map[string]float64{}
	finish := 0.0
	for _, event := range stream.OfType("task_completed") {
		deviceID := event.DeviceID
		if deviceID == "" {
			deviceID = "unknown"
		}
		busy[deviceID] += metadataNumber(event.Metadata, "durationNs")
		if float64(event.TsNS) > finish {
			finish = float64(event.TsNS)
		}
	}
	util := map[string]float64{}
	if finish > 0 {
		for deviceID, value := range busy {
			util[deviceID] = value / finish
		}
	}
	return registry.MetricResult{ID: m.id, Value: util, Unit: "ratio"}, nil
}

func metricID(spec codesignspec.MetricSpec) string {
	if spec.ID != "" {
		return spec.ID
	}
	return spec.Type
}

func metadataNumber(metadata map[string]any, key string) float64 {
	if metadata == nil {
		return 0
	}
	v, ok := metadata[key]
	if !ok || v == nil {
		return 0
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
		_ = fmt.Sprintf("%v", v)
		return 0
	}
}
