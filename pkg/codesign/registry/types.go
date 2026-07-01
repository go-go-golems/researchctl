package registry

import (
	"fmt"

	"github.com/go-go-golems/researchctl/pkg/codesign/events"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

type Task struct {
	ID               string
	RequestID        string
	StageID          string
	ComputeUnits     float64
	BytesIn          int64
	BytesOut         int64
	SupportedDevices []string
}

type DeviceState struct {
	QueueDepth     int
	BusyUntilNS    int64
	TasksCompleted int
}

type State struct {
	NowNS        int64
	DeviceStates map[string]*DeviceState
}

type Estimate struct {
	StartNS    int64
	DurationNS int64
	FinishNS   int64
	Score      float64
}

type TaskResult struct {
	TaskID   string
	DeviceID string
	StartNS  int64
	FinishNS int64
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

type DeviceFactory func(codesignspec.DeviceSpec) (Device, error)
type PolicyFactory func(codesignspec.PolicySpec) (Policy, error)
type MetricFactory func(codesignspec.MetricSpec) (Metric, error)

type Registry struct {
	devices  map[string]DeviceFactory
	policies map[string]PolicyFactory
	metrics  map[string]MetricFactory
}

func New() *Registry {
	return &Registry{devices: map[string]DeviceFactory{}, policies: map[string]PolicyFactory{}, metrics: map[string]MetricFactory{}}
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
