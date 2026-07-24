package researchctl

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"github.com/dop251/goja"
	"github.com/go-go-golems/researchctl/pkg/experimentplan"
	"github.com/go-go-golems/researchctl/pkg/lab"
)

func (m *moduleRuntime) experimentPlan(id string, callbacks ...goja.Value) (*goja.Object, error) {
	plan := &experimentplan.ExperimentPlan{SchemaVersion: experimentplan.SchemaVersion, ID: id, Cases: []experimentplan.ExperimentCase{}, Ordering: experimentplan.OrderingPolicy{Strategy: experimentplan.OrderingDeclared}, Execution: experimentplan.ExecutionPolicy{MaxConcurrent: 1}}
	builder := m.experimentPlanBuilder(plan)
	if err := m.applyExperimentConfigurator(builder, callbacks...); err != nil {
		return nil, err
	}
	return builder, nil
}

func (m *moduleRuntime) fromExperimentPlan(value goja.Value) (*goja.Object, error) {
	plan, err := m.valueToExperimentPlan(value)
	if err != nil {
		return nil, err
	}
	return m.experimentPlanBuilder(plan), nil
}

func (m *moduleRuntime) valueToExperimentPlan(value goja.Value) (*experimentplan.ExperimentPlan, error) {
	value, err := m.builderValue(value)
	if err != nil {
		return nil, err
	}
	payload, err := m.stringify(value)
	if err != nil {
		return nil, err
	}
	return experimentplan.DecodeBytes(payload)
}

func (m *moduleRuntime) experimentPlanBuilder(plan *experimentplan.ExperimentPlan) *goja.Object {
	object := m.vm.NewObject()
	m.mustSet(object, "spec", plan)
	m.mustSet(object, "experiment", func(id string) *goja.Object { plan.ExperimentID = id; return object })
	m.mustSet(object, "case", func(id string, callbacks ...goja.Value) (*goja.Object, error) {
		current := experimentplan.ExperimentCase{ID: id, Replicates: 1}
		builder := m.experimentCaseBuilder(&current)
		if err := m.applyExperimentConfigurator(builder, callbacks...); err != nil {
			return nil, err
		}
		plan.Cases = append(plan.Cases, current)
		return object, nil
	})
	m.mustSet(object, "ordering", func(value goja.Value) (*goja.Object, error) {
		var policy experimentplan.OrderingPolicy
		if err := m.decodeStrict(value, &policy); err != nil {
			return nil, fmt.Errorf("ordering: %w", err)
		}
		plan.Ordering = policy
		return object, nil
	})
	m.mustSet(object, "execution", func(value goja.Value) (*goja.Object, error) {
		var input struct {
			MaxConcurrent *int `json:"maxConcurrent"`
			FailFast      bool `json:"failFast"`
		}
		if err := m.decodeStrict(value, &input); err != nil {
			return nil, fmt.Errorf("execution: %w", err)
		}
		policy := experimentplan.ExecutionPolicy{MaxConcurrent: 1, FailFast: input.FailFast}
		if input.MaxConcurrent != nil {
			policy.MaxConcurrent = *input.MaxConcurrent
		}
		plan.Execution = policy
		return object, nil
	})
	m.mustSet(object, "toSpec", func() (goja.Value, error) {
		normalized, err := experimentplan.Normalize(*plan)
		if err != nil {
			return nil, err
		}
		payload, err := json.Marshal(normalized)
		if err != nil {
			return nil, err
		}
		jsonObject := m.vm.Get("JSON").ToObject(m.vm)
		parse, ok := goja.AssertFunction(jsonObject.Get("parse"))
		if !ok {
			return nil, fmt.Errorf("JSON.parse is unavailable")
		}
		return parse(jsonObject, m.vm.ToValue(string(payload)))
	})
	m.mustSet(object, "validate", func() map[string]any {
		return map[string]any{"issues": experimentplan.SortedIssues(experimentplan.Validate(*plan))}
	})
	return object
}

func (m *moduleRuntime) experimentCaseBuilder(current *experimentplan.ExperimentCase) *goja.Object {
	object := m.vm.NewObject()
	m.mustSet(object, "specification", func(value goja.Value) (*goja.Object, error) {
		value, err := m.builderValue(value)
		if err != nil {
			return nil, err
		}
		payload, err := m.stringify(value)
		if err != nil {
			return nil, err
		}
		var specification lab.SpecificationRecord
		if err := decodeStrictBytes(payload, &specification); err != nil {
			return nil, fmt.Errorf("decode experiment specification: %w", err)
		}
		current.Specification = specification
		if len(current.Factors) > 0 {
			current.Specification.CanonicalIdentity.Factors = append(json.RawMessage(nil), current.Factors...)
		} else {
			current.Factors = append(json.RawMessage(nil), specification.CanonicalIdentity.Factors...)
		}
		return object, nil
	})
	m.mustSet(object, "factors", func(value goja.Value) (*goja.Object, error) {
		payload, err := m.stringify(value)
		if err != nil {
			return nil, err
		}
		var objectValue map[string]any
		if err := json.Unmarshal(payload, &objectValue); err != nil || objectValue == nil {
			return nil, fmt.Errorf("case factors must be a JSON object")
		}
		current.Factors = json.RawMessage(payload)
		current.Specification.CanonicalIdentity.Factors = append(json.RawMessage(nil), payload...)
		return object, nil
	})
	m.mustSet(object, "replicates", func(value int) (*goja.Object, error) {
		current.Replicates = value
		return object, nil
	})
	return object
}

func (m *moduleRuntime) applyExperimentConfigurator(builder *goja.Object, callbacks ...goja.Value) error {
	if len(callbacks) == 0 || goja.IsUndefined(callbacks[0]) || goja.IsNull(callbacks[0]) {
		return nil
	}
	callback, ok := goja.AssertFunction(callbacks[0])
	if !ok {
		return fmt.Errorf("experiment configurator must be a function")
	}
	_, err := callback(goja.Undefined(), builder)
	return err
}

func (m *moduleRuntime) builderValue(value goja.Value) (goja.Value, error) {
	if object := value.ToObject(m.vm); object != nil {
		if function, ok := goja.AssertFunction(object.Get("toSpec")); ok {
			return function(value)
		}
	}
	return value, nil
}

func (m *moduleRuntime) decodeStrict(value goja.Value, target any) error {
	payload, err := m.stringify(value)
	if err != nil {
		return err
	}
	return decodeStrictBytes(payload, target)
}

func decodeStrictBytes(payload []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("multiple JSON values")
		}
		return err
	}
	return nil
}

func (m *moduleRuntime) stringify(value goja.Value) ([]byte, error) {
	jsonObject := m.vm.Get("JSON").ToObject(m.vm)
	stringify, ok := goja.AssertFunction(jsonObject.Get("stringify"))
	if !ok {
		return nil, fmt.Errorf("JSON.stringify is unavailable")
	}
	payload, err := stringify(jsonObject, value)
	if err != nil {
		return nil, err
	}
	return []byte(payload.String()), nil
}
