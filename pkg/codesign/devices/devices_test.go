package devices_test

import (
	"testing"

	"github.com/go-go-golems/researchctl/pkg/codesign/devices"
	"github.com/go-go-golems/researchctl/pkg/codesign/registry"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

func TestSimpleDeviceEstimateDoesNotMutateAndRunMutatesSelectedDevice(t *testing.T) {
	device, err := devices.NewSimpleDevice(codesignspec.DeviceSpec{ID: "cpu0", Type: devices.TypeSimpleDevice, Config: codesignspec.JsonObject{"speed": 2, "setupNs": 5}})
	if err != nil {
		t.Fatal(err)
	}
	state := registry.State{NowNS: 10, DeviceStates: map[string]*registry.DeviceState{"cpu0": {BusyUntilNS: 20}, "gpu0": {BusyUntilNS: 99}}}
	task := registry.Task{ID: "task", ComputeUnits: 10, SupportedDevices: []string{"cpu0"}}
	est := device.Estimate(task, state)
	if est.StartNS != 20 || est.DurationNS != 10 || est.FinishNS != 30 {
		t.Fatalf("bad estimate: %#v", est)
	}
	if state.DeviceStates["cpu0"].BusyUntilNS != 20 || state.DeviceStates["cpu0"].TasksCompleted != 0 {
		t.Fatalf("estimate mutated state: %#v", state.DeviceStates["cpu0"])
	}
	res, err := device.Run(task, &state)
	if err != nil {
		t.Fatal(err)
	}
	if res.StartNS != 20 || res.FinishNS != 30 || res.DeviceID != "cpu0" {
		t.Fatalf("bad run result: %#v", res)
	}
	if state.DeviceStates["cpu0"].BusyUntilNS != 30 || state.DeviceStates["cpu0"].TasksCompleted != 1 {
		t.Fatalf("run did not mutate selected state: %#v", state.DeviceStates["cpu0"])
	}
	if state.DeviceStates["gpu0"].BusyUntilNS != 99 {
		t.Fatalf("run mutated unselected device")
	}
}

func TestBandwidthDeviceIncludesTransferCost(t *testing.T) {
	device, err := devices.NewBandwidthDevice(codesignspec.DeviceSpec{ID: "gpu0", Type: devices.TypeBandwidthDevice, Config: codesignspec.JsonObject{"speed": 10, "bandwidthBytesPerNs": 2, "setupNs": 3}})
	if err != nil {
		t.Fatal(err)
	}
	state := registry.State{NowNS: 0, DeviceStates: map[string]*registry.DeviceState{"gpu0": {}}}
	task := registry.Task{ID: "task", ComputeUnits: 100, BytesIn: 20, BytesOut: 10}
	est := device.Estimate(task, state)
	// setup 3 + transfer ceil(30/2)=15 + compute ceil(100/10)=10
	if est.DurationNS != 28 || est.FinishNS != 28 {
		t.Fatalf("bad bandwidth estimate: %#v", est)
	}
}

func TestCanRunSupportedDevices(t *testing.T) {
	device, err := devices.NewSimpleDevice(codesignspec.DeviceSpec{ID: "cpu0", Type: devices.TypeSimpleDevice, Config: codesignspec.JsonObject{"speed": 1}})
	if err != nil {
		t.Fatal(err)
	}
	if !device.CanRun(registry.Task{}) {
		t.Fatalf("device should run unconstrained task")
	}
	if !device.CanRun(registry.Task{SupportedDevices: []string{"cpu0"}}) {
		t.Fatalf("device should run explicitly supported task")
	}
	if device.CanRun(registry.Task{SupportedDevices: []string{"gpu0"}}) {
		t.Fatalf("device should not run unsupported task")
	}
}

func TestSimpleDeviceLanesRunInParallel(t *testing.T) {
	// Regression test for the RESEARCHCTL-018 review finding: a simple_device
	// configured with lanes > 1 must run overlapping requests in parallel
	// rather than serializing them on a single BusyUntilNS value.
	device, err := devices.NewSimpleDevice(codesignspec.DeviceSpec{ID: "cpu0", Type: devices.TypeSimpleDevice, Config: codesignspec.JsonObject{"speed": 1, "lanes": 2}})
	if err != nil {
		t.Fatal(err)
	}
	state := registry.State{NowNS: 0, DeviceStates: map[string]*registry.DeviceState{"cpu0": {}}}
	task := registry.Task{ID: "task", ComputeUnits: 10, SupportedDevices: []string{"cpu0"}}
	// First request occupies lane 0 from 0 to 10.
	res1, err := device.Run(task, &state)
	if err != nil {
		t.Fatal(err)
	}
	if res1.StartNS != 0 || res1.FinishNS != 10 {
		t.Fatalf("bad first run: %#v", res1)
	}
	// Second request at the same time must run on lane 1 in parallel (start 0,
	// finish 10), not wait until the first lane is free (which would be start 10).
	res2, err := device.Run(task, &state)
	if err != nil {
		t.Fatal(err)
	}
	if res2.StartNS != 0 || res2.FinishNS != 10 {
		t.Fatalf("multi-lane device serialized overlapping requests: %#v", res2)
	}
	// A third request must wait until a lane frees (start 10, finish 20).
	res3, err := device.Run(task, &state)
	if err != nil {
		t.Fatal(err)
	}
	if res3.StartNS != 10 || res3.FinishNS != 20 {
		t.Fatalf("third request did not wait for a free lane: %#v", res3)
	}
	if state.DeviceStates["cpu0"].TasksCompleted != 3 {
		t.Fatalf("expected 3 completed tasks, got %d", state.DeviceStates["cpu0"].TasksCompleted)
	}
}
