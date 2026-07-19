package registry

import (
	"fmt"

	"github.com/go-go-golems/researchctl/pkg/codesign/events"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

type Request struct {
	Index     int                      `json:"index" yaml:"index"`
	ID        string                   `json:"id" yaml:"id"`
	ArrivalNS int64                    `json:"arrivalNs" yaml:"arrivalNs"`
	Stages    []codesignspec.StageSpec `json:"stages" yaml:"stages"`
}

type Task struct {
	ID               string                  `json:"id" yaml:"id"`
	RequestID        string                  `json:"requestId" yaml:"requestId"`
	StageID          string                  `json:"stageId" yaml:"stageId"`
	ComputeUnits     float64                 `json:"computeUnits" yaml:"computeUnits"`
	BytesIn          int64                   `json:"bytesIn" yaml:"bytesIn"`
	BytesOut         int64                   `json:"bytesOut" yaml:"bytesOut"`
	SupportedDevices []string                `json:"supportedDevices" yaml:"supportedDevices"`
	Config           codesignspec.JsonObject `json:"config,omitempty" yaml:"config,omitempty"`
}

type DeviceState struct {
	QueueDepth     int   `json:"queueDepth" yaml:"queueDepth"`
	BusyUntilNS    int64 `json:"busyUntilNs" yaml:"busyUntilNs"`
	TasksCompleted int   `json:"tasksCompleted" yaml:"tasksCompleted"`
	// LanesBusyUntil tracks per-lane availability for multi-lane devices. When
	// non-empty, index i is the time until which lane i is busy; the device is
	// available when at least one lane is free. For single-lane devices this
	// stays nil and BusyUntilNS is used instead.
	LanesBusyUntil []int64 `json:"lanesBusyUntil,omitempty" yaml:"lanesBusyUntil,omitempty"`
}

type State struct {
	NowNS        int64                   `json:"nowNs" yaml:"nowNs"`
	DeviceStates map[string]*DeviceState `json:"deviceStates" yaml:"deviceStates"`
}

type Estimate struct {
	StartNS    int64   `json:"startNs" yaml:"startNs"`
	DurationNS int64   `json:"durationNs" yaml:"durationNs"`
	FinishNS   int64   `json:"finishNs" yaml:"finishNs"`
	Score      float64 `json:"score" yaml:"score"`
}

type TaskResult struct {
	TaskID   string `json:"taskId" yaml:"taskId"`
	DeviceID string `json:"deviceId" yaml:"deviceId"`
	StartNS  int64  `json:"startNs" yaml:"startNs"`
	FinishNS int64  `json:"finishNs" yaml:"finishNs"`
}

type Decision struct {
	TaskID          string             `json:"taskId" yaml:"taskId"`
	ChosenDeviceID  string             `json:"chosenDeviceId" yaml:"chosenDeviceId"`
	CandidateScores map[string]float64 `json:"candidateScores" yaml:"candidateScores"`
	Reason          string             `json:"reason" yaml:"reason"`
}

type MetricResult struct {
	ID    string `json:"id" yaml:"id"`
	Value any    `json:"value" yaml:"value"`
	Unit  string `json:"unit,omitempty" yaml:"unit,omitempty"`
}

type Device interface {
	ID() string
	Type() string
	CanRun(Task) bool
	Estimate(Task, State) Estimate
	Run(Task, *State) (TaskResult, error)
}

type Policy interface {
	ID() string
	Choose(Task, []Device, State) (Decision, error)
}

type Metric interface {
	ID() string
	Compute(events.Stream) (MetricResult, error)
}

type Workload interface {
	NextRequest() (Request, error)
}

type DeviceFactory func(codesignspec.DeviceSpec) (Device, error)
type PolicyFactory func(codesignspec.PolicySpec) (Policy, error)
type MetricFactory func(codesignspec.MetricSpec) (Metric, error)
type WorkloadFactory func(codesignspec.WorkloadSpec) (Workload, error)

type Registry struct {
	devices   map[string]DeviceFactory
	policies  map[string]PolicyFactory
	metrics   map[string]MetricFactory
	workloads map[string]WorkloadFactory
}

func New() *Registry {
	return &Registry{devices: map[string]DeviceFactory{}, policies: map[string]PolicyFactory{}, metrics: map[string]MetricFactory{}, workloads: map[string]WorkloadFactory{}}
}

func (r *Registry) RegisterDevice(kind string, f DeviceFactory) error {
	if kind == "" || f == nil {
		return fmt.Errorf("device kind and factory are required")
	}
	if _, ok := r.devices[kind]; ok {
		return fmt.Errorf("device %q already registered", kind)
	}
	r.devices[kind] = f
	return nil
}

func (r *Registry) RegisterPolicy(kind string, f PolicyFactory) error {
	if kind == "" || f == nil {
		return fmt.Errorf("policy kind and factory are required")
	}
	if _, ok := r.policies[kind]; ok {
		return fmt.Errorf("policy %q already registered", kind)
	}
	r.policies[kind] = f
	return nil
}

func (r *Registry) RegisterMetric(kind string, f MetricFactory) error {
	if kind == "" || f == nil {
		return fmt.Errorf("metric kind and factory are required")
	}
	if _, ok := r.metrics[kind]; ok {
		return fmt.Errorf("metric %q already registered", kind)
	}
	r.metrics[kind] = f
	return nil
}

func (r *Registry) CreateDevice(spec codesignspec.DeviceSpec) (Device, error) {
	if r == nil {
		return nil, fmt.Errorf("registry is nil")
	}
	f, ok := r.devices[spec.Type]
	if !ok {
		return nil, fmt.Errorf("unknown device type %q", spec.Type)
	}
	return f(spec)
}

func (r *Registry) CreatePolicy(spec codesignspec.PolicySpec) (Policy, error) {
	if r == nil {
		return nil, fmt.Errorf("registry is nil")
	}
	f, ok := r.policies[spec.Type]
	if !ok {
		return nil, fmt.Errorf("unknown policy type %q", spec.Type)
	}
	return f(spec)
}

func (r *Registry) RegisterWorkload(kind string, f WorkloadFactory) error {
	if kind == "" || f == nil {
		return fmt.Errorf("workload kind and factory are required")
	}
	if _, ok := r.workloads[kind]; ok {
		return fmt.Errorf("workload %q already registered", kind)
	}
	r.workloads[kind] = f
	return nil
}

func (r *Registry) CreateMetric(spec codesignspec.MetricSpec) (Metric, error) {
	if r == nil {
		return nil, fmt.Errorf("registry is nil")
	}
	f, ok := r.metrics[spec.Type]
	if !ok {
		return nil, fmt.Errorf("unknown metric type %q", spec.Type)
	}
	return f(spec)
}

func (r *Registry) CreateWorkload(spec codesignspec.WorkloadSpec) (Workload, error) {
	if r == nil {
		return nil, fmt.Errorf("registry is nil")
	}
	f, ok := r.workloads[spec.Type]
	if !ok {
		return nil, fmt.Errorf("unknown workload type %q", spec.Type)
	}
	return f(spec)
}
