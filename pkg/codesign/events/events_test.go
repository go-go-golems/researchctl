package events_test

import (
	"reflect"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/codesign/events"
)

func stream() events.Stream {
	return events.Stream{
		{EventType: "request_completed", TsNS: 10, RequestID: "req-0", DeviceID: "cpu0", Metadata: map[string]any{"latencyNs": float64(10)}},
		{EventType: "task_completed", TsNS: 11, TaskID: "req-0.infer", DeviceID: "cpu0", Metadata: map[string]any{"durationNs": float64(10)}},
		{EventType: "request_completed", TsNS: 20, RequestID: "req-1", DeviceID: "accel0", Metadata: map[string]any{"latencyNs": float64(20)}},
		{EventType: "task_completed", TsNS: 21, TaskID: "req-1.infer", DeviceID: "accel0", Metadata: map[string]any{"durationNs": float64(5)}},
		{EventType: "request_completed", TsNS: 30, RequestID: "req-2", DeviceID: "accel0", Metadata: map[string]any{"latencyNs": float64(30)}},
	}
}

func metadataFloat(key string) func(events.Event) float64 {
	return func(e events.Event) float64 {
		v, _ := e.Metadata[key].(float64)
		return v
	}
}

func TestStreamFiltersAndAggregates(t *testing.T) {
	s := stream()
	requests := s.OfType("request_completed")
	if requests.Count() != 3 {
		t.Fatalf("request count = %d", requests.Count())
	}
	if sum := requests.Sum(metadataFloat("latencyNs")); sum != 60 {
		t.Fatalf("sum = %v", sum)
	}
	if mean := requests.Mean(metadataFloat("latencyNs")); mean != 20 {
		t.Fatalf("mean = %v", mean)
	}
	accel := requests.Where(func(e events.Event) bool { return e.DeviceID == "accel0" })
	if accel.Count() != 2 {
		t.Fatalf("accel count = %d", accel.Count())
	}
}

func TestPercentileDeterministic(t *testing.T) {
	var empty events.Stream
	if got := empty.Percentile(metadataFloat("latencyNs"), 95); got != 0 {
		t.Fatalf("empty percentile = %v", got)
	}
	single := events.Stream{{Metadata: map[string]any{"latencyNs": float64(42)}}}
	if got := single.Percentile(metadataFloat("latencyNs"), 95); got != 42 {
		t.Fatalf("single percentile = %v", got)
	}
	requests := stream().OfType("request_completed")
	if got := requests.Percentile(metadataFloat("latencyNs"), 0); got != 10 {
		t.Fatalf("p0 = %v", got)
	}
	if got := requests.Percentile(metadataFloat("latencyNs"), 50); got != 20 {
		t.Fatalf("p50 = %v", got)
	}
	if got := requests.Percentile(metadataFloat("latencyNs"), 95); got != 30 {
		t.Fatalf("p95 = %v", got)
	}
	if got := requests.Percentile(metadataFloat("latencyNs"), 100); got != 30 {
		t.Fatalf("p100 = %v", got)
	}
	even := events.Stream{
		{Metadata: map[string]any{"latencyNs": float64(10)}},
		{Metadata: map[string]any{"latencyNs": float64(20)}},
		{Metadata: map[string]any{"latencyNs": float64(30)}},
		{Metadata: map[string]any{"latencyNs": float64(40)}},
	}
	if got := even.Percentile(metadataFloat("latencyNs"), 50); got != 20 {
		t.Fatalf("nearest-rank p50 for even set = %v", got)
	}
}

func TestGroupBy(t *testing.T) {
	groups := stream().GroupBy(func(e events.Event) string { return e.DeviceID })
	counts := groups.Count()
	wantCounts := map[string]int{"cpu0": 2, "accel0": 3}
	if !reflect.DeepEqual(counts, wantCounts) {
		t.Fatalf("counts = %#v", counts)
	}
	means := stream().OfType("task_completed").GroupBy(func(e events.Event) string { return e.DeviceID }).Mean(metadataFloat("durationNs"))
	wantMeans := map[string]float64{"cpu0": 10, "accel0": 5}
	if !reflect.DeepEqual(means, wantMeans) {
		t.Fatalf("means = %#v", means)
	}
}
