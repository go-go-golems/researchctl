package metrics_test

import (
	"testing"

	"github.com/go-go-golems/researchctl/pkg/codesign/events"
	"github.com/go-go-golems/researchctl/pkg/codesign/metrics"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

func TestDeviceDerivedMetrics(t *testing.T) {
	stream := events.Stream{
		{EventType: "task_completed", TsNS: 10, DeviceID: "cpu0", Metadata: map[string]any{"durationNs": float64(10)}},
		{EventType: "task_completed", TsNS: 20, DeviceID: "gpu0", Metadata: map[string]any{"durationNs": float64(5)}},
	}
	timeMetric, err := metrics.NewTaskTimeByDevice(codesignspec.MetricSpec{ID: "time", Type: metrics.TypeTaskTimeByDevice})
	if err != nil {
		t.Fatal(err)
	}
	timeResult, err := timeMetric.Compute(stream)
	if err != nil {
		t.Fatal(err)
	}
	if timeResult.Unit != "ns" {
		t.Fatalf("bad time metric: %#v", timeResult)
	}
	utilMetric, err := metrics.NewDeviceUtilization(codesignspec.MetricSpec{ID: "util", Type: metrics.TypeDeviceUtilization})
	if err != nil {
		t.Fatal(err)
	}
	utilResult, err := utilMetric.Compute(stream)
	if err != nil {
		t.Fatal(err)
	}
	if utilResult.Unit != "ratio" {
		t.Fatalf("bad utilization: %#v", utilResult)
	}
}
