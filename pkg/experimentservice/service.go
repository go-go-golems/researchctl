// Package experimentservice schedules experiment plans over the authoritative laboratory.
package experimentservice

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/go-go-golems/researchctl/pkg/experimentplan"
	"github.com/go-go-golems/researchctl/pkg/lab"
)

type Laboratory interface {
	Execute(context.Context, lab.SpecificationRecord, string, string, lab.Runner, lab.ExecuteOptions) (*lab.ExecutionResult, error)
	FindPlanRun(context.Context, string, int64) (*experimentplan.ExistingRun, error)
	ArtifactRoot() string
}

type Options struct {
	MaxAttempts int
	Timeout     time.Duration
	Environment json.RawMessage
}

type ItemResult struct {
	Ordinal         int                  `json:"ordinal" yaml:"ordinal"`
	CaseID          string               `json:"caseId" yaml:"caseId"`
	SpecificationID string               `json:"specificationId" yaml:"specificationId"`
	ReplicateIndex  int64                `json:"replicateIndex" yaml:"replicateIndex"`
	Disposition     string               `json:"disposition" yaml:"disposition"`
	RunID           string               `json:"runId,omitempty" yaml:"runId,omitempty"`
	Status          string               `json:"status" yaml:"status"`
	AttemptCount    int                  `json:"attemptCount" yaml:"attemptCount"`
	Execution       *lab.ExecutionResult `json:"execution,omitempty" yaml:"execution,omitempty"`
	Error           string               `json:"error,omitempty" yaml:"error,omitempty"`
}

type Result struct {
	SchemaVersion string       `json:"schemaVersion" yaml:"schemaVersion"`
	PlanID        string       `json:"planId" yaml:"planId"`
	PlanDigest    string       `json:"planDigest" yaml:"planDigest"`
	PlanArtifact  string       `json:"planArtifact" yaml:"planArtifact"`
	Scheduled     int          `json:"scheduled" yaml:"scheduled"`
	Executed      int          `json:"executed" yaml:"executed"`
	Resumed       int          `json:"resumed" yaml:"resumed"`
	Failed        int          `json:"failed" yaml:"failed"`
	Items         []ItemResult `json:"items" yaml:"items"`
}

type Status struct {
	SchemaVersion string       `json:"schemaVersion" yaml:"schemaVersion"`
	PlanID        string       `json:"planId" yaml:"planId"`
	PlanDigest    string       `json:"planDigest" yaml:"planDigest"`
	Desired       int          `json:"desired" yaml:"desired"`
	Pending       int          `json:"pending" yaml:"pending"`
	Active        int          `json:"active" yaml:"active"`
	Terminal      int          `json:"terminal" yaml:"terminal"`
	Items         []ItemResult `json:"items" yaml:"items"`
}

func Execute(ctx context.Context, laboratory Laboratory, projectID string, plan experimentplan.ExperimentPlan, runner lab.Runner, options Options) (*Result, error) {
	if laboratory == nil || runner == nil {
		return nil, fmt.Errorf("laboratory and runner are required")
	}
	normalized, err := experimentplan.Normalize(plan)
	if err != nil {
		return nil, err
	}
	canonical, digest, err := experimentplan.Canonical(normalized)
	if err != nil {
		return nil, err
	}
	artifact, err := persistPlan(laboratory.ArtifactRoot(), digest, canonical)
	if err != nil {
		return nil, err
	}
	schedule, err := experimentplan.Expand(normalized)
	if err != nil {
		return nil, err
	}
	attemptEnvironment, err := withPlanProvenance(options.Environment, normalized.ID, digest, artifact)
	if err != nil {
		return nil, err
	}
	result := &Result{SchemaVersion: "researchctl-experiment-plan-result/v1", PlanID: normalized.ID, PlanDigest: digest, PlanArtifact: artifact, Scheduled: len(schedule), Items: make([]ItemResult, len(schedule))}
	var pending []experimentplan.DesiredRun
	for index, desired := range schedule {
		existing, lookupErr := laboratory.FindPlanRun(ctx, desired.SpecificationID, desired.ReplicateIndex)
		if lookupErr != nil {
			return nil, lookupErr
		}
		if existing == nil {
			pending = append(pending, desired)
			continue
		}
		if existing.ProjectID != projectID || existing.ExperimentID != normalized.ExperimentID {
			return nil, fmt.Errorf("specification %s replicate %d already belongs to project %s experiment %s", desired.SpecificationID, desired.ReplicateIndex, existing.ProjectID, existing.ExperimentID)
		}
		if existing.Status == "active" {
			return nil, fmt.Errorf("specification %s replicate %d has active run %s; explicit recovery is required", desired.SpecificationID, desired.ReplicateIndex, existing.RunID)
		}
		result.Items[index] = ItemResult{Ordinal: desired.Ordinal, CaseID: desired.CaseID, SpecificationID: desired.SpecificationID, ReplicateIndex: desired.ReplicateIndex, Disposition: "resumed", RunID: existing.RunID, Status: existing.Status, AttemptCount: existing.AttemptCount}
		result.Resumed++
	}
	if len(pending) == 0 {
		return result, nil
	}

	executionCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	jobs := make(chan experimentplan.DesiredRun)
	var group sync.WaitGroup
	var lock sync.Mutex
	var executionErrors []error
	for _, desired := range pending {
		result.Items[desired.Ordinal-1] = itemFromDesired(desired, "not-started", "pending", nil)
	}
	worker := func() {
		defer group.Done()
		for desired := range jobs {
			if executionCtx.Err() != nil {
				return
			}
			execution, executeErr := laboratory.Execute(executionCtx, desired.Specification, projectID, normalized.ExperimentID, runner, lab.ExecuteOptions{Run: lab.RunOptions{ReplicateIndex: desired.ReplicateIndex}, MaxAttempts: options.MaxAttempts, Timeout: options.Timeout, Environment: attemptEnvironment})
			item := itemFromDesired(desired, "executed", "failed", executeErr)
			if execution != nil {
				item.Execution = execution
				item.RunID = execution.RunID
				item.Status = execution.Status
				item.AttemptCount = len(execution.Attempts)
			}
			lock.Lock()
			result.Items[desired.Ordinal-1] = item
			result.Executed++
			if executeErr != nil {
				result.Failed++
				executionErrors = append(executionErrors, fmt.Errorf("case %s replicate %d: %w", desired.CaseID, desired.ReplicateIndex, executeErr))
				if normalized.Execution.FailFast {
					cancel()
				}
			}
			lock.Unlock()
		}
	}
	workerCount := normalized.Execution.MaxConcurrent
	if workerCount > len(pending) {
		workerCount = len(pending)
	}
	group.Add(workerCount)
	for index := 0; index < workerCount; index++ {
		go worker()
	}
feed:
	for _, desired := range pending {
		select {
		case jobs <- desired:
		case <-executionCtx.Done():
			break feed
		}
	}
	close(jobs)
	group.Wait()
	if len(executionErrors) > 0 {
		return result, errors.Join(executionErrors...)
	}
	return result, nil
}

func Inspect(ctx context.Context, laboratory Laboratory, projectID string, plan experimentplan.ExperimentPlan) (*Status, error) {
	normalized, err := experimentplan.Normalize(plan)
	if err != nil {
		return nil, err
	}
	_, digest, err := experimentplan.Canonical(normalized)
	if err != nil {
		return nil, err
	}
	schedule, err := experimentplan.Expand(normalized)
	if err != nil {
		return nil, err
	}
	status := &Status{SchemaVersion: "researchctl-experiment-plan-status/v1", PlanID: normalized.ID, PlanDigest: digest, Desired: len(schedule), Items: make([]ItemResult, len(schedule))}
	for index, desired := range schedule {
		existing, lookupErr := laboratory.FindPlanRun(ctx, desired.SpecificationID, desired.ReplicateIndex)
		if lookupErr != nil {
			return nil, lookupErr
		}
		item := itemFromDesired(desired, "pending", "pending", nil)
		if existing == nil {
			status.Pending++
		} else {
			if existing.ProjectID != projectID || existing.ExperimentID != normalized.ExperimentID {
				item.Disposition = "conflict"
				item.Status = existing.Status
				item.Error = fmt.Sprintf("belongs to project %s experiment %s", existing.ProjectID, existing.ExperimentID)
			} else {
				item.Disposition = "existing"
				item.Status = existing.Status
			}
			item.RunID = existing.RunID
			item.AttemptCount = existing.AttemptCount
			if existing.Status == "active" {
				status.Active++
			} else {
				status.Terminal++
			}
		}
		status.Items[index] = item
	}
	return status, nil
}

func withPlanProvenance(environment json.RawMessage, planID, planDigest, planArtifact string) (json.RawMessage, error) {
	values := map[string]json.RawMessage{}
	if len(bytes.TrimSpace(environment)) > 0 {
		if err := json.Unmarshal(environment, &values); err != nil {
			return nil, fmt.Errorf("experiment environment must be a JSON object: %w", err)
		}
		if values == nil {
			return nil, fmt.Errorf("experiment environment must be a JSON object")
		}
	}
	const key = "researchctlExperimentPlan"
	if _, exists := values[key]; exists {
		return nil, fmt.Errorf("experiment environment field %q is reserved", key)
	}
	provenance, err := json.Marshal(map[string]string{
		"schemaVersion": "researchctl-experiment-plan-provenance/v1",
		"planId":        planID,
		"planDigest":    planDigest,
		"planArtifact":  planArtifact,
	})
	if err != nil {
		return nil, err
	}
	values[key] = provenance
	payload, err := json.Marshal(values)
	if err != nil {
		return nil, err
	}
	return payload, nil
}

func itemFromDesired(desired experimentplan.DesiredRun, disposition, status string, err error) ItemResult {
	item := ItemResult{Ordinal: desired.Ordinal, CaseID: desired.CaseID, SpecificationID: desired.SpecificationID, ReplicateIndex: desired.ReplicateIndex, Disposition: disposition, Status: status}
	if err != nil {
		item.Error = err.Error()
	}
	return item
}

func persistPlan(root, digest string, canonical []byte) (string, error) {
	if root == "" {
		return "", fmt.Errorf("laboratory artifact root is required")
	}
	name := digest[len("sha256:"):] + ".json"
	relative := filepath.ToSlash(filepath.Join("experiment-plans", name))
	path := filepath.Join(root, filepath.FromSlash(relative))
	if existing, err := os.ReadFile(path); err == nil {
		if !bytes.Equal(existing, canonical) {
			return "", fmt.Errorf("plan artifact digest collision at %s", relative)
		}
		return relative, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".plan-*.tmp")
	if err != nil {
		return "", err
	}
	temporaryName := temporary.Name()
	defer func() { _ = os.Remove(temporaryName) }()
	if err := temporary.Chmod(0o644); err != nil {
		_ = temporary.Close()
		return "", err
	}
	if _, err := temporary.Write(canonical); err != nil {
		_ = temporary.Close()
		return "", err
	}
	if err := temporary.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(temporaryName, path); err != nil {
		return "", err
	}
	return relative, nil
}
