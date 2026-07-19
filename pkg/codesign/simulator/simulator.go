package simulator

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/go-go-golems/researchctl/pkg/codesign/events"
	"github.com/go-go-golems/researchctl/pkg/codesign/registry"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

type State = registry.State
type DeviceState = registry.DeviceState
type Task = registry.Task
type Estimate = registry.Estimate
type TaskResult = registry.TaskResult
type Decision = registry.Decision

type RunResult struct {
	RunID   string                  `json:"runId" yaml:"runId"`
	Events  events.Stream           `json:"events" yaml:"events"`
	Metrics []registry.MetricResult `json:"metrics" yaml:"metrics"`
}

type Option func(*Interpreter)

type Interpreter struct {
	registry *registry.Registry
	runID    func() string
}

func New(reg *registry.Registry, opts ...Option) *Interpreter {
	i := &Interpreter{registry: reg, runID: defaultRunID}
	for _, opt := range opts {
		opt(i)
	}
	return i
}

func WithRunID(id string) Option {
	return func(i *Interpreter) { i.runID = func() string { return id } }
}

func WithRunIDFunc(fn func() string) Option {
	return func(i *Interpreter) {
		if fn != nil {
			i.runID = fn
		}
	}
}

func (i *Interpreter) Run(ctx context.Context, spec *codesignspec.RunSpec) (*RunResult, error) {
	if i == nil || i.registry == nil {
		return nil, fmt.Errorf("simulator registry is required")
	}
	if validation := codesignspec.ValidateRun(spec); !validation.OK() {
		return nil, fmt.Errorf("codesign run validation failed with %d issue(s)", len(validation.Issues))
	}
	runID := i.runID()
	emitter := eventEmitter{runID: runID}

	devices := make([]registry.Device, 0, len(spec.Topology.Devices))
	deviceByID := map[string]registry.Device{}
	state := registry.State{DeviceStates: map[string]*registry.DeviceState{}}
	for _, deviceSpec := range spec.Topology.Devices {
		device, err := i.registry.CreateDevice(deviceSpec)
		if err != nil {
			return nil, err
		}
		devices = append(devices, device)
		deviceByID[device.ID()] = device
		state.DeviceStates[device.ID()] = &registry.DeviceState{}
	}
	policy, err := i.registry.CreatePolicy(spec.Policy)
	if err != nil {
		return nil, err
	}

	workload, err := i.registry.CreateWorkload(spec.Workload)
	if err != nil {
		return nil, err
	}

	emitter.emit("run_started", 0, "", "", "", map[string]any{"workloadType": spec.Workload.Type})
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
		request, err := workload.NextRequest()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		requestID := request.ID
		if requestID == "" {
			requestID = fmt.Sprintf("req-%d", request.Index)
		}
		requestStart := request.ArrivalNS
		requestNow := requestStart
		emitter.emit("request_submitted", requestStart, requestID, "", "", map[string]any{"requestIndex": request.Index})
		for _, stage := range request.Stages {
			task := registry.Task{ID: requestID + "." + stage.ID, RequestID: requestID, StageID: stage.ID, ComputeUnits: stage.ComputeUnits, BytesIn: stage.BytesIn, BytesOut: stage.BytesOut, SupportedDevices: stage.SupportedDevices, Config: stage.Config}
			if task.Config == nil {
				task.Config = codesignspec.JsonObject{}
			}
			if stage.AccessPattern != "" {
				task.Config["accessPattern"] = stage.AccessPattern
			}
			if stage.Stride != 0 {
				task.Config["stride"] = stage.Stride
			}
			if stage.DivergenceFactor != 0 {
				task.Config["divergenceFactor"] = stage.DivergenceFactor
			}
			if stage.MathCycles != 0 {
				task.Config["mathCycles"] = stage.MathCycles
			}
			if stage.MemoryBytes != 0 {
				task.Config["memoryBytes"] = stage.MemoryBytes
			}
			state.NowNS = requestNow
			candidates := compatibleDevices(task, devices)
			if len(candidates) == 0 {
				return nil, fmt.Errorf("no device can run task %s (stage %s)", task.ID, stage.ID)
			}
			decision, err := policy.Choose(task, candidates, state)
			if err != nil {
				return nil, err
			}
			device, ok := deviceByID[decision.ChosenDeviceID]
			if !ok {
				return nil, fmt.Errorf("policy chose missing device %q", decision.ChosenDeviceID)
			}
			emitter.emit("scheduler_decision", requestNow, requestID, task.ID, device.ID(), map[string]any{"chosenDevice": decision.ChosenDeviceID, "candidateScores": decision.CandidateScores, "reason": decision.Reason})
			result, err := device.Run(task, &state)
			if err != nil {
				return nil, err
			}
			emitter.emit("task_started", result.StartNS, requestID, task.ID, device.ID(), nil)
			emitter.emit("task_completed", result.FinishNS, requestID, task.ID, device.ID(), map[string]any{"durationNs": result.FinishNS - result.StartNS})
			requestNow = result.FinishNS
		}
		emitter.emit("request_completed", requestNow, requestID, "", "", map[string]any{"latencyNs": requestNow - requestStart})
	}
	maxTS := int64(0)
	for _, e := range emitter.events {
		if e.TsNS > maxTS {
			maxTS = e.TsNS
		}
	}
	emitter.emit("run_finished", maxTS, "", "", "", nil)

	stream := events.Stream(emitter.events)
	metricResults := make([]registry.MetricResult, 0, len(spec.Metrics))
	for _, metricSpec := range spec.Metrics {
		metric, err := i.registry.CreateMetric(metricSpec)
		if err != nil {
			return nil, err
		}
		result, err := metric.Compute(stream)
		if err != nil {
			return nil, err
		}
		metricResults = append(metricResults, result)
	}
	return &RunResult{RunID: runID, Events: stream, Metrics: metricResults}, nil
}

func compatibleDevices(task registry.Task, devices []registry.Device) []registry.Device {
	out := make([]registry.Device, 0, len(devices))
	for _, device := range devices {
		if device.CanRun(task) {
			out = append(out, device)
		}
	}
	return out
}

type eventEmitter struct {
	runID  string
	seq    int
	events []events.Event
}

func (e *eventEmitter) emit(eventType string, tsNS int64, requestID string, taskID string, deviceID string, metadata map[string]any) {
	event := events.Event{RunID: e.runID, EventID: fmt.Sprintf("evt-%d", e.seq), EventType: eventType, TsNS: tsNS, RequestID: requestID, TaskID: taskID, DeviceID: deviceID, Metadata: metadata}
	e.seq++
	e.events = append(e.events, event)
}

func defaultRunID() string {
	return fmt.Sprintf("run-%d", time.Now().UnixNano())
}
