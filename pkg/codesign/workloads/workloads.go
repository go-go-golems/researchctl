package workloads

import (
	"fmt"
	"io"
	"math"
	"math/rand"

	"github.com/go-go-golems/researchctl/pkg/codesign/registry"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

const (
	TypeFixed      = "fixed"
	TypePoisson    = "poisson"
	TypeBursty     = "bursty"
	TypeTrace      = "trace"
	TypeOpenLoop   = "open_loop"
	TypeClosedLoop = "closed_loop"
)

func RegisterDefaults(r *registry.Registry) error {
	registrations := []struct {
		kind string
		f    registry.WorkloadFactory
	}{
		{TypeFixed, NewFixed},
		{TypePoisson, NewPoisson},
		{TypeBursty, NewBursty},
		{TypeTrace, NewTrace},
		{TypeOpenLoop, NewFixed},
		{TypeClosedLoop, NewClosedLoop},
	}
	for _, reg := range registrations {
		if err := r.RegisterWorkload(reg.kind, reg.f); err != nil {
			return err
		}
	}
	return nil
}

type requestList struct {
	requests []registry.Request
	index    int
}

func (w *requestList) NextRequest() (registry.Request, error) {
	if w.index >= len(w.requests) {
		return registry.Request{}, io.EOF
	}
	request := w.requests[w.index]
	w.index++
	return request, nil
}

func NewFixed(spec codesignspec.WorkloadSpec) (registry.Workload, error) {
	if spec.Count <= 0 {
		return nil, fmt.Errorf("fixed workload count must be positive")
	}
	if spec.InterarrivalNS < 0 {
		return nil, fmt.Errorf("fixed workload interarrivalNs cannot be negative")
	}
	requests := make([]registry.Request, 0, spec.Count)
	for i := 0; i < spec.Count; i++ {
		requests = append(requests, registry.Request{Index: i, ID: fmt.Sprintf("req-%d", i), ArrivalNS: int64(i) * spec.InterarrivalNS, Stages: copyStages(spec.Stages)})
	}
	return &requestList{requests: requests}, nil
}

func NewClosedLoop(spec codesignspec.WorkloadSpec) (registry.Workload, error) {
	count := intNumber(spec.Config, "requests", spec.Count)
	if count <= 0 {
		clients := intNumber(spec.Config, "clients", 1)
		requestsPerClient := intNumber(spec.Config, "requestsPerClient", 1)
		count = clients * requestsPerClient
	}
	thinkNS := int64(number(spec.Config, "thinkNs", 0))
	closedLoopSpec := spec
	closedLoopSpec.Count = count
	closedLoopSpec.InterarrivalNS = thinkNS
	return NewFixed(closedLoopSpec)
}

func NewPoisson(spec codesignspec.WorkloadSpec) (registry.Workload, error) {
	if spec.Count <= 0 {
		return nil, fmt.Errorf("poisson workload count must be positive")
	}
	mean := number(spec.Config, "meanInterarrivalNs", float64(spec.InterarrivalNS))
	if mean <= 0 {
		return nil, fmt.Errorf("poisson workload meanInterarrivalNs must be positive")
	}
	seed := int64(number(spec.Config, "seed", 1))
	// #nosec G404 -- simulations require a reproducible pseudo-random arrival sequence.
	rng := rand.New(rand.NewSource(seed))
	requests := make([]registry.Request, 0, spec.Count)
	arrival := int64(0)
	for i := 0; i < spec.Count; i++ {
		if i > 0 {
			arrival += int64(math.Ceil(rng.ExpFloat64() * mean))
		}
		requests = append(requests, registry.Request{Index: i, ID: fmt.Sprintf("req-%d", i), ArrivalNS: arrival, Stages: copyStages(spec.Stages)})
	}
	return &requestList{requests: requests}, nil
}

func NewBursty(spec codesignspec.WorkloadSpec) (registry.Workload, error) {
	bursts := intNumber(spec.Config, "bursts", 1)
	burstSize := intNumber(spec.Config, "burstSize", spec.Count)
	intra := int64(number(spec.Config, "intraBurstInterarrivalNs", 0))
	gap := int64(number(spec.Config, "gapNs", float64(spec.InterarrivalNS)))
	if bursts <= 0 || burstSize <= 0 {
		return nil, fmt.Errorf("bursty workload bursts and burstSize must be positive")
	}
	requests := make([]registry.Request, 0, bursts*burstSize)
	idx := 0
	for b := 0; b < bursts; b++ {
		base := int64(b) * gap
		for j := 0; j < burstSize; j++ {
			arrival := base + int64(j)*intra
			requests = append(requests, registry.Request{Index: idx, ID: fmt.Sprintf("req-%d", idx), ArrivalNS: arrival, Stages: copyStages(spec.Stages)})
			idx++
		}
	}
	return &requestList{requests: requests}, nil
}

func NewTrace(spec codesignspec.WorkloadSpec) (registry.Workload, error) {
	arrivals, ok := spec.Config["arrivalsNs"]
	if !ok {
		return nil, fmt.Errorf("trace workload requires config.arrivalsNs")
	}
	values, ok := arrivals.([]any)
	if !ok {
		return nil, fmt.Errorf("trace workload arrivalsNs must be an array")
	}
	requests := make([]registry.Request, 0, len(values))
	for i, raw := range values {
		arrival, ok := numeric(raw)
		if !ok || arrival < 0 {
			return nil, fmt.Errorf("trace workload arrivalsNs[%d] must be non-negative", i)
		}
		requests = append(requests, registry.Request{Index: i, ID: fmt.Sprintf("req-%d", i), ArrivalNS: int64(arrival), Stages: copyStages(spec.Stages)})
	}
	return &requestList{requests: requests}, nil
}

func copyStages(in []codesignspec.StageSpec) []codesignspec.StageSpec {
	out := make([]codesignspec.StageSpec, len(in))
	copy(out, in)
	return out
}

func intNumber(config codesignspec.JsonObject, key string, fallback int) int {
	return int(number(config, key, float64(fallback)))
}

func number(config codesignspec.JsonObject, key string, fallback float64) float64 {
	if config == nil {
		return fallback
	}
	v, ok := config[key]
	if !ok || v == nil {
		return fallback
	}
	if n, ok := numeric(v); ok {
		return n
	}
	return fallback
}

func numeric(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case uint64:
		return float64(n), true
	case uint:
		return float64(n), true
	default:
		return 0, false
	}
}
