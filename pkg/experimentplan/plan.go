package experimentplan

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"regexp"
	"sort"
	"strings"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

var planIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

func Decode(reader io.Reader) (*ExperimentPlan, error) {
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	var plan ExperimentPlan
	if err := decoder.Decode(&plan); err != nil {
		return nil, fmt.Errorf("decode experiment plan: %w", err)
	}
	if err := ensureEOF(decoder); err != nil {
		return nil, err
	}
	normalized, err := Normalize(plan)
	if err != nil {
		return nil, err
	}
	return &normalized, nil
}

func DecodeBytes(payload []byte) (*ExperimentPlan, error) { return Decode(bytes.NewReader(payload)) }

func ensureEOF(decoder *json.Decoder) error {
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("decode experiment plan: multiple JSON values")
		}
		return fmt.Errorf("decode experiment plan: %w", err)
	}
	return nil
}

func Normalize(input ExperimentPlan) (ExperimentPlan, error) {
	plan := input
	if plan.SchemaVersion == "" {
		plan.SchemaVersion = SchemaVersion
	}
	if plan.Ordering.Strategy == "" {
		plan.Ordering.Strategy = OrderingDeclared
	}
	if plan.Execution.MaxConcurrent == 0 {
		plan.Execution.MaxConcurrent = 1
	}
	if plan.Cases == nil {
		plan.Cases = []ExperimentCase{}
	}
	for index := range plan.Cases {
		current := &plan.Cases[index]
		factors, err := canonicalObject(current.Factors)
		if err != nil {
			return ExperimentPlan{}, fmt.Errorf("cases[%d].factors: %w", index, err)
		}
		current.Factors = factors
		identityFactors, err := canonicalObject(current.Specification.CanonicalIdentity.Factors)
		if err != nil {
			return ExperimentPlan{}, fmt.Errorf("cases[%d].specification.canonicalIdentity.factors: %w", index, err)
		}
		current.Specification.CanonicalIdentity.Factors = identityFactors
		if current.Specification.Provenance == nil {
			current.Specification.Provenance = json.RawMessage(`{}`)
		} else {
			provenance, err := canonicalObject(current.Specification.Provenance)
			if err != nil {
				return ExperimentPlan{}, fmt.Errorf("cases[%d].specification.provenance: %w", index, err)
			}
			current.Specification.Provenance = provenance
		}
		if current.Specification.Labels == nil {
			current.Specification.Labels = map[string]string{}
		}
		specificationID, _, err := lab.ExecutionID(current.Specification.CanonicalIdentity)
		if err == nil {
			if current.Specification.ID == "" {
				current.Specification.ID = specificationID
			}
			if current.Specification.IdentityScheme == "" {
				current.Specification.IdentityScheme = lab.ExecutionIdentityScheme
			}
		}
	}
	if issues := Validate(plan); len(issues) > 0 {
		return ExperimentPlan{}, ValidationErrors(issues)
	}
	return plan, nil
}

func Validate(plan ExperimentPlan) []Issue {
	var issues []Issue
	add := func(code, path, message string) {
		issues = append(issues, Issue{Code: code, Path: path, Message: message})
	}
	if plan.SchemaVersion != SchemaVersion {
		add("EXPERIMENT_PLAN_SCHEMA", "schemaVersion", fmt.Sprintf("expected %q", SchemaVersion))
	}
	if !planIDPattern.MatchString(plan.ID) {
		add("EXPERIMENT_PLAN_ID", "id", "must be 1-128 characters using letters, digits, dot, underscore, or hyphen")
	}
	if strings.TrimSpace(plan.ExperimentID) == "" {
		add("EXPERIMENT_PLAN_EXPERIMENT", "experimentId", "is required")
	}
	if len(plan.Cases) == 0 {
		add("EXPERIMENT_PLAN_CASES", "cases", "at least one case is required")
	}
	caseIDs := map[string]bool{}
	specificationIDs := map[string]string{}
	for index, current := range plan.Cases {
		path := fmt.Sprintf("cases[%d]", index)
		if !planIDPattern.MatchString(current.ID) {
			add("EXPERIMENT_PLAN_CASE_ID", path+".id", "must be a valid stable identifier")
		} else if caseIDs[current.ID] {
			add("EXPERIMENT_PLAN_DUPLICATE_CASE", path+".id", fmt.Sprintf("duplicates %q", current.ID))
		}
		caseIDs[current.ID] = true
		if current.Replicates < 1 {
			add("EXPERIMENT_PLAN_REPLICATES", path+".replicates", "must be >= 1")
		}
		if err := lab.ValidateExecutionIdentity(current.Specification.CanonicalIdentity); err != nil {
			add("EXPERIMENT_PLAN_SPEC_IDENTITY", path+".specification.canonicalIdentity", err.Error())
			continue
		}
		id, _, err := lab.ExecutionID(current.Specification.CanonicalIdentity)
		if err != nil {
			add("EXPERIMENT_PLAN_SPEC_IDENTITY", path+".specification.canonicalIdentity", err.Error())
			continue
		}
		if current.Specification.ID != "" && current.Specification.ID != id {
			add("EXPERIMENT_PLAN_SPEC_ID", path+".specification.id", fmt.Sprintf("expected %q", id))
		}
		if current.Specification.IdentityScheme != "" && current.Specification.IdentityScheme != lab.ExecutionIdentityScheme {
			add("EXPERIMENT_PLAN_SPEC_SCHEME", path+".specification.identityScheme", fmt.Sprintf("expected %q", lab.ExecutionIdentityScheme))
		}
		if strings.TrimSpace(current.Specification.DisplayName) == "" {
			add("EXPERIMENT_PLAN_SPEC_DISPLAY", path+".specification.displayName", "is required")
		}
		if previous, exists := specificationIDs[id]; exists {
			add("EXPERIMENT_PLAN_DUPLICATE_SPECIFICATION", path+".specification", fmt.Sprintf("has the same canonical identity as case %q", previous))
		} else {
			specificationIDs[id] = current.ID
		}
		caseFactors, caseErr := canonicalObject(current.Factors)
		specFactors, specErr := canonicalObject(current.Specification.CanonicalIdentity.Factors)
		if caseErr != nil {
			add("EXPERIMENT_PLAN_FACTORS", path+".factors", caseErr.Error())
		} else if specErr != nil {
			add("EXPERIMENT_PLAN_SPEC_FACTORS", path+".specification.canonicalIdentity.factors", specErr.Error())
		} else if !bytes.Equal(caseFactors, specFactors) {
			add("EXPERIMENT_PLAN_FACTOR_MISMATCH", path+".factors", "must equal specification canonical identity factors")
		}
	}
	switch plan.Ordering.Strategy {
	case OrderingDeclared, OrderingBlocked:
		if plan.Ordering.Seed != nil {
			add("EXPERIMENT_PLAN_ORDERING_SEED", "ordering.seed", "is only allowed for randomized ordering")
		}
	case OrderingRandomized:
		if plan.Ordering.Seed == nil {
			add("EXPERIMENT_PLAN_ORDERING_SEED", "ordering.seed", "randomized ordering requires an explicit seed")
		}
	default:
		add("EXPERIMENT_PLAN_ORDERING", "ordering.strategy", "must be declared, randomized, or blocked")
	}
	if plan.Execution.MaxConcurrent < 1 {
		add("EXPERIMENT_PLAN_CONCURRENCY", "execution.maxConcurrent", "must be >= 1")
	}
	return issues
}

type ValidationErrors []Issue

func (errors ValidationErrors) Error() string {
	parts := make([]string, len(errors))
	for index, issue := range errors {
		parts[index] = fmt.Sprintf("%s: %s: %s", issue.Code, issue.Path, issue.Message)
	}
	return strings.Join(parts, "; ")
}

func Canonical(plan ExperimentPlan) ([]byte, string, error) {
	normalized, err := Normalize(plan)
	if err != nil {
		return nil, "", err
	}
	payload, err := lab.CanonicalJSON(normalized)
	if err != nil {
		return nil, "", err
	}
	digest := sha256.Sum256(payload)
	return payload, "sha256:" + hex.EncodeToString(digest[:]), nil
}

func Expand(plan ExperimentPlan) ([]DesiredRun, error) {
	normalized, err := Normalize(plan)
	if err != nil {
		return nil, err
	}
	var desired []DesiredRun
	appendRun := func(current ExperimentCase, replicate int) {
		desired = append(desired, DesiredRun{CaseID: current.ID, SpecificationID: current.Specification.ID, Specification: current.Specification, Factors: current.Factors, ReplicateIndex: int64(replicate)})
	}
	if normalized.Ordering.Strategy == OrderingBlocked {
		maximum := 0
		for _, current := range normalized.Cases {
			if current.Replicates > maximum {
				maximum = current.Replicates
			}
		}
		for replicate := 1; replicate <= maximum; replicate++ {
			for _, current := range normalized.Cases {
				if replicate <= current.Replicates {
					appendRun(current, replicate)
				}
			}
		}
	} else {
		for _, current := range normalized.Cases {
			for replicate := 1; replicate <= current.Replicates; replicate++ {
				appendRun(current, replicate)
			}
		}
	}
	if normalized.Ordering.Strategy == OrderingRandomized {
		random := rand.New(rand.NewSource(*normalized.Ordering.Seed)) // #nosec G404 -- reproducible scientific ordering, not security.
		random.Shuffle(len(desired), func(left, right int) { desired[left], desired[right] = desired[right], desired[left] })
	}
	for index := range desired {
		desired[index].Ordinal = index + 1
	}
	return desired, nil
}

func Explain(plan ExperimentPlan) (map[string]any, error) {
	normalized, err := Normalize(plan)
	if err != nil {
		return nil, err
	}
	_, digest, err := Canonical(normalized)
	if err != nil {
		return nil, err
	}
	schedule, err := Expand(normalized)
	if err != nil {
		return nil, err
	}
	caseCounts := make([]map[string]any, len(normalized.Cases))
	for index, current := range normalized.Cases {
		caseCounts[index] = map[string]any{"id": current.ID, "specificationId": current.Specification.ID, "factors": json.RawMessage(current.Factors), "replicates": current.Replicates}
	}
	return map[string]any{"schemaVersion": SchemaVersion, "planId": normalized.ID, "planDigest": digest, "experimentId": normalized.ExperimentID, "ordering": normalized.Ordering, "execution": normalized.Execution, "caseCount": len(normalized.Cases), "runCount": len(schedule), "cases": caseCounts, "schedule": schedule}, nil
}

func canonicalObject(raw json.RawMessage) (json.RawMessage, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return json.RawMessage(`{}`), nil
	}
	var value map[string]any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return nil, fmt.Errorf("must be a JSON object: %w", err)
	}
	if err := ensureEOF(decoder); err != nil {
		return nil, fmt.Errorf("must contain one JSON object: %w", err)
	}
	if value == nil {
		return nil, fmt.Errorf("must be a JSON object")
	}
	payload, err := lab.CanonicalJSON(value)
	return json.RawMessage(payload), err
}

// SortedIssues makes validation output deterministic for callers aggregating issues.
func SortedIssues(issues []Issue) []Issue {
	result := append([]Issue(nil), issues...)
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Path == result[j].Path {
			return result[i].Code < result[j].Code
		}
		return result[i].Path < result[j].Path
	})
	return result
}
