package metrics_test

import (
	"reflect"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/codesign/events"
	"github.com/go-go-golems/researchctl/pkg/codesign/metrics"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

func stream() events.Stream {
	return events.Stream{
		{EventType: "request_completed", DeviceID: "cpu0", Metadata: map[string]any{"latencyNs": int64(10)}},
		{EventType: "task_completed", DeviceID: "cpu0"},
		{EventType: "request_completed", DeviceID: "accel0", Metadata: map[string]any{"latencyNs": int64(20)}},
		{EventType: "task_completed", DeviceID: "accel0"},
		{EventType: "request_completed", DeviceID: "accel0", Metadata: map[string]any{"latencyNs": int64(30)}},
		{EventType: "task_completed", DeviceID: "accel0"},
	}
}

func TestRequestCount(t *testing.T) {
	metric, err := metrics.NewRequestCount(codesignspec.MetricSpec{ID: "request_count", Type: metrics.TypeRequestCount})
	if err != nil {
		t.Fatal(err)
	}
	result, err := metric.Compute(stream())
	if err != nil {
		t.Fatal(err)
	}
	if result.Value != 3 || result.Unit != "requests" {
		t.Fatalf("bad request count: %#v", result)
	}
}

func TestLatencyP95(t *testing.T) {
	metric, err := metrics.NewLatencyP95(codesignspec.MetricSpec{ID: "latency_p95", Type: metrics.TypeLatencyP95})
	if err != nil {
		t.Fatal(err)
	}
	result, err := metric.Compute(stream())
	if err != nil {
		t.Fatal(err)
	}
	if result.Value != float64(30) || result.Unit != "ns" {
		t.Fatalf("bad latency p95: %#v", result)
	}
}

func TestTasksByDevice(t *testing.T) {
	metric, err := metrics.NewTasksByDevice(codesignspec.MetricSpec{ID: "tasks_by_device", Type: metrics.TypeTasksByDevice})
	if err != nil {
		t.Fatal(err)
	}
	result, err := metric.Compute(stream())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"cpu0": 1, "accel0": 2}
	if !reflect.DeepEqual(result.Value, want) || result.Unit != "tasks" {
		t.Fatalf("bad tasks by device: %#v", result)
	}
}
