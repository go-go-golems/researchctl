package policies

import (
	"fmt"
	"sort"
	"strings"

	"github.com/go-go-golems/researchctl/pkg/codesign/registry"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

const (
	TypeFirstAvailable         = "first_available"
	TypeMinFinishTime          = "min_finish_time"
	TypeRoundRobin             = "round_robin"
	TypePreferAccelUnlessSmall = "prefer_accel_unless_small"
)

func RegisterDefaults(r *registry.Registry) error {
	registrations := []struct {
		kind string
		f    registry.PolicyFactory
	}{
		{TypeFirstAvailable, NewFirstAvailable},
		{TypeMinFinishTime, NewMinFinishTime},
		{TypeRoundRobin, NewRoundRobin},
		{TypePreferAccelUnlessSmall, NewPreferAccelUnlessSmall},
	}
	for _, reg := range registrations {
		if err := r.RegisterPolicy(reg.kind, reg.f); err != nil {
			return err
		}
	}
	return nil
}

type firstAvailable struct{ id string }

func NewFirstAvailable(spec codesignspec.PolicySpec) (registry.Policy, error) {
	return &firstAvailable{id: policyID(spec)}, nil
}
func (p *firstAvailable) ID() string { return p.id }
func (p *firstAvailable) Choose(task registry.Task, candidates []registry.Device, _ registry.State) (registry.Decision, error) {
	if len(candidates) == 0 {
		return registry.Decision{}, fmt.Errorf("first_available: no candidates for %s", task.ID)
	}
	scores := map[string]float64{}
	for _, d := range candidates {
		scores[d.ID()] = 0
	}
	return registry.Decision{TaskID: task.ID, ChosenDeviceID: candidates[0].ID(), CandidateScores: scores, Reason: "first available compatible device"}, nil
}

type minFinishTime struct{ id string }

func NewMinFinishTime(spec codesignspec.PolicySpec) (registry.Policy, error) {
	return &minFinishTime{id: policyID(spec)}, nil
}
func (p *minFinishTime) ID() string { return p.id }
func (p *minFinishTime) Choose(task registry.Task, candidates []registry.Device, state registry.State) (registry.Decision, error) {
	if len(candidates) == 0 {
		return registry.Decision{}, fmt.Errorf("min_finish_time: no candidates for %s", task.ID)
	}
	scores := map[string]float64{}
	ids := make([]string, 0, len(candidates))
	for _, d := range candidates {
		scores[d.ID()] = float64(d.Estimate(task, state).FinishNS)
		ids = append(ids, d.ID())
	}
	sort.Slice(ids, func(i, j int) bool {
		if scores[ids[i]] == scores[ids[j]] {
			return ids[i] < ids[j]
		}
		return scores[ids[i]] < scores[ids[j]]
	})
	return registry.Decision{TaskID: task.ID, ChosenDeviceID: ids[0], CandidateScores: scores, Reason: "minimum estimated finish time"}, nil
}

type roundRobin struct {
	id     string
	cursor int
}

func NewRoundRobin(spec codesignspec.PolicySpec) (registry.Policy, error) {
	return &roundRobin{id: policyID(spec)}, nil
}
func (p *roundRobin) ID() string { return p.id }
func (p *roundRobin) Choose(task registry.Task, candidates []registry.Device, _ registry.State) (registry.Decision, error) {
	if len(candidates) == 0 {
		return registry.Decision{}, fmt.Errorf("round_robin: no candidates for %s", task.ID)
	}
	chosen := candidates[p.cursor%len(candidates)]
	reason := fmt.Sprintf("round robin, cursor=%d", p.cursor)
	p.cursor++
	scores := map[string]float64{}
	for _, d := range candidates {
		if d.ID() == chosen.ID() {
			scores[d.ID()] = 0
		} else {
			scores[d.ID()] = 1
		}
	}
	return registry.Decision{TaskID: task.ID, ChosenDeviceID: chosen.ID(), CandidateScores: scores, Reason: reason}, nil
}

type preferAccelUnlessSmall struct {
	id        string
	threshold float64
}

func NewPreferAccelUnlessSmall(spec codesignspec.PolicySpec) (registry.Policy, error) {
	return &preferAccelUnlessSmall{id: policyID(spec), threshold: number(spec.Config, "threshold", 1000)}, nil
}
func (p *preferAccelUnlessSmall) ID() string { return p.id }
func (p *preferAccelUnlessSmall) Choose(task registry.Task, candidates []registry.Device, state registry.State) (registry.Decision, error) {
	if len(candidates) == 0 {
		return registry.Decision{}, fmt.Errorf("prefer_accel_unless_small: no candidates for %s", task.ID)
	}
	var cpu, accel registry.Device
	for _, d := range candidates {
		id := strings.ToLower(d.ID())
		if cpu == nil && strings.Contains(id, "cpu") {
			cpu = d
		}
		if accel == nil && (strings.Contains(id, "accel") || strings.Contains(id, "gpu")) {
			accel = d
		}
	}
	chosen := candidates[0]
	if task.ComputeUnits < p.threshold && cpu != nil {
		chosen = cpu
	} else if accel != nil {
		chosen = accel
	} else if cpu != nil {
		chosen = cpu
	}
	scores := map[string]float64{}
	for _, d := range candidates {
		score := float64(d.Estimate(task, state).FinishNS)
		if d.ID() == chosen.ID() {
			score -= 1000000
		}
		scores[d.ID()] = score
	}
	reason := "large task routed to accelerator"
	if task.ComputeUnits < p.threshold {
		reason = "small task routed to CPU"
	}
	return registry.Decision{TaskID: task.ID, ChosenDeviceID: chosen.ID(), CandidateScores: scores, Reason: reason}, nil
}

func policyID(spec codesignspec.PolicySpec) string {
	if spec.ID != "" {
		return spec.ID
	}
	return spec.Type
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
