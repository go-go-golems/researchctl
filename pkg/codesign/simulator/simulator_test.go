package simulator_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/codesign/builtin"
	"github.com/go-go-golems/researchctl/pkg/codesign/simulator"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

func testInterpreter(t *testing.T) *simulator.Interpreter {
	t.Helper()
	reg, err := builtin.NewRegistry()
	if err != nil {
		t.Fatalf("builtin registry: %v", err)
	}
	return simulator.New(reg, simulator.WithRunID("run-test"))
}

func TestInterpreterRunsTwoDeviceFixture(t *testing.T) {
	run, err := codesignspec.ReadRun(filepath.Join("..", "..", "..", "testdata", "codesign", "valid_two_device", "run.yaml"))
	if err != nil {
		t.Fatalf("read run: %v", err)
	}
	result, err := testInterpreter(t).Run(context.Background(), run)
	if err != nil {
		t.Fatalf("run simulation: %v", err)
	}
	if result.RunID != "run-test" {
		t.Fatalf("run id = %s", result.RunID)
	}
	if len(result.Events) != 502 {
		t.Fatalf("expected 502 events, got %d", len(result.Events))
	}
	if result.Events[0].EventType != "run_started" || result.Events[len(result.Events)-1].EventType != "run_finished" {
		t.Fatalf("bad event boundaries: first=%s last=%s", result.Events[0].EventType, result.Events[len(result.Events)-1].EventType)
	}
	if got := result.Events.OfType("scheduler_decision").Count(); got != 100 {
		t.Fatalf("scheduler decisions = %d", got)
	}
	metrics := map[string]any{}
	for _, metric := range result.Metrics {
		metrics[metric.ID] = metric.Value
	}
	if _, ok := metrics["latency_p95"]; !ok {
		t.Fatalf("missing latency_p95: %#v", result.Metrics)
	}
	tasks, ok := metrics["tasks_by_device"].(map[string]int)
	if !ok {
		t.Fatalf("tasks_by_device has unexpected type/value: %#v", metrics["tasks_by_device"])
	}
	if tasks["accel0"] <= tasks["cpu0"] {
		t.Fatalf("expected accelerator majority, got %#v", tasks)
	}
}

func TestInterpreterNoCandidateDeviceError(t *testing.T) {
	run, err := codesignspec.ReadRun(filepath.Join("..", "..", "..", "testdata", "codesign", "valid_two_device", "run.yaml"))
	if err != nil {
		t.Fatalf("read run: %v", err)
	}
	run.Workload.Stages[0].SupportedDevices = []string{"missing0"}
	_, err = testInterpreter(t).Run(context.Background(), run)
	if err == nil {
		t.Fatalf("expected no candidate error")
	}
}

func TestInterpreterValidationError(t *testing.T) {
	_, err := testInterpreter(t).Run(context.Background(), &codesignspec.RunSpec{})
	if err == nil {
		t.Fatalf("expected validation error")
	}
}
