package policies_test

import (
	"testing"

	"github.com/go-go-golems/researchctl/pkg/codesign/devices"
	"github.com/go-go-golems/researchctl/pkg/codesign/policies"
	"github.com/go-go-golems/researchctl/pkg/codesign/registry"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

func testDevices(t *testing.T) []registry.Device {
	t.Helper()
	cpu, err := devices.NewSimpleDevice(codesignspec.DeviceSpec{ID: "cpu0", Type: devices.TypeSimpleDevice, Config: codesignspec.JsonObject{"speed": 1}})
	if err != nil {
		t.Fatal(err)
	}
	accel, err := devices.NewSimpleDevice(codesignspec.DeviceSpec{ID: "accel0", Type: devices.TypeSimpleDevice, Config: codesignspec.JsonObject{"speed": 10, "setupNs": 500}})
	if err != nil {
		t.Fatal(err)
	}
	return []registry.Device{cpu, accel}
}

func TestFirstAvailable(t *testing.T) {
	policy, err := policies.NewFirstAvailable(codesignspec.PolicySpec{ID: "p", Type: policies.TypeFirstAvailable})
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Choose(registry.Task{ID: "task"}, testDevices(t), registry.State{})
	if err != nil {
		t.Fatal(err)
	}
	if decision.ChosenDeviceID != "cpu0" || decision.Reason == "" {
		t.Fatalf("bad decision: %#v", decision)
	}
}

func TestMinFinishTime(t *testing.T) {
	policy, err := policies.NewMinFinishTime(codesignspec.PolicySpec{ID: "p", Type: policies.TypeMinFinishTime})
	if err != nil {
		t.Fatal(err)
	}
	state := registry.State{NowNS: 0, DeviceStates: map[string]*registry.DeviceState{"cpu0": {}, "accel0": {}}}
	decision, err := policy.Choose(registry.Task{ID: "large", ComputeUnits: 10000}, testDevices(t), state)
	if err != nil {
		t.Fatal(err)
	}
	if decision.ChosenDeviceID != "accel0" {
		t.Fatalf("expected accel0 for large task: %#v", decision)
	}
	decision, err = policy.Choose(registry.Task{ID: "small", ComputeUnits: 10}, testDevices(t), state)
	if err != nil {
		t.Fatal(err)
	}
	if decision.ChosenDeviceID != "cpu0" {
		t.Fatalf("expected cpu0 for small task: %#v", decision)
	}
}

func TestRoundRobin(t *testing.T) {
	policy, err := policies.NewRoundRobin(codesignspec.PolicySpec{ID: "p", Type: policies.TypeRoundRobin})
	if err != nil {
		t.Fatal(err)
	}
	devices := testDevices(t)
	first, err := policy.Choose(registry.Task{ID: "a"}, devices, registry.State{})
	if err != nil {
		t.Fatal(err)
	}
	second, err := policy.Choose(registry.Task{ID: "b"}, devices, registry.State{})
	if err != nil {
		t.Fatal(err)
	}
	third, err := policy.Choose(registry.Task{ID: "c"}, devices, registry.State{})
	if err != nil {
		t.Fatal(err)
	}
	if first.ChosenDeviceID != "cpu0" || second.ChosenDeviceID != "accel0" || third.ChosenDeviceID != "cpu0" {
		t.Fatalf("bad round robin: %#v %#v %#v", first, second, third)
	}
}

func TestPreferAccelUnlessSmall(t *testing.T) {
	policy, err := policies.NewPreferAccelUnlessSmall(codesignspec.PolicySpec{ID: "p", Type: policies.TypePreferAccelUnlessSmall, Config: codesignspec.JsonObject{"threshold": 1000}})
	if err != nil {
		t.Fatal(err)
	}
	state := registry.State{NowNS: 0, DeviceStates: map[string]*registry.DeviceState{"cpu0": {}, "accel0": {}}}
	small, err := policy.Choose(registry.Task{ID: "small", ComputeUnits: 10}, testDevices(t), state)
	if err != nil {
		t.Fatal(err)
	}
	large, err := policy.Choose(registry.Task{ID: "large", ComputeUnits: 10000}, testDevices(t), state)
	if err != nil {
		t.Fatal(err)
	}
	if small.ChosenDeviceID != "cpu0" || large.ChosenDeviceID != "accel0" {
		t.Fatalf("bad prefer accel decisions: %#v %#v", small, large)
	}
}

func TestNoCandidatesErrors(t *testing.T) {
	policy, err := policies.NewMinFinishTime(codesignspec.PolicySpec{ID: "p", Type: policies.TypeMinFinishTime})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := policy.Choose(registry.Task{ID: "none"}, nil, registry.State{}); err == nil {
		t.Fatalf("expected no candidates error")
	}
}
