package validate

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/go-go-golems/researchctl/pkg/research/graph"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
)

var projectIDPattern = regexp.MustCompile(`^PRJ-[A-Z0-9][A-Z0-9._-]{2,63}$`)

var knownReviewRuleTypes = map[string]bool{
	"done-experiment":       true,
	"accepted-decision":     true,
	"resolved-hypothesis":   true,
	"custom-review-rule":    true,
	"custom-report-block":   true,
	"plugin-defined-review": true,
}

func ValidateProject(project *spec.ResearchProjectSpec) Result {
	var result Result
	if project == nil {
		result.Error("nil_project", "$", "", "project is nil")
		return result
	}
	idx := graph.NewIndex(project)
	validateRoot(&result, project)
	validateUniqueIDs(&result, idx)
	validateRequiredFields(&result, project)
	validateEnums(&result, project)
	validateReferences(&result, idx)
	validateReviewRules(&result, project)
	validateWorkPackageCycles(&result, project)
	result.Sort()
	return result
}

func validateRoot(result *Result, project *spec.ResearchProjectSpec) {
	if project.SchemaVersion != spec.SupportedSchemaVersion {
		result.Error("unsupported_schema_version", "schemaVersion", "", fmt.Sprintf("schemaVersion must be %d", spec.SupportedSchemaVersion))
	}
	if project.Kind != spec.KindResearchProject {
		result.Error("invalid_kind", "kind", "", fmt.Sprintf("kind must be %q", spec.KindResearchProject))
	}
	if project.ID == "" {
		result.Error("required_project_id", "id", "", "project id is required")
	} else if !projectIDPattern.MatchString(string(project.ID)) {
		result.Error("invalid_project_id", "id", project.ID, "project id must match ^PRJ-[A-Z0-9][A-Z0-9._-]{2,63}$")
	}
	if strings.TrimSpace(project.Name) == "" {
		result.Error("required", "name", "", "project name is required")
	}
}

func validateUniqueIDs(result *Result, idx *graph.Index) {
	for _, n := range idx.Nodes {
		if n.ID == "" {
			result.Error("required_id", n.Path+".id", "", fmt.Sprintf("%s id is required", n.Kind))
		}
	}
	for _, dup := range idx.Duplicates {
		result.Error("duplicate_id", dup.Next.Path+".id", dup.ID, fmt.Sprintf("duplicate id %q first used at %s", dup.ID, dup.First.Path))
	}
}

var referenceTargetKinds = map[string]graph.NodeKind{
	"asks":              graph.KindQuestion,
	"hypotheses":        graph.KindHypothesis,
	"sourceRefs":        graph.KindSource,
	"testedBy":          graph.KindExperiment,
	"evidence":          graph.KindEvidence,
	"decisions":         graph.KindDecision,
	"dependsOn":         graph.KindWorkPackage,
	"blocks":            graph.KindWorkPackage,
	"workPackages":      graph.KindWorkPackage,
	"linkedHypotheses":  graph.KindHypothesis,
	"linkedExperiments": graph.KindExperiment,
	"supports":          graph.KindHypothesis,
	"rejects":           graph.KindHypothesis,
	"inconclusiveFor":   graph.KindHypothesis,
	"supersedes":        graph.KindDecision,
	"followUps":         graph.KindWorkPackage,
}

func validateReferences(result *Result, idx *graph.Index) {
	for _, ref := range idx.Refs {
		if ref.To == "" {
			result.Error("empty_reference", ref.Path, ref.From, fmt.Sprintf("%s reference is empty", ref.Kind))
			continue
		}
		node, ok := idx.Find(ref.To)
		if !ok {
			result.Error("missing_reference", ref.Path, ref.From, fmt.Sprintf("%s references missing id %q", ref.Kind, ref.To))
			continue
		}
		if expectedKind, typed := referenceTargetKinds[ref.Kind]; typed && node.Kind != expectedKind {
			result.Error("invalid_reference_kind", ref.Path, ref.From, fmt.Sprintf("%s reference %q must target a %s, got %s", ref.Kind, ref.To, expectedKind, node.Kind))
		}
	}
}

func validateRequiredFields(result *Result, project *spec.ResearchProjectSpec) {
	for i, g := range project.Goals {
		required(result, fmt.Sprintf("goals[%d].title", i), g.ID, g.Title, "goal title is required")
	}
	for i, q := range project.Questions {
		required(result, fmt.Sprintf("questions[%d].text", i), q.ID, q.Text, "question text is required")
	}
	for i, h := range project.Hypotheses {
		required(result, fmt.Sprintf("hypotheses[%d].claim", i), h.ID, h.Claim, "hypothesis claim is required")
	}
	for i, wp := range project.WorkPackages {
		required(result, fmt.Sprintf("workPackages[%d].title", i), wp.ID, wp.Title, "work package title is required")
		required(result, fmt.Sprintf("workPackages[%d].kind", i), wp.ID, wp.Kind, "work package kind is required")
	}
	for i, e := range project.Experiments {
		required(result, fmt.Sprintf("experiments[%d].title", i), e.ID, e.Title, "experiment title is required")
	}
	for i, s := range project.Sources {
		required(result, fmt.Sprintf("sources[%d].title", i), s.ID, s.Title, "source title is required")
		required(result, fmt.Sprintf("sources[%d].kind", i), s.ID, s.Kind, "source kind is required")
		for j, c := range s.Claims {
			required(result, fmt.Sprintf("sources[%d].claims[%d].id", i, j), s.ID, c.ID, "source claim id is required")
			required(result, fmt.Sprintf("sources[%d].claims[%d].text", i, j), s.ID, c.Text, "source claim text is required")
		}
	}
	for i, e := range project.Evidence {
		required(result, fmt.Sprintf("evidence[%d].summary", i), e.ID, e.Summary, "evidence summary is required")
		required(result, fmt.Sprintf("evidence[%d].kind", i), e.ID, e.Kind, "evidence kind is required")
	}
	for i, d := range project.Decisions {
		required(result, fmt.Sprintf("decisions[%d].title", i), d.ID, d.Title, "decision title is required")
	}
	for i, r := range project.Reports {
		required(result, fmt.Sprintf("reports[%d].title", i), r.ID, r.Title, "report title is required")
		for j, b := range r.Blocks {
			required(result, fmt.Sprintf("reports[%d].blocks[%d].type", i, j), r.ID, b.Type, "report block type is required")
		}
	}
	for i, r := range project.ReviewRules {
		required(result, fmt.Sprintf("reviewRules[%d].name", i), r.ID, r.Name, "review rule name is required")
		required(result, fmt.Sprintf("reviewRules[%d].type", i), r.ID, r.Type, "review rule type is required")
	}
	for i, v := range project.Views {
		required(result, fmt.Sprintf("views[%d].title", i), v.ID, v.Title, "view title is required")
		required(result, fmt.Sprintf("views[%d].type", i), v.ID, v.Type, "view type is required")
	}
}

func required(result *Result, path string, id spec.ID, value string, message string) {
	if strings.TrimSpace(value) == "" {
		result.Error("required", path, id, message)
	}
}

func validateEnums(result *Result, project *spec.ResearchProjectSpec) {
	for i, g := range project.Goals {
		status(result, fmt.Sprintf("goals[%d].status", i), g.ID, g.Status)
		priority(result, fmt.Sprintf("goals[%d].priority", i), g.ID, g.Priority)
	}
	for i, q := range project.Questions {
		status(result, fmt.Sprintf("questions[%d].status", i), q.ID, q.Status)
		priority(result, fmt.Sprintf("questions[%d].priority", i), q.ID, q.Priority)
	}
	for i, h := range project.Hypotheses {
		hypothesisStatus(result, fmt.Sprintf("hypotheses[%d].status", i), h.ID, h.Status)
		priority(result, fmt.Sprintf("hypotheses[%d].priority", i), h.ID, h.Priority)
		confidence(result, fmt.Sprintf("hypotheses[%d].confidence", i), h.ID, h.Confidence)
	}
	for i, wp := range project.WorkPackages {
		status(result, fmt.Sprintf("workPackages[%d].status", i), wp.ID, wp.Status)
		priority(result, fmt.Sprintf("workPackages[%d].priority", i), wp.ID, wp.Priority)
	}
	for i, e := range project.Experiments {
		status(result, fmt.Sprintf("experiments[%d].status", i), e.ID, e.Status)
		priority(result, fmt.Sprintf("experiments[%d].priority", i), e.ID, e.Priority)
		for j, m := range e.Metrics {
			if m.Threshold != nil && !knownThresholdOp(m.Threshold.Op) {
				result.Error("invalid_threshold_op", fmt.Sprintf("experiments[%d].metrics[%d].threshold.op", i, j), e.ID, "threshold op must be one of <, <=, >, >=, ==, !=")
			}
		}
	}
	for i, s := range project.Sources {
		sourceStatus(result, fmt.Sprintf("sources[%d].status", i), s.ID, s.Status)
		for j, c := range s.Claims {
			confidence(result, fmt.Sprintf("sources[%d].claims[%d].confidence", i, j), s.ID, c.Confidence)
		}
	}
	for i, e := range project.Evidence {
		evidenceStatus(result, fmt.Sprintf("evidence[%d].status", i), e.ID, e.Status)
	}
	for i, d := range project.Decisions {
		decisionStatus(result, fmt.Sprintf("decisions[%d].status", i), d.ID, d.Status)
		confidence(result, fmt.Sprintf("decisions[%d].confidence", i), d.ID, d.Confidence)
	}
	for i, r := range project.Reports {
		status(result, fmt.Sprintf("reports[%d].status", i), r.ID, r.Status)
	}
}

func validateReviewRules(result *Result, project *spec.ResearchProjectSpec) {
	for i, rule := range project.ReviewRules {
		if rule.Type != "" && !knownReviewRuleTypes[rule.Type] {
			result.Warning("unknown_review_rule_type", fmt.Sprintf("reviewRules[%d].type", i), rule.ID, fmt.Sprintf("unknown review rule type %q; treating as plugin-defined until plugin capability resolution exists", rule.Type))
		}
	}
}

func validateWorkPackageCycles(result *Result, project *spec.ResearchProjectSpec) {
	deps := map[spec.ID][]spec.ID{}
	paths := map[spec.ID]string{}
	for i, wp := range project.WorkPackages {
		deps[wp.ID] = append([]spec.ID(nil), wp.DependsOn...)
		paths[wp.ID] = fmt.Sprintf("workPackages[%d].dependsOn", i)
	}
	visiting := map[spec.ID]bool{}
	visited := map[spec.ID]bool{}
	var visit func(spec.ID, []spec.ID)
	visit = func(id spec.ID, stack []spec.ID) {
		if visiting[id] {
			result.Error("dependency_cycle", paths[id], id, fmt.Sprintf("work package dependency cycle: %s -> %s", joinIDs(stack), id))
			return
		}
		if visited[id] {
			return
		}
		visiting[id] = true
		for _, dep := range deps[id] {
			if _, ok := deps[dep]; ok {
				visit(dep, append(stack, id))
			}
		}
		visiting[id] = false
		visited[id] = true
	}
	ids := make([]spec.ID, 0, len(deps))
	for id := range deps {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		visit(id, nil)
	}
}

func joinIDs(ids []spec.ID) string {
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, string(id))
	}
	return strings.Join(parts, " -> ")
}

func status(result *Result, path string, id spec.ID, value spec.Status) {
	if !map[spec.Status]bool{spec.StatusDraft: true, spec.StatusPlanned: true, spec.StatusActive: true, spec.StatusBlocked: true, spec.StatusRunning: true, spec.StatusAnalyzing: true, spec.StatusReview: true, spec.StatusDone: true, spec.StatusArchived: true}[value] {
		result.Error("invalid_status", path, id, fmt.Sprintf("invalid status %q", value))
	}
}

func priority(result *Result, path string, id spec.ID, value spec.Priority) {
	if !map[spec.Priority]bool{spec.PriorityP0: true, spec.PriorityP1: true, spec.PriorityP2: true, spec.PriorityP3: true}[value] {
		result.Error("invalid_priority", path, id, fmt.Sprintf("invalid priority %q", value))
	}
}

func confidence(result *Result, path string, id spec.ID, value spec.Confidence) {
	if !map[spec.Confidence]bool{spec.ConfidenceLow: true, spec.ConfidenceMedium: true, spec.ConfidenceHigh: true, spec.ConfidenceUnknown: true}[value] {
		result.Error("invalid_confidence", path, id, fmt.Sprintf("invalid confidence %q", value))
	}
}

func hypothesisStatus(result *Result, path string, id spec.ID, value spec.HypothesisStatus) {
	if !map[spec.HypothesisStatus]bool{spec.HypothesisOpen: true, spec.HypothesisSupported: true, spec.HypothesisRejected: true, spec.HypothesisInconclusive: true, spec.HypothesisSuperseded: true}[value] {
		result.Error("invalid_hypothesis_status", path, id, fmt.Sprintf("invalid hypothesis status %q", value))
	}
}

func sourceStatus(result *Result, path string, id spec.ID, value spec.SourceStatus) {
	if !map[spec.SourceStatus]bool{spec.SourceUnread: true, spec.SourceSkimmed: true, spec.SourceRead: true, spec.SourceExtracted: true, spec.SourceRejected: true}[value] {
		result.Error("invalid_source_status", path, id, fmt.Sprintf("invalid source status %q", value))
	}
}

func evidenceStatus(result *Result, path string, id spec.ID, value spec.EvidenceStatus) {
	if !map[spec.EvidenceStatus]bool{spec.EvidenceRaw: true, spec.EvidenceProcessed: true, spec.EvidenceReviewed: true, spec.EvidenceAccepted: true, spec.EvidenceRejected: true}[value] {
		result.Error("invalid_evidence_status", path, id, fmt.Sprintf("invalid evidence status %q", value))
	}
}

func decisionStatus(result *Result, path string, id spec.ID, value spec.DecisionStatus) {
	if !map[spec.DecisionStatus]bool{spec.DecisionProposed: true, spec.DecisionAccepted: true, spec.DecisionRejected: true, spec.DecisionSuperseded: true}[value] {
		result.Error("invalid_decision_status", path, id, fmt.Sprintf("invalid decision status %q", value))
	}
}

func knownThresholdOp(op string) bool {
	return map[string]bool{"<": true, "<=": true, ">": true, ">=": true, "==": true, "!=": true}[op]
}
