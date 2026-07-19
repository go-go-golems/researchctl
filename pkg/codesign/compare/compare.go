package compare

import (
	"fmt"
	"math"

	"github.com/go-go-golems/researchctl/pkg/codesign/sweeps"
)

type MetricComparison struct {
	MetricID     string             `json:"metricId" yaml:"metricId"`
	BaselineCase string             `json:"baselineCase" yaml:"baselineCase"`
	Rows         []ComparisonRow    `json:"rows" yaml:"rows"`
	Reductions   map[string]float64 `json:"reductions" yaml:"reductions"`
}

type ComparisonRow struct {
	CaseID      string         `json:"caseId" yaml:"caseId"`
	RunID       string         `json:"runId" yaml:"runId"`
	Values      map[string]any `json:"values" yaml:"values"`
	MetricValue float64        `json:"metricValue" yaml:"metricValue"`
	Delta       float64        `json:"delta" yaml:"delta"`
	Ratio       float64        `json:"ratio" yaml:"ratio"`
	Improvement float64        `json:"improvement" yaml:"improvement"`
}

func CompareMetric(result *sweeps.ExecuteResult, metricID, baselineCase string, lowerIsBetter bool) (*MetricComparison, error) {
	if result == nil {
		return nil, fmt.Errorf("sweep result is nil")
	}
	if metricID == "" {
		return nil, fmt.Errorf("metric id is required")
	}
	rows := []ComparisonRow{}
	baselineValue := 0.0
	baselineSet := false
	for _, c := range result.Cases {
		value, ok := findMetric(c, metricID)
		if !ok {
			return nil, fmt.Errorf("metric %q not found in case %s", metricID, c.CaseID)
		}
		if baselineCase == "" || c.CaseID == baselineCase {
			if !baselineSet {
				baselineCase = c.CaseID
				baselineValue = value
				baselineSet = true
			}
		}
		rows = append(rows, ComparisonRow{CaseID: c.CaseID, RunID: c.RunID, Values: c.Values, MetricValue: value})
	}
	if !baselineSet {
		return nil, fmt.Errorf("baseline case %q not found", baselineCase)
	}
	values := make([]float64, 0, len(rows))
	for i := range rows {
		rows[i].Delta = rows[i].MetricValue - baselineValue
		if baselineValue != 0 {
			rows[i].Ratio = rows[i].MetricValue / baselineValue
			if lowerIsBetter {
				rows[i].Improvement = baselineValue / rows[i].MetricValue
			} else {
				rows[i].Improvement = rows[i].MetricValue / baselineValue
			}
		}
		values = append(values, rows[i].MetricValue)
	}
	return &MetricComparison{MetricID: metricID, BaselineCase: baselineCase, Rows: rows, Reductions: Reductions(values)}, nil
}

func Reductions(values []float64) map[string]float64 {
	if len(values) == 0 {
		return map[string]float64{"count": 0}
	}
	minV := math.Inf(1)
	maxV := math.Inf(-1)
	sum := 0.0
	for _, value := range values {
		if value < minV {
			minV = value
		}
		if value > maxV {
			maxV = value
		}
		sum += value
	}
	return map[string]float64{"count": float64(len(values)), "min": minV, "max": maxV, "mean": sum / float64(len(values))}
}

func findMetric(summary sweeps.RunSummary, metricID string) (float64, bool) {
	for _, metric := range summary.Metrics {
		if metric.ID != metricID {
			continue
		}
		switch v := metric.Value.(type) {
		case int:
			return float64(v), true
		case int64:
			return float64(v), true
		case float64:
			return v, true
		case float32:
			return float64(v), true
		case jsonNumber:
			f, _ := v.Float64()
			return f, true
		default:
			return 0, false
		}
	}
	return 0, false
}

type jsonNumber interface{ Float64() (float64, error) }
