package rules

import (
	"fmt"
	"slices"
	"strings"

	"github.com/go-go-golems/researchctl/pkg/research/graph"
	"github.com/go-go-golems/researchctl/pkg/research/plugin"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
	"github.com/go-go-golems/researchctl/pkg/research/validate"
)

type Result struct {
	EntityID spec.ID                `json:"entityId" yaml:"entityId"`
	OK       bool                   `json:"ok" yaml:"ok"`
	Findings []plugin.ReviewFinding `json:"findings" yaml:"findings"`
}

func DefaultRegistry() *plugin.Registry {
	r := plugin.NewRegistry()
	must(r.RegisterReviewRule(doneExperimentRule{}))
	must(r.RegisterReviewRule(acceptedDecisionRule{}))
	must(r.RegisterReviewRule(resolvedHypothesisRule{}))
	return r
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func CheckEntity(project *spec.ResearchProjectSpec, entityID spec.ID, registry *plugin.Registry) (Result, error) {
	if registry == nil {
		registry = DefaultRegistry()
	}
	structural := validate.ValidateProject(project)
	if !structural.OK() {
		return Result{EntityID: entityID, OK: false}, fmt.Errorf("project structural validation failed with %d issue(s)", len(structural.Issues))
	}
	idx := graph.NewIndex(project)
	node, ok := idx.Find(entityID)
	if !ok {
		return Result{EntityID: entityID, OK: false}, fmt.Errorf("entity %q not found", entityID)
	}
	result := Result{EntityID: entityID, OK: true}
	for _, rule := range project.ReviewRules {
		if !ruleApplies(rule, node) {
			continue
		}
		rr, ok := registry.ReviewRule(rule.Type)
		if !ok {
			result.Findings = append(result.Findings, plugin.ReviewFinding{Severity: "warning", RuleID: rule.ID, RuleType: rule.Type, EntityID: entityID, Path: node.Path, Message: fmt.Sprintf("review rule type %q is not registered", rule.Type), Hint: "Install or register the plugin that provides this rule type."})
			continue
		}
		result.Findings = append(result.Findings, rr.Check(plugin.ReviewContext{Project: project, Index: idx, Entity: node}, rule)...)
	}
	for _, f := range result.Findings {
		if f.Severity == "error" {
			result.OK = false
			break
		}
	}
	return result, nil
}

func ruleApplies(rule spec.ReviewRuleSpec, node graph.Node) bool {
	if len(rule.AppliesTo) == 0 {
		return true
	}
	kind := string(node.Kind)
	id := string(node.ID)
	for _, target := range rule.AppliesTo {
		t := strings.TrimSpace(target)
		if t == "*" || t == kind || t == id {
			return true
		}
	}
	return false
}

type doneExperimentRule struct{}

func (doneExperimentRule) Type() string { return "done-experiment" }
func (doneExperimentRule) Check(ctx plugin.ReviewContext, rule spec.ReviewRuleSpec) []plugin.ReviewFinding {
	e, ok := ctx.Entity.Source.(*spec.ExperimentSpec)
	if !ok {
		return nil
	}
	var out []plugin.ReviewFinding
	if e.Status != spec.StatusDone {
		out = append(out, finding(rule, ctx.Entity, fmt.Sprintf("experiment must be done, got %q", e.Status), "Set experiments[].status to done only after the runbook, artifacts, and metrics are complete."))
	}
	if len(e.Hypotheses) == 0 {
		out = append(out, finding(rule, ctx.Entity, "experiment is not linked to any hypothesis", "Add hypotheses to make the completion gate traceable."))
	}
	if len(e.SuccessCriteria) == 0 {
		out = append(out, finding(rule, ctx.Entity, "experiment has no success criteria", "Add successCriteria that describe what done means."))
	}
	for _, a := range e.ExpectedArtifacts {
		if a.Required && strings.TrimSpace(a.Type) == "" {
			out = append(out, finding(rule, ctx.Entity, "required artifact has no type", "Name each required expected artifact."))
		}
	}
	for _, m := range e.Metrics {
		if m.Required && strings.TrimSpace(m.Name) == "" {
			out = append(out, finding(rule, ctx.Entity, "required metric has no name", "Name each required metric."))
		}
	}
	if hasManifestEvidence(ctx.Project, e) && !manifestCoversRequiredMetrics(ctx.Project, e) {
		out = append(out, finding(rule, ctx.Entity, "manifest-backed evidence does not cover all required metrics", "Ensure the run manifest includes every metric marked required on the experiment."))
	}
	return out
}

type acceptedDecisionRule struct{}

func (acceptedDecisionRule) Type() string { return "accepted-decision" }
func (acceptedDecisionRule) Check(ctx plugin.ReviewContext, rule spec.ReviewRuleSpec) []plugin.ReviewFinding {
	d, ok := ctx.Entity.Source.(*spec.DecisionSpec)
	if !ok {
		return nil
	}
	var out []plugin.ReviewFinding
	if d.Status != spec.DecisionAccepted {
		out = append(out, finding(rule, ctx.Entity, fmt.Sprintf("decision must be accepted, got %q", d.Status), "Set decisions[].status to accepted when the decision is approved."))
	}
	if strings.TrimSpace(d.Conclusion) == "" {
		out = append(out, finding(rule, ctx.Entity, "accepted decision needs a conclusion", "Write the decision outcome in conclusion."))
	}
	if len(d.Evidence) == 0 {
		out = append(out, finding(rule, ctx.Entity, "accepted decision needs evidence", "Link at least one evidence id."))
	}
	return out
}

type resolvedHypothesisRule struct{}

func (resolvedHypothesisRule) Type() string { return "resolved-hypothesis" }
func (resolvedHypothesisRule) Check(ctx plugin.ReviewContext, rule spec.ReviewRuleSpec) []plugin.ReviewFinding {
	h, ok := ctx.Entity.Source.(*spec.HypothesisSpec)
	if !ok {
		return nil
	}
	var out []plugin.ReviewFinding
	allowed := []spec.HypothesisStatus{spec.HypothesisSupported, spec.HypothesisRejected}
	if !slices.Contains(allowed, h.Status) {
		out = append(out, finding(rule, ctx.Entity, fmt.Sprintf("hypothesis must be supported or rejected, got %q", h.Status), "Resolve the hypothesis after reviewing linked evidence."))
	}
	if len(h.Evidence) == 0 {
		out = append(out, finding(rule, ctx.Entity, "resolved hypothesis needs evidence", "Link evidence that supports or rejects the claim."))
	}
	if h.Confidence == spec.ConfidenceUnknown {
		out = append(out, finding(rule, ctx.Entity, "resolved hypothesis confidence is unknown", "Set confidence to low, medium, or high."))
	}
	return out
}

func hasManifestEvidence(project *spec.ResearchProjectSpec, experiment *spec.ExperimentSpec) bool {
	for _, evidence := range project.Evidence {
		if evidence.Kind == "codesign_run_manifest" && overlaps(evidence.Supports, experiment.Hypotheses) {
			return true
		}
	}
	return false
}

func manifestCoversRequiredMetrics(project *spec.ResearchProjectSpec, experiment *spec.ExperimentSpec) bool {
	required := map[string]bool{}
	for _, metric := range experiment.Metrics {
		if metric.Required && strings.TrimSpace(metric.Name) != "" {
			required[metric.Name] = false
		}
	}
	if len(required) == 0 {
		return true
	}
	for _, evidence := range project.Evidence {
		if evidence.Kind != "codesign_run_manifest" || !overlaps(evidence.Supports, experiment.Hypotheses) {
			continue
		}
		for _, metric := range metadataMetrics(evidence.Metadata["metrics"]) {
			if _, ok := required[metric]; ok {
				required[metric] = true
			}
		}
	}
	for _, ok := range required {
		if !ok {
			return false
		}
	}
	return true
}

func metadataMetrics(v any) []string {
	items, ok := v.([]any)
	if !ok {
		return nil
	}
	out := []string{}
	for _, item := range items {
		var m map[string]any
		switch x := item.(type) {
		case map[string]any:
			m = x
		case spec.JsonObject:
			m = map[string]any(x)
		default:
			continue
		}
		id, _ := m["id"].(string)
		if id != "" {
			out = append(out, id)
		}
	}
	return out
}

func overlaps(a, b []spec.ID) bool {
	set := map[spec.ID]bool{}
	for _, id := range a {
		set[id] = true
	}
	for _, id := range b {
		if set[id] {
			return true
		}
	}
	return false
}

func finding(rule spec.ReviewRuleSpec, node graph.Node, msg, hint string) plugin.ReviewFinding {
	return plugin.ReviewFinding{Severity: "error", RuleID: rule.ID, RuleType: rule.Type, EntityID: node.ID, Path: node.Path, Message: msg, Hint: hint}
}
