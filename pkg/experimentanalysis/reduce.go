package experimentanalysis

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

type group struct {
	values map[string]any
	runs   []Run
}

func Analyze(dataset Dataset, spec Spec, sourceDigest string) (Result, error) {
	if err := ValidateSpec(spec); err != nil {
		return Result{}, err
	}
	groups := map[string]*group{}
	for _, run := range dataset.Runs {
		values := map[string]any{}
		for _, path := range spec.GroupBy {
			value, ok := lookup(run.Factors, path)
			if !ok {
				return Result{}, fmt.Errorf("run %s missing factor %s", run.RunID, path)
			}
			values[path] = value
		}
		keyBytes, err := lab.CanonicalJSON(values)
		if err != nil {
			return Result{}, err
		}
		key := string(keyBytes)
		if groups[key] == nil {
			groups[key] = &group{values: values}
		}
		groups[key].runs = append(groups[key].runs, run)
	}
	keys := make([]string, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	rows := make([]map[string]any, 0, len(keys))
	orderedGroups := make([]group, 0, len(keys))
	for _, key := range keys {
		current := *groups[key]
		row, err := reduceGroup(current, spec)
		if err != nil {
			return Result{}, err
		}
		rows = append(rows, row)
		orderedGroups = append(orderedGroups, current)
	}
	if err := applyComparisons(rows, orderedGroups, spec); err != nil {
		return Result{}, err
	}
	result := Result{SchemaVersion: ResultSchema, ID: spec.ID, DatasetDigest: dataset.Digest, SourceDigest: sourceDigest, RuntimeVersion: RuntimeVersion, Spec: spec, Rows: rows, Files: []OutputFile{}}
	digest, _, err := lab.ContentDigestJSON(result)
	if err != nil {
		return Result{}, err
	}
	result.Digest = digest
	return result, nil
}

func reduceGroup(current group, spec Spec) (map[string]any, error) {
	row := map[string]any{}
	for key, value := range current.values {
		row[key] = value
	}
	requested, failed, succeeded := len(current.runs), 0, 0
	for _, run := range current.runs {
		if run.Status == "succeeded" {
			succeeded++
		} else {
			failed++
		}
	}
	row["runsRequested"], row["runsSucceeded"], row["runsFailed"] = requested, succeeded, failed
	for _, reducer := range spec.Reducers {
		if reducer.Kind == "difference" || reducer.Kind == "percent-change" || reducer.Kind == "speedup" {
			continue
		}
		switch reducer.Kind {
		case "count":
			row[reducer.Name] = requested
		case "count-failed":
			row[reducer.Name] = failed
		case "ratio":
			n, _, err := metricValues(current.runs, reducer.Numerator, "", reducer.Scope, reducer.ScopePrefix, reducer.WithinRun)
			if err != nil {
				return nil, err
			}
			d, _, err := metricValues(current.runs, reducer.Denominator, "", reducer.Scope, reducer.ScopePrefix, reducer.WithinRun)
			if err != nil {
				return nil, err
			}
			den := sum(d)
			if den == 0 {
				row[reducer.Name] = nil
			} else {
				row[reducer.Name] = sum(n) / den
			}
		default:
			values, unit, err := metricValues(current.runs, reducer.Metric, reducer.RequiredUnit, reducer.Scope, reducer.ScopePrefix, reducer.WithinRun)
			if err != nil {
				return nil, fmt.Errorf("reducer %s: %w", reducer.Name, err)
			}
			missing := requested - len(values)
			summary := map[string]any{"n": len(values), "missing": missing, "coverage": float64(len(values)) / float64(max(requested, 1)), "unit": unit}
			sort.Float64s(values)
			switch reducer.Kind {
			case "count-missing":
				row[reducer.Name] = missing
				continue
			case "coverage":
				row[reducer.Name] = summary["coverage"]
				continue
			case "sum":
				summary["value"] = sum(values)
			case "mean":
				if len(values) > 0 {
					summary["value"] = meanFloat(values)
				} else {
					summary["value"] = nil
				}
			case "median":
				summary["value"] = quantile(values, .5)
			case "quantile":
				summary["value"] = quantile(values, reducer.Quantile)
				summary["quantile"] = reducer.Quantile
			case "min":
				if len(values) > 0 {
					summary["value"] = values[0]
				} else {
					summary["value"] = nil
				}
			case "max":
				if len(values) > 0 {
					summary["value"] = values[len(values)-1]
				} else {
					summary["value"] = nil
				}
			case "stddev":
				if len(values) > 1 {
					summary["value"] = sampleStddevFloat(values)
				} else {
					summary["value"] = nil
				}
			case "mean-ci":
				confidence := reducer.Confidence
				if confidence == 0 {
					confidence = .95
				}
				if confidence != .95 {
					return nil, fmt.Errorf("only 0.95 confidence is supported")
				}
				if len(values) == 0 {
					summary["mean"] = nil
				} else {
					summary["mean"] = meanFloat(values)
				}
				summary["confidence"] = confidence
				summary["sampleUnit"] = "run"
				if len(values) < 2 {
					summary["low"], summary["high"] = nil, nil
				} else {
					m := meanFloat(values)
					margin := tCritical95(len(values)-1) * sampleStddevFloat(values) / math.Sqrt(float64(len(values)))
					summary["low"], summary["high"] = m-margin, m+margin
				}
			}
			row[reducer.Name] = summary
		}
	}
	return row, nil
}

func applyComparisons(rows []map[string]any, groups []group, spec Spec) error {
	for _, reducer := range spec.Reducers {
		if reducer.Kind != "difference" && reducer.Kind != "percent-change" && reducer.Kind != "speedup" {
			continue
		}
		baselineIndex := -1
		for index, current := range groups {
			matches := true
			for key, expected := range reducer.Baseline {
				actual, ok := current.values[key]
				if !ok || fmt.Sprint(actual) != fmt.Sprint(expected) {
					matches = false
					break
				}
			}
			if matches {
				if baselineIndex >= 0 {
					return fmt.Errorf("comparison %s baseline is ambiguous", reducer.Name)
				}
				baselineIndex = index
			}
		}
		if baselineIndex < 0 {
			return fmt.Errorf("comparison %s baseline is missing", reducer.Name)
		}
		baselineValues, unit, err := metricValues(groups[baselineIndex].runs, reducer.Metric, reducer.RequiredUnit, reducer.Scope, reducer.ScopePrefix, reducer.WithinRun)
		if err != nil {
			return err
		}
		if len(baselineValues) == 0 {
			return fmt.Errorf("comparison %s baseline metric is missing", reducer.Name)
		}
		baseline := meanFloat(baselineValues)
		for index, current := range groups {
			values, currentUnit, err := metricValues(current.runs, reducer.Metric, reducer.RequiredUnit, reducer.Scope, reducer.ScopePrefix, reducer.WithinRun)
			if err != nil {
				return err
			}
			if currentUnit != unit {
				return fmt.Errorf("comparison %s mixes units", reducer.Name)
			}
			if len(values) == 0 {
				rows[index][reducer.Name] = nil
				continue
			}
			candidate := meanFloat(values)
			var value any
			switch reducer.Kind {
			case "difference":
				value = candidate - baseline
			case "percent-change":
				if baseline == 0 {
					value = nil
				} else {
					value = (candidate - baseline) / baseline * 100
				}
			case "speedup":
				if candidate == 0 {
					value = nil
				} else if reducer.Direction == "higher-is-better" {
					if baseline == 0 {
						value = nil
					} else {
						value = candidate / baseline
					}
				} else {
					value = baseline / candidate
				}
			}
			rows[index][reducer.Name] = map[string]any{"value": value, "unit": unit, "baseline": reducer.Baseline, "samplingUnit": "run"}
		}
	}
	return nil
}

func metricValues(runs []Run, name, requiredUnit, scope, scopePrefix, withinRun string) ([]float64, string, error) {
	values := []float64{}
	unit := ""
	for _, run := range runs {
		if run.SelectedAttempt == nil {
			continue
		}
		current := []float64{}
		for _, metric := range run.SelectedAttempt.Metrics {
			if metric.Name != name || scope != "" && metric.Scope != scope || scopePrefix != "" && !strings.HasPrefix(metric.Scope, scopePrefix) {
				continue
			}
			if metric.Numeric == nil {
				continue
			}
			if unit == "" {
				unit = metric.Unit
			} else if unit != metric.Unit {
				return nil, "", fmt.Errorf("metric %s mixes units %q and %q", name, unit, metric.Unit)
			}
			current = append(current, *metric.Numeric)
		}
		if len(current) == 0 {
			continue
		}
		if len(current) == 1 {
			values = append(values, current[0])
			continue
		}
		switch withinRun {
		case "mean":
			values = append(values, meanFloat(current))
		case "sum":
			values = append(values, sum(current))
		case "min":
			sort.Float64s(current)
			values = append(values, current[0])
		case "max":
			sort.Float64s(current)
			values = append(values, current[len(current)-1])
		default:
			return nil, "", fmt.Errorf("run %s has ambiguous metric %s; declare scope or withinRun", run.RunID, name)
		}
	}
	if requiredUnit != "" && unit != requiredUnit {
		return nil, "", fmt.Errorf("metric %s unit %q does not equal %q", name, unit, requiredUnit)
	}
	return values, unit, nil
}
func lookup(values map[string]any, path string) (any, bool) {
	var current any = values
	for _, part := range strings.Split(strings.TrimPrefix(path, "factors."), ".") {
		object, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		current, ok = object[part]
		if !ok {
			return nil, false
		}
	}
	return current, true
}
func sum(values []float64) float64 {
	v := 0.
	for _, x := range values {
		v += x
	}
	return v
}
func meanFloat(v []float64) float64 { return sum(v) / float64(len(v)) }
func quantile(v []float64, p float64) any {
	if len(v) == 0 {
		return nil
	}
	if len(v) == 1 {
		return v[0]
	}
	x := p * float64(len(v)-1)
	lo := int(math.Floor(x))
	hi := int(math.Ceil(x))
	return v[lo] + (v[hi]-v[lo])*(x-float64(lo))
}
func sampleStddevFloat(v []float64) float64 {
	m := sum(v) / float64(len(v))
	s := 0.
	for _, x := range v {
		s += (x - m) * (x - m)
	}
	return math.Sqrt(s / float64(len(v)-1))
}
func tCritical95(df int) float64 {
	table := []float64{0, 12.706, 4.303, 3.182, 2.776, 2.571, 2.447, 2.365, 2.306, 2.262, 2.228, 2.201, 2.179, 2.16, 2.145, 2.131, 2.12, 2.11, 2.101, 2.093, 2.086, 2.08, 2.074, 2.069, 2.064, 2.06, 2.056, 2.052, 2.048, 2.045, 2.042}
	if df < len(table) {
		return table[df]
	}
	return 1.96
}
