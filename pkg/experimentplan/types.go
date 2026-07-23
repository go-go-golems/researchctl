// Package experimentplan defines domain-neutral, data-only experiment plans.
package experimentplan

import (
	"encoding/json"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

const SchemaVersion = "researchctl-experiment-plan/v1"

const (
	OrderingDeclared   = "declared"
	OrderingRandomized = "randomized"
	OrderingBlocked    = "blocked"
)

type ExperimentPlan struct {
	SchemaVersion string           `json:"schemaVersion" yaml:"schemaVersion"`
	ID            string           `json:"id" yaml:"id"`
	ExperimentID  string           `json:"experimentId" yaml:"experimentId"`
	Cases         []ExperimentCase `json:"cases" yaml:"cases"`
	Ordering      OrderingPolicy   `json:"ordering" yaml:"ordering"`
	Execution     ExecutionPolicy  `json:"execution" yaml:"execution"`
}

type ExperimentCase struct {
	ID            string                  `json:"id" yaml:"id"`
	Specification lab.SpecificationRecord `json:"specification" yaml:"specification"`
	Factors       json.RawMessage         `json:"factors" yaml:"factors"`
	Replicates    int                     `json:"replicates" yaml:"replicates"`
}

type OrderingPolicy struct {
	Strategy string `json:"strategy" yaml:"strategy"`
	Seed     *int64 `json:"seed,omitempty" yaml:"seed,omitempty"`
}

type ExecutionPolicy struct {
	MaxConcurrent int  `json:"maxConcurrent" yaml:"maxConcurrent"`
	FailFast      bool `json:"failFast" yaml:"failFast"`
}

type DesiredRun struct {
	Ordinal         int                     `json:"ordinal" yaml:"ordinal"`
	CaseID          string                  `json:"caseId" yaml:"caseId"`
	SpecificationID string                  `json:"specificationId" yaml:"specificationId"`
	Specification   lab.SpecificationRecord `json:"specification" yaml:"specification"`
	Factors         json.RawMessage         `json:"factors" yaml:"factors"`
	ReplicateIndex  int64                   `json:"replicateIndex" yaml:"replicateIndex"`
}

type ExistingRun struct {
	RunID           string `json:"runId" yaml:"runId"`
	SpecificationID string `json:"specificationId" yaml:"specificationId"`
	ReplicateIndex  int64  `json:"replicateIndex" yaml:"replicateIndex"`
	ProjectID       string `json:"projectId" yaml:"projectId"`
	ExperimentID    string `json:"experimentId" yaml:"experimentId"`
	Status          string `json:"status" yaml:"status"`
	AttemptCount    int    `json:"attemptCount" yaml:"attemptCount"`
}

type Issue struct {
	Code    string `json:"code" yaml:"code"`
	Path    string `json:"path" yaml:"path"`
	Message string `json:"message" yaml:"message"`
}
