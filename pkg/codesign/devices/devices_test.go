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
