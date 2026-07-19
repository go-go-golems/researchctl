package devices

import (
	"fmt"
	"math"

	"github.com/go-go-golems/researchctl/pkg/codesign/registry"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

const (
	TypeSimpleDevice    = "simple_device"
	TypeBandwidthDevice = "bandwidth_device"
)

func RegisterDefaults(r *registry.Registry) error {
	if err := r.RegisterDevice(TypeSimpleDevice, NewSimpleDevice); err != nil {
		return err
	}
	return r.RegisterDevice(TypeBandwidthDevice, NewBandwidthDevice)
}

type simpleDevice struct {
	id      string
	kind    string
	speed   float64
	setupNS int64
	lanes   int
}

func NewSimpleDevice(spec codesignspec.DeviceSpec) (registry.Device, error) {
	speed := number(spec.Config, "speed", 1)
	if speed <= 0 {
		return nil, fmt.Errorf("simple_device %s speed must be positive", spec.ID)
	}
	lanes := int(number(spec.Config, "lanes", 1))
	if lanes <= 0 {
		lanes = 1
	}
	return &simpleDevice{id: spec.ID, kind: spec.Type, speed: speed, setupNS: int64(number(spec.Config, "setupNs", 0)), lanes: lanes}, nil
}

func (d *simpleDevice) ID() string   { return d.id }
func (d *simpleDevice) Type() string { return d.kind }
func (d *simpleDevice) CanRun(task registry.Task) bool {
	if len(task.SupportedDevices) == 0 {
		return true
	}
	for _, id := range task.SupportedDevices {
		if id == d.id {
			return true
		}
	}
	return false
}
func (d *simpleDevice) Estimate(task registry.Task, state registry.State) registry.Estimate {
	ds := state.DeviceStates[d.id]
	start := state.NowNS
	if d.lanes > 1 {
		// Multi-lane device: pick the earliest-available lane.
		if ds != nil && len(ds.LanesBusyUntil) >= d.lanes {
			start = ds.LanesBusyUntil[0]
			for _, busy := range ds.LanesBusyUntil[:d.lanes] {
				if busy < start {
					start = busy
				}
			}
			if start < state.NowNS {
				start = state.NowNS
			}
		}
	} else if ds != nil && ds.BusyUntilNS > start {
		start = ds.BusyUntilNS
	}
	duration := d.setupNS + int64(math.Ceil(task.ComputeUnits/d.speed))
	finish := start + duration
	return registry.Estimate{StartNS: start, DurationNS: duration, FinishNS: finish, Score: float64(finish)}
}
func (d *simpleDevice) Run(task registry.Task, state *registry.State) (registry.TaskResult, error) {
	if state.DeviceStates == nil {
		state.DeviceStates = map[string]*registry.DeviceState{}
	}
	if state.DeviceStates[d.id] == nil {
		state.DeviceStates[d.id] = &registry.DeviceState{}
	}
	estimate := d.Estimate(task, *state)
	ds := state.DeviceStates[d.id]
	if d.lanes > 1 {
		// Ensure the per-lane slice is sized, then mark the chosen lane busy.
		if len(ds.LanesBusyUntil) < d.lanes {
			padded := make([]int64, d.lanes)
			copy(padded, ds.LanesBusyUntil)
			ds.LanesBusyUntil = padded
		}
		// Find the earliest-available lane (matching Estimate's choice).
		chosen := 0
		chosenStart := ds.LanesBusyUntil[0]
		for i, busy := range ds.LanesBusyUntil[:d.lanes] {
			if busy < chosenStart {
				chosenStart = busy
				chosen = i
			}
		}
		ds.LanesBusyUntil[chosen] = estimate.FinishNS
	} else {
		ds.BusyUntilNS = estimate.FinishNS
	}
	ds.TasksCompleted++
	return registry.TaskResult{TaskID: task.ID, DeviceID: d.id, StartNS: estimate.StartNS, FinishNS: estimate.FinishNS}, nil
}

type bandwidthDevice struct {
	id                  string
	kind                string
	computeUnitsPerNS   float64
	bandwidthBytesPerNS float64
	setupNS             int64
}

func NewBandwidthDevice(spec codesignspec.DeviceSpec) (registry.Device, error) {
	speed := number(spec.Config, "speed", 1)
	bandwidth := number(spec.Config, "bandwidthBytesPerNs", 1)
	if speed <= 0 {
		return nil, fmt.Errorf("bandwidth_device %s speed must be positive", spec.ID)
	}
	if bandwidth <= 0 {
		return nil, fmt.Errorf("bandwidth_device %s bandwidthBytesPerNs must be positive", spec.ID)
	}
	return &bandwidthDevice{id: spec.ID, kind: spec.Type, computeUnitsPerNS: speed, bandwidthBytesPerNS: bandwidth, setupNS: int64(number(spec.Config, "setupNs", 0))}, nil
}

func (d *bandwidthDevice) ID() string   { return d.id }
func (d *bandwidthDevice) Type() string { return d.kind }
func (d *bandwidthDevice) CanRun(task registry.Task) bool {
	if len(task.SupportedDevices) == 0 {
		return true
	}
	for _, id := range task.SupportedDevices {
		if id == d.id {
			return true
		}
	}
	return false
}
func (d *bandwidthDevice) Estimate(task registry.Task, state registry.State) registry.Estimate {
	ds := state.DeviceStates[d.id]
	start := state.NowNS
	if ds != nil && ds.BusyUntilNS > start {
		start = ds.BusyUntilNS
	}
	transfer := int64(math.Ceil(float64(task.BytesIn+task.BytesOut) / d.bandwidthBytesPerNS))
	compute := int64(math.Ceil(task.ComputeUnits / d.computeUnitsPerNS))
	duration := d.setupNS + transfer + compute
	finish := start + duration
	return registry.Estimate{StartNS: start, DurationNS: duration, FinishNS: finish, Score: float64(finish)}
}
func (d *bandwidthDevice) Run(task registry.Task, state *registry.State) (registry.TaskResult, error) {
	if state.DeviceStates == nil {
		state.DeviceStates = map[string]*registry.DeviceState{}
	}
	if state.DeviceStates[d.id] == nil {
		state.DeviceStates[d.id] = &registry.DeviceState{}
	}
	estimate := d.Estimate(task, *state)
	ds := state.DeviceStates[d.id]
	ds.BusyUntilNS = estimate.FinishNS
	ds.TasksCompleted++
	return registry.TaskResult{TaskID: task.ID, DeviceID: d.id, StartNS: estimate.StartNS, FinishNS: estimate.FinishNS}, nil
}

func number(config codesignspec.JsonObject, key string, fallback float64) float64 {
	if config == nil {
		return fallback
	}
	v, ok := config[key]
	if !ok || v == nil {
		return fallback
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
		return fallback
	}
}
