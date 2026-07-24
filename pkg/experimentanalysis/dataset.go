package experimentanalysis

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

// BuildDataset creates a deterministic read-only snapshot from terminal run exports.
func BuildDataset(projectID, experimentID string, exports []lab.RunExport) (Dataset, error) {
	if projectID == "" || experimentID == "" {
		return Dataset{}, fmt.Errorf("project and experiment IDs are required")
	}
	runs := make([]Run, 0, len(exports))
	for _, exported := range exports {
		factors := map[string]any{}
		if len(exported.Specification.CanonicalIdentity.Factors) > 0 {
			decoder := json.Unmarshal(exported.Specification.CanonicalIdentity.Factors, &factors)
			if decoder != nil {
				return Dataset{}, fmt.Errorf("run %s factors: %w", exported.Run.ID, decoder)
			}
		}
		caseID := exported.Specification.Labels["caseId"]
		if caseID == "" {
			caseID = exported.Specification.ID
		}
		run := Run{RunID: exported.Run.ID, SpecificationID: exported.Specification.ID, CaseID: caseID, ReplicateIndex: exported.Run.ReplicateIndex, Factors: factors, Status: exported.RunSummary.Status}
		if exported.RunSummary.SelectedAttemptID != nil {
			for _, candidate := range exported.Attempts {
				if candidate.ID == *exported.RunSummary.SelectedAttemptID {
					run.SelectedAttempt = convertAttempt(candidate)
					break
				}
			}
			if run.SelectedAttempt == nil {
				return Dataset{}, fmt.Errorf("run %s selected attempt %s is absent", run.RunID, *exported.RunSummary.SelectedAttemptID)
			}
		}
		runs = append(runs, run)
	}
	sort.Slice(runs, func(i, j int) bool {
		if runs[i].CaseID != runs[j].CaseID {
			return runs[i].CaseID < runs[j].CaseID
		}
		if runs[i].ReplicateIndex != runs[j].ReplicateIndex {
			return runs[i].ReplicateIndex < runs[j].ReplicateIndex
		}
		return runs[i].RunID < runs[j].RunID
	})
	dataset := Dataset{SchemaVersion: DatasetSchema, ProjectID: projectID, ExperimentID: experimentID, Runs: runs}
	canonical, err := lab.CanonicalJSON(dataset)
	if err != nil {
		return Dataset{}, err
	}
	if len(canonical) > 16<<20 {
		return Dataset{}, fmt.Errorf("analysis dataset exceeds 16 MiB")
	}
	digest, _, err := lab.ContentDigestJSON(dataset)
	if err != nil {
		return Dataset{}, err
	}
	dataset.Digest = digest
	return dataset, nil
}

// SelectMetrics narrows publication to names explicitly referenced by the analysis.
func SelectMetrics(dataset Dataset, spec Spec) (Dataset, error) {
	allowed := map[string]bool{}
	for _, reducer := range spec.Reducers {
		for _, name := range []string{reducer.Metric, reducer.Numerator, reducer.Denominator} {
			if name != "" {
				allowed[name] = true
			}
		}
	}
	for runIndex := range dataset.Runs {
		attempt := dataset.Runs[runIndex].SelectedAttempt
		if attempt == nil {
			continue
		}
		selected := make([]Metric, 0, len(attempt.Metrics))
		for _, metric := range attempt.Metrics {
			if !allowed[metric.Name] {
				continue
			}
			if len(metric.Value) > 64<<10 {
				return Dataset{}, fmt.Errorf("metric %s exceeds 64 KiB", metric.Name)
			}
			selected = append(selected, metric)
		}
		attempt.Metrics = selected
	}
	dataset.Digest = ""
	canonical, err := lab.CanonicalJSON(dataset)
	if err != nil {
		return Dataset{}, err
	}
	if len(canonical) > 16<<20 {
		return Dataset{}, fmt.Errorf("selected analysis dataset exceeds 16 MiB")
	}
	digest, _, err := lab.ContentDigestJSON(dataset)
	if err != nil {
		return Dataset{}, err
	}
	dataset.Digest = digest
	return dataset, nil
}

func convertAttempt(source lab.AttemptRecord) *Attempt {
	metrics := make([]Metric, 0, len(source.Metrics))
	superseded := map[int64]bool{}
	for _, metric := range source.Metrics {
		if metric.SupersedesOrdinal != nil {
			superseded[*metric.SupersedesOrdinal] = true
		}
	}
	for _, metric := range source.Metrics {
		if superseded[metric.Ordinal] {
			continue
		}
		metrics = append(metrics, Metric{Name: metric.Name, Scope: metric.Scope, ValueKind: metric.ValueKind, Value: metric.Value, Numeric: metric.NumericProjection, Text: metric.TextProjection, Unit: metric.Unit})
	}
	sort.Slice(metrics, func(i, j int) bool {
		if metrics[i].Name != metrics[j].Name {
			return metrics[i].Name < metrics[j].Name
		}
		return metrics[i].Scope < metrics[j].Scope
	})
	return &Attempt{ID: source.ID, Index: source.Index, Metrics: metrics, Artifacts: len(source.Artifacts), Traces: len(source.Traces)}
}
