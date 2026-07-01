package registry_test

import (
	"testing"

	"github.com/go-go-golems/researchctl/pkg/codesign/events"
	"github.com/go-go-golems/researchctl/pkg/codesign/registry"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

type fakeDevice struct{}

func (fakeDevice) ID() string                { return "fake" }
func (fakeDevice) Type() string              { return "fake" }
func (fakeDevice) CanRun(registry.Task) bool { return true }
func (fakeDevice) Estimate(registry.Task, registry.State) registry.Estimate {
	return registry.Estimate{}
}
func (fakeDevice) Run(registry.Task, *registry.State) (registry.TaskResult, error) {
	return registry.TaskResult{}, nil
}

type fakePolicy struct{}

func (fakePolicy) ID() string { return "fake" }
func (fakePolicy) Choose(registry.Task, []registry.Device, registry.State) (registry.Decision, error) {
	return registry.Decision{}, nil
}

type fakeMetric struct{}

func (fakeMetric) ID() string { return "fake" }
func (fakeMetric) Compute(events.Stream) (registry.MetricResult, error) {
	return registry.MetricResult{}, nil
}

func TestRegistryRegistrationAndDuplicates(t *testing.T) {
	r := registry.New()
	if err := r.RegisterDevice("fake", func(codesignspec.DeviceSpec) (registry.Device, error) { return fakeDevice{}, nil }); err != nil {
		t.Fatal(err)
	}
	if err := r.RegisterDevice("fake", func(codesignspec.DeviceSpec) (registry.Device, error) { return fakeDevice{}, nil }); err == nil {
		t.Fatalf("expected duplicate device error")
	}
	if err := r.RegisterPolicy("fake", func(codesignspec.PolicySpec) (registry.Policy, error) { return fakePolicy{}, nil }); err != nil {
		t.Fatal(err)
	}
	if err := r.RegisterPolicy("fake", func(codesignspec.PolicySpec) (registry.Policy, error) { return fakePolicy{}, nil }); err == nil {
		t.Fatalf("expected duplicate policy error")
	}
	if err := r.RegisterMetric("fake", func(codesignspec.MetricSpec) (registry.Metric, error) { return fakeMetric{}, nil }); err != nil {
		t.Fatal(err)
	}
	if err := r.RegisterMetric("fake", func(codesignspec.MetricSpec) (registry.Metric, error) { return fakeMetric{}, nil }); err == nil {
		t.Fatalf("expected duplicate metric error")
	}
}

func TestRegistryMissingFactories(t *testing.T) {
	r := registry.New()
	if _, err := r.CreateDevice(codesignspec.DeviceSpec{Type: "missing"}); err == nil {
		t.Fatalf("expected missing device error")
	}
	if _, err := r.CreatePolicy(codesignspec.PolicySpec{Type: "missing"}); err == nil {
		t.Fatalf("expected missing policy error")
	}
	if _, err := r.CreateMetric(codesignspec.MetricSpec{Type: "missing"}); err == nil {
		t.Fatalf("expected missing metric error")
	}
}
