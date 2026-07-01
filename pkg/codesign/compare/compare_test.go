package compare_test

import (
	"testing"

	"github.com/go-go-golems/researchctl/pkg/codesign/compare"
	"github.com/go-go-golems/researchctl/pkg/codesign/registry"
	"github.com/go-go-golems/researchctl/pkg/codesign/sweeps"
)

func TestCompareMetric(t *testing.T) {
	result := &sweeps.ExecuteResult{SweepID: "S", Cases: []sweeps.RunSummary{
		{CaseID: "case-001", RunID: "r1", Values: map[string]any{"x": 1}, Metrics: []registry.MetricResult{{ID: "latency_p95", Value: float64(100), Unit: "ns"}}},
		{CaseID: "case-002", RunID: "r2", Values: map[string]any{"x": 2}, Metrics: []registry.MetricResult{{ID: "latency_p95", Value: float64(50), Unit: "ns"}}},
	}}
	cmp, err := compare.CompareMetric(result, "latency_p95", "case-001", true)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Rows[1].Improvement != 2 || cmp.Reductions["mean"] != 75 {
		t.Fatalf("unexpected comparison: %#v", cmp)
	}
}
