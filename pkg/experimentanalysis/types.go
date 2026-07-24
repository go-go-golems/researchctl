// Package experimentanalysis builds immutable, domain-neutral experiment datasets
// and deterministic derived analysis artifacts.
package experimentanalysis

import "encoding/json"

const (
	DatasetSchema  = "researchctl-analysis-dataset/v1"
	SpecSchema     = "researchctl-analysis-spec/v1"
	ResultSchema   = "researchctl-analysis-result/v1"
	RuntimeVersion = "researchctl-experiment-analysis/v1"
)

type Dataset struct {
	SchemaVersion string `json:"schemaVersion"`
	ProjectID     string `json:"projectId"`
	ExperimentID  string `json:"experimentId"`
	Runs          []Run  `json:"runs"`
	Digest        string `json:"digest"`
}

type Run struct {
	RunID           string         `json:"runId"`
	SpecificationID string         `json:"specificationId"`
	CaseID          string         `json:"caseId"`
	ReplicateIndex  int64          `json:"replicateIndex"`
	Factors         map[string]any `json:"factors"`
	Status          string         `json:"status"`
	SelectedAttempt *Attempt       `json:"selectedAttempt"`
}

type Attempt struct {
	ID        string   `json:"id"`
	Index     int64    `json:"index"`
	Metrics   []Metric `json:"metrics"`
	Artifacts int      `json:"artifactCount"`
	Traces    int      `json:"traceCount"`
}

type Metric struct {
	Name      string          `json:"name"`
	Scope     string          `json:"scope,omitempty"`
	ValueKind string          `json:"valueKind"`
	Value     json.RawMessage `json:"value"`
	Numeric   *float64        `json:"numeric,omitempty"`
	Text      string          `json:"text,omitempty"`
	Unit      string          `json:"unit,omitempty"`
}

type Spec struct {
	SchemaVersion  string    `json:"schemaVersion"`
	ID             string    `json:"id"`
	Title          string    `json:"title,omitempty"`
	GroupBy        []string  `json:"groupBy"`
	Reducers       []Reducer `json:"reducers"`
	Charts         []Chart   `json:"charts,omitempty"`
	Interpretation string    `json:"interpretation,omitempty"`
}

type Reducer struct {
	Name         string         `json:"name"`
	Kind         string         `json:"kind"`
	Metric       string         `json:"metric,omitempty"`
	Scope        string         `json:"scope,omitempty"`
	ScopePrefix  string         `json:"scopePrefix,omitempty"`
	WithinRun    string         `json:"withinRun,omitempty"`
	Numerator    string         `json:"numerator,omitempty"`
	Denominator  string         `json:"denominator,omitempty"`
	Confidence   float64        `json:"confidence,omitempty"`
	Quantile     float64        `json:"quantile,omitempty"`
	Baseline     map[string]any `json:"baseline,omitempty"`
	Direction    string         `json:"direction,omitempty"`
	RequiredUnit string         `json:"requiredUnit,omitempty"`
}

type Chart struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	X      string `json:"x"`
	Y      string `json:"y"`
	Series string `json:"series,omitempty"`
}

type Result struct {
	SchemaVersion  string           `json:"schemaVersion"`
	ID             string           `json:"id"`
	DatasetDigest  string           `json:"datasetDigest"`
	SourceDigest   string           `json:"sourceDigest"`
	RuntimeVersion string           `json:"runtimeVersion"`
	Spec           Spec             `json:"spec"`
	Rows           []map[string]any `json:"rows"`
	Files          []OutputFile     `json:"files"`
	Digest         string           `json:"digest"`
}

type OutputFile struct {
	Path      string `json:"path"`
	Digest    string `json:"digest"`
	SizeBytes int64  `json:"sizeBytes"`
	MediaType string `json:"mediaType"`
}
