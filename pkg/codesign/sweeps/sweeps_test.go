package sweeps_test

import (
	"context"
	"testing"
	"time"

	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
	"github.com/go-go-golems/researchctl/pkg/codesign/sweeps"
)

func baseRun() codesignspec.RunSpec {
	return codesignspec.RunSpec{
		SchemaVersion: codesignspec.SupportedSchemaVersion,
		Kind:          codesignspec.KindCodesignRun,
		Name:          "base",
		ExperimentID:  "EXP-SWEEP",
		Backend:       "cpu-sim",
		Topology: codesignspec.TopologySpec{Devices: []codesignspec.DeviceSpec{
			{ID: "cpu0", Type: "simple_device", Config: codesignspec.JsonObject{"speed": float64(1)}},
			{ID: "accel0", Type: "simple_device", Config: codesignspec.JsonObject{"speed": float64(10), "setupNs": float64(500)}},
		}},
		Workload: codesignspec.WorkloadSpec{Type: "fixed", Count: 3, InterarrivalNS: 10, Stages: []codesignspec.StageSpec{{ID: "infer", ComputeUnits: 100, SupportedDevices: []string{"cpu0", "accel0"}}}},
		Policy:   codesignspec.PolicySpec{ID: "min_finish_time", Type: "min_finish_time"},
		Metrics:  []codesignspec.MetricSpec{{ID: "request_count", Type: "request_count"}},
	}
}

func TestExpandSweepCartesianProduct(t *testing.T) {
	sweep := &sweeps.SweepSpec{SchemaVersion: 1, Kind: sweeps.KindCodesignSweep, Name: "s", SweepID: "SWEEP", Base: baseRun(), Axes: []sweeps.AxisSpec{
		{Name: "count", Path: "workload.count", Values: []any{float64(2), float64(4)}},
		{Name: "speed", Path: "topology.devices.accel0.config.speed", Values: []any{float64(5), float64(10)}},
	}}
	cases, err := sweeps.Expand(sweep)
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 4 {
		t.Fatalf("expected 4 cases, got %d", len(cases))
	}
	if cases[0].Run.Workload.Count != 2 || cases[3].Run.Topology.Devices[1].Config["speed"] != float64(10) {
		t.Fatalf("unexpected cases: %#v", cases)
	}
}

func TestExecuteSweep(t *testing.T) {
	sweep := &sweeps.SweepSpec{SchemaVersion: 1, Kind: sweeps.KindCodesignSweep, Name: "s", SweepID: "SWEEP", Base: baseRun(), Axes: []sweeps.AxisSpec{{Name: "count", Path: "workload.count", Values: []any{float64(2), float64(4)}}}}
	result, err := sweeps.Execute(context.Background(), sweep, sweeps.ExecuteOptions{OutDir: t.TempDir(), StartedAt: time.Unix(100, 0).UTC()})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Cases) != 2 {
		t.Fatalf("expected 2 summaries, got %d", len(result.Cases))
	}
	if result.Cases[0].Manifest.ParentSweepID != "SWEEP" || result.Cases[0].Manifest.SweptValues["count"] == nil {
		t.Fatalf("missing sweep provenance: %#v", result.Cases[0].Manifest)
	}
}
