package codesign

import (
	"encoding/json"
	"fmt"

	"github.com/dop251/goja"
	"github.com/go-go-golems/researchctl/pkg/codesign/compare"
	"github.com/go-go-golems/researchctl/pkg/codesign/sweeps"
)

func (m *moduleRuntime) compareMetric(resultValue goja.Value, metricID string, optionsValue goja.Value) (any, error) {
	result, err := m.valueToSweepResult(resultValue)
	if err != nil {
		return nil, err
	}
	var opts struct {
		BaselineCase  string `json:"baselineCase"`
		LowerIsBetter bool   `json:"lowerIsBetter"`
	}
	if err := m.decodeOptions(optionsValue, &opts); err != nil {
		return nil, err
	}
	comparison, err := compare.CompareMetric(result, metricID, opts.BaselineCase, opts.LowerIsBetter)
	if err != nil {
		return nil, err
	}
	return m.toJS(comparison)
}

func (m *moduleRuntime) reduceValues(values []float64) any {
	out, _ := m.toJS(compare.Reductions(values))
	return out
}

func (m *moduleRuntime) valueToSweepResult(v goja.Value) (*sweeps.ExecuteResult, error) {
	if v == nil || goja.IsUndefined(v) || goja.IsNull(v) {
		return nil, fmt.Errorf("sweep result is required")
	}
	payload, err := m.stringify(v)
	if err != nil {
		return nil, err
	}
	var result sweeps.ExecuteResult
	if err := json.Unmarshal([]byte(payload), &result); err != nil {
		return nil, err
	}
	return &result, nil
}
