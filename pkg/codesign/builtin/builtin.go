package builtin

import (
	"github.com/go-go-golems/researchctl/pkg/codesign/devices"
	"github.com/go-go-golems/researchctl/pkg/codesign/metrics"
	"github.com/go-go-golems/researchctl/pkg/codesign/policies"
	"github.com/go-go-golems/researchctl/pkg/codesign/registry"
	"github.com/go-go-golems/researchctl/pkg/codesign/workloads"
)

func NewRegistry() (*registry.Registry, error) {
	r := registry.New()
	if err := devices.RegisterDefaults(r); err != nil {
		return nil, err
	}
	if err := policies.RegisterDefaults(r); err != nil {
		return nil, err
	}
	if err := metrics.RegisterDefaults(r); err != nil {
		return nil, err
	}
	if err := workloads.RegisterDefaults(r); err != nil {
		return nil, err
	}
	return r, nil
}
