package researchctl

import (
	"github.com/dop251/goja"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
	"github.com/go-go-golems/researchctl/pkg/research/validate"
)

func (m *moduleRuntime) projectBuilder(p *spec.ResearchProjectSpec) *goja.Object {
	obj := m.vm.NewObject()
	set := func(name string, fn any) { m.mustSet(obj, name, fn) }
	set("describe", func(text string) *goja.Object { p.Description = text; return obj })
	set("toSpec", func() *spec.ResearchProjectSpec { return p })
	set("validate", func() validate.Result { return validate.ValidateProject(p) })
	set("goal", func(title string, cb ...goja.Value) (*goja.Object, error) {
		e := spec.GoalSpec{Title: title, Status: spec.StatusDraft, Priority: spec.PriorityP2}
		if err := m.applyEntityBuilder(m.goalBuilder(&e), cb...); err != nil {
			return nil, err
		}
		p.Goals = append(p.Goals, e)
		return obj, nil
	})
	set("question", func(text string, cb ...goja.Value) (*goja.Object, error) {
		e := spec.QuestionSpec{Text: text, Status: spec.StatusDraft, Priority: spec.PriorityP2}
		if err := m.applyEntityBuilder(m.questionBuilder(&e), cb...); err != nil {
			return nil, err
		}
		p.Questions = append(p.Questions, e)
		return obj, nil
	})
	set("hypothesis", func(claim string, cb ...goja.Value) (*goja.Object, error) {
		e := spec.HypothesisSpec{Claim: claim, Status: spec.HypothesisOpen, Priority: spec.PriorityP2, Confidence: spec.ConfidenceUnknown}
		if err := m.applyEntityBuilder(m.hypothesisBuilder(&e), cb...); err != nil {
			return nil, err
		}
		p.Hypotheses = append(p.Hypotheses, e)
		return obj, nil
	})
	set("workPackage", func(title string, cb ...goja.Value) (*goja.Object, error) {
		e := spec.WorkPackageSpec{Title: title, Status: spec.StatusDraft, Priority: spec.PriorityP2}
		if err := m.applyEntityBuilder(m.workPackageBuilder(&e), cb...); err != nil {
			return nil, err
		}
		p.WorkPackages = append(p.WorkPackages, e)
		return obj, nil
	})
	set("experiment", func(title string, cb ...goja.Value) (*goja.Object, error) {
		e := spec.ExperimentSpec{Title: title, Status: spec.StatusDraft, Priority: spec.PriorityP2}
		if err := m.applyEntityBuilder(m.experimentBuilder(&e), cb...); err != nil {
			return nil, err
		}
		p.Experiments = append(p.Experiments, e)
		return obj, nil
	})
	set("source", func(title string, cb ...goja.Value) (*goja.Object, error) {
		e := spec.SourceSpec{Title: title, Status: spec.SourceUnread}
		if err := m.applyEntityBuilder(m.sourceBuilder(&e), cb...); err != nil {
			return nil, err
		}
		p.Sources = append(p.Sources, e)
		return obj, nil
	})
	set("evidence", func(summary string, cb ...goja.Value) (*goja.Object, error) {
		e := spec.EvidenceSpec{Summary: summary, Status: spec.EvidenceRaw}
		if err := m.applyEntityBuilder(m.evidenceBuilder(&e), cb...); err != nil {
			return nil, err
		}
		p.Evidence = append(p.Evidence, e)
		return obj, nil
	})
	set("decision", func(title string, cb ...goja.Value) (*goja.Object, error) {
		e := spec.DecisionSpec{Title: title, Status: spec.DecisionProposed, Confidence: spec.ConfidenceUnknown}
		if err := m.applyEntityBuilder(m.decisionBuilder(&e), cb...); err != nil {
			return nil, err
		}
		p.Decisions = append(p.Decisions, e)
		return obj, nil
	})
	set("report", func(title string, cb ...goja.Value) (*goja.Object, error) {
		e := spec.ReportSpec{Title: title, Status: spec.StatusDraft}
		if err := m.applyEntityBuilder(m.reportBuilder(&e), cb...); err != nil {
			return nil, err
		}
		p.Reports = append(p.Reports, e)
		return obj, nil
	})
	set("reviewRule", func(name string, cb ...goja.Value) (*goja.Object, error) {
		e := spec.ReviewRuleSpec{Name: name}
		if err := m.applyEntityBuilder(m.reviewRuleBuilder(&e), cb...); err != nil {
			return nil, err
		}
		p.ReviewRules = append(p.ReviewRules, e)
		return obj, nil
	})
	set("view", func(title string, cb ...goja.Value) (*goja.Object, error) {
		e := spec.ViewSpec{Title: title}
		if err := m.applyEntityBuilder(m.viewBuilder(&e), cb...); err != nil {
			return nil, err
		}
		p.Views = append(p.Views, e)
		return obj, nil
	})
	return obj
}

func (m *moduleRuntime) applyEntityBuilder(builder *goja.Object, cb ...goja.Value) error {
	if len(cb) == 0 || goja.IsUndefined(cb[0]) || goja.IsNull(cb[0]) {
		return nil
	}
	fn, ok := goja.AssertFunction(cb[0])
	if !ok {
		return nil
	}
	_, err := fn(goja.Undefined(), builder)
	return err
}

func ids(in []string) []spec.ID {
	out := make([]spec.ID, len(in))
	for i, v := range in {
		out[i] = spec.ID(v)
	}
	return out
}

func (m *moduleRuntime) goalBuilder(e *spec.GoalSpec) *goja.Object {
	o := m.vm.NewObject()
	m.mustSet(o, "id", func(v string) *goja.Object { e.ID = spec.ID(v); return o })
	m.mustSet(o, "description", func(v string) *goja.Object { e.Description = v; return o })
	m.mustSet(o, "priority", func(v string) *goja.Object { e.Priority = spec.Priority(v); return o })
	m.mustSet(o, "status", func(v string) *goja.Object { e.Status = spec.Status(v); return o })
	m.mustSet(o, "asks", func(v ...string) *goja.Object { e.Asks = append(e.Asks, ids(v)...); return o })
	m.mustSet(o, "tag", func(v ...string) *goja.Object { e.Tags = append(e.Tags, v...); return o })
	return o
}
func (m *moduleRuntime) questionBuilder(e *spec.QuestionSpec) *goja.Object {
	o := m.vm.NewObject()
	m.mustSet(o, "id", func(v string) *goja.Object { e.ID = spec.ID(v); return o })
	m.mustSet(o, "priority", func(v string) *goja.Object { e.Priority = spec.Priority(v); return o })
	m.mustSet(o, "status", func(v string) *goja.Object { e.Status = spec.Status(v); return o })
	m.mustSet(o, "hypothesize", func(v ...string) *goja.Object { e.Hypotheses = append(e.Hypotheses, ids(v)...); return o })
	m.mustSet(o, "sources", func(v ...string) *goja.Object { e.SourceRefs = append(e.SourceRefs, ids(v)...); return o })
	m.mustSet(o, "tag", func(v ...string) *goja.Object { e.Tags = append(e.Tags, v...); return o })
	return o
}
func (m *moduleRuntime) hypothesisBuilder(e *spec.HypothesisSpec) *goja.Object {
	o := m.vm.NewObject()
	m.mustSet(o, "id", func(v string) *goja.Object { e.ID = spec.ID(v); return o })
	m.mustSet(o, "priority", func(v string) *goja.Object { e.Priority = spec.Priority(v); return o })
	m.mustSet(o, "status", func(v string) *goja.Object { e.Status = spec.HypothesisStatus(v); return o })
	m.mustSet(o, "testedBy", func(v ...string) *goja.Object { e.TestedBy = append(e.TestedBy, ids(v)...); return o })
	m.mustSet(o, "evidence", func(v ...string) *goja.Object { e.Evidence = append(e.Evidence, ids(v)...); return o })
	m.mustSet(o, "decision", func(v ...string) *goja.Object { e.Decisions = append(e.Decisions, ids(v)...); return o })
	m.mustSet(o, "confidence", func(v string) *goja.Object { e.Confidence = spec.Confidence(v); return o })
	m.mustSet(o, "reversalCondition", func(v string) *goja.Object { e.ReversalCondition = v; return o })
	m.mustSet(o, "tag", func(v ...string) *goja.Object { e.Tags = append(e.Tags, v...); return o })
	return o
}
func (m *moduleRuntime) workPackageBuilder(e *spec.WorkPackageSpec) *goja.Object {
	o := m.vm.NewObject()
	m.mustSet(o, "id", func(v string) *goja.Object { e.ID = spec.ID(v); return o })
	m.mustSet(o, "kind", func(v string) *goja.Object { e.Kind = v; return o })
	m.mustSet(o, "priority", func(v string) *goja.Object { e.Priority = spec.Priority(v); return o })
	m.mustSet(o, "status", func(v string) *goja.Object { e.Status = spec.Status(v); return o })
	m.mustSet(o, "owner", func(v string) *goja.Object { e.Owner = v; return o })
	m.mustSet(o, "team", func(v string) *goja.Object { e.Team = v; return o })
	m.mustSet(o, "dependsOn", func(v ...string) *goja.Object { e.DependsOn = append(e.DependsOn, ids(v)...); return o })
	m.mustSet(o, "blocks", func(v ...string) *goja.Object { e.Blocks = append(e.Blocks, ids(v)...); return o })
	m.mustSet(o, "input", func(v ...string) *goja.Object { e.Inputs = append(e.Inputs, ids(v)...); return o })
	m.mustSet(o, "output", func(v ...string) *goja.Object { e.Outputs = append(e.Outputs, ids(v)...); return o })
	m.mustSet(o, "accepts", func(v ...string) *goja.Object { e.AcceptanceCriteria = append(e.AcceptanceCriteria, v...); return o })
	m.mustSet(o, "tag", func(v ...string) *goja.Object { e.Tags = append(e.Tags, v...); return o })
	return o
}
func (m *moduleRuntime) experimentBuilder(e *spec.ExperimentSpec) *goja.Object {
	o := m.vm.NewObject()
	m.mustSet(o, "id", func(v string) *goja.Object { e.ID = spec.ID(v); return o })
	m.mustSet(o, "priority", func(v string) *goja.Object { e.Priority = spec.Priority(v); return o })
	m.mustSet(o, "status", func(v string) *goja.Object { e.Status = spec.Status(v); return o })
	m.mustSet(o, "tests", func(v ...string) *goja.Object { e.Hypotheses = append(e.Hypotheses, ids(v)...); return o })
	m.mustSet(o, "implementedBy", func(v ...string) *goja.Object { e.WorkPackages = append(e.WorkPackages, ids(v)...); return o })
	m.mustSet(o, "config", func(v string) *goja.Object { e.ConfigPath = v; return o })
	m.mustSet(o, "runbook", func(v string) *goja.Object { e.RunbookPath = v; return o })
	m.mustSet(o, "expectsArtifact", func(t string, opts ...map[string]any) *goja.Object {
		a := spec.ArtifactExpectationSpec{Type: t, Required: true}
		if len(opts) > 0 {
			if b, ok := opts[0]["required"].(bool); ok {
				a.Required = b
			}
			if d, ok := opts[0]["description"].(string); ok {
				a.Description = d
			}
		}
		e.ExpectedArtifacts = append(e.ExpectedArtifacts, a)
		return o
	})
	m.mustSet(o, "metric", func(n string, opts ...map[string]any) *goja.Object {
		mt := spec.MetricExpectationSpec{Name: n, Required: true}
		if len(opts) > 0 {
			if u, ok := opts[0]["unit"].(string); ok {
				mt.Unit = u
			}
			if b, ok := opts[0]["required"].(bool); ok {
				mt.Required = b
			}
		}
		e.Metrics = append(e.Metrics, mt)
		return o
	})
	m.mustSet(o, "success", func(v ...string) *goja.Object { e.SuccessCriteria = append(e.SuccessCriteria, v...); return o })
	m.mustSet(o, "tag", func(v ...string) *goja.Object { e.Tags = append(e.Tags, v...); return o })
	return o
}
func (m *moduleRuntime) sourceBuilder(e *spec.SourceSpec) *goja.Object {
	o := m.vm.NewObject()
	m.mustSet(o, "id", func(v string) *goja.Object { e.ID = spec.ID(v); return o })
	m.mustSet(o, "kind", func(v string) *goja.Object { e.Kind = v; return o })
	m.mustSet(o, "url", func(v string) *goja.Object { e.URL = v; return o })
	m.mustSet(o, "localPath", func(v string) *goja.Object { e.LocalPath = v; return o })
	m.mustSet(o, "status", func(v string) *goja.Object { e.Status = spec.SourceStatus(v); return o })
	m.mustSet(o, "claim", func(text string, opts ...map[string]any) *goja.Object {
		c := spec.SourceClaimSpec{Text: text, Confidence: spec.ConfidenceUnknown}
		if len(opts) > 0 {
			if id, ok := opts[0]["id"].(string); ok {
				c.ID = id
			}
			if conf, ok := opts[0]["confidence"].(string); ok {
				c.Confidence = spec.Confidence(conf)
			}
			if a, ok := opts[0]["action"].(string); ok {
				c.Action = a
			}
		}
		e.Claims = append(e.Claims, c)
		return o
	})
	m.mustSet(o, "linksHypothesis", func(v ...string) *goja.Object { e.LinkedHypotheses = append(e.LinkedHypotheses, ids(v)...); return o })
	m.mustSet(o, "linksExperiment", func(v ...string) *goja.Object { e.LinkedExperiments = append(e.LinkedExperiments, ids(v)...); return o })
	m.mustSet(o, "tag", func(v ...string) *goja.Object { e.Tags = append(e.Tags, v...); return o })
	return o
}
func (m *moduleRuntime) evidenceBuilder(e *spec.EvidenceSpec) *goja.Object {
	o := m.vm.NewObject()
	m.mustSet(o, "id", func(v string) *goja.Object { e.ID = spec.ID(v); return o })
	m.mustSet(o, "kind", func(v string) *goja.Object { e.Kind = v; return o })
	m.mustSet(o, "status", func(v string) *goja.Object { e.Status = spec.EvidenceStatus(v); return o })
	m.mustSet(o, "supports", func(v ...string) *goja.Object { e.Supports = append(e.Supports, ids(v)...); return o })
	m.mustSet(o, "rejects", func(v ...string) *goja.Object { e.Rejects = append(e.Rejects, ids(v)...); return o })
	m.mustSet(o, "inconclusiveFor", func(v ...string) *goja.Object { e.InconclusiveFor = append(e.InconclusiveFor, ids(v)...); return o })
	m.mustSet(o, "artifact", func(v ...string) *goja.Object { e.ArtifactRefs = append(e.ArtifactRefs, v...); return o })
	m.mustSet(o, "source", func(v ...string) *goja.Object { e.SourceRefs = append(e.SourceRefs, ids(v)...); return o })
	m.mustSet(o, "tag", func(v ...string) *goja.Object { e.Tags = append(e.Tags, v...); return o })
	return o
}
func (m *moduleRuntime) decisionBuilder(e *spec.DecisionSpec) *goja.Object {
	o := m.vm.NewObject()
	m.mustSet(o, "id", func(v string) *goja.Object { e.ID = spec.ID(v); return o })
	m.mustSet(o, "status", func(v string) *goja.Object { e.Status = spec.DecisionStatus(v); return o })
	m.mustSet(o, "conclusion", func(v string) *goja.Object { e.Conclusion = v; return o })
	m.mustSet(o, "evidence", func(v ...string) *goja.Object { e.Evidence = append(e.Evidence, ids(v)...); return o })
	m.mustSet(o, "confidence", func(v string) *goja.Object { e.Confidence = spec.Confidence(v); return o })
	m.mustSet(o, "reversalCondition", func(v string) *goja.Object { e.ReversalCondition = v; return o })
	m.mustSet(o, "supersedes", func(v ...string) *goja.Object { e.Supersedes = append(e.Supersedes, ids(v)...); return o })
	m.mustSet(o, "followUp", func(v ...string) *goja.Object { e.FollowUps = append(e.FollowUps, ids(v)...); return o })
	m.mustSet(o, "tag", func(v ...string) *goja.Object { e.Tags = append(e.Tags, v...); return o })
	return o
}
func (m *moduleRuntime) reportBuilder(e *spec.ReportSpec) *goja.Object {
	o := m.vm.NewObject()
	m.mustSet(o, "id", func(v string) *goja.Object { e.ID = spec.ID(v); return o })
	m.mustSet(o, "status", func(v string) *goja.Object { e.Status = spec.Status(v); return o })
	m.mustSet(o, "description", func(v string) *goja.Object { e.Description = v; return o })
	m.mustSet(o, "includes", func(v ...string) *goja.Object { e.Includes = append(e.Includes, ids(v)...); return o })
	m.mustSet(o, "block", func(t string, refs ...string) *goja.Object {
		e.Blocks = append(e.Blocks, spec.ReportBlockSpec{Type: t, Refs: ids(refs)})
		return o
	})
	m.mustSet(o, "tag", func(v ...string) *goja.Object { e.Tags = append(e.Tags, v...); return o })
	return o
}
func (m *moduleRuntime) reviewRuleBuilder(e *spec.ReviewRuleSpec) *goja.Object {
	o := m.vm.NewObject()
	m.mustSet(o, "id", func(v string) *goja.Object { e.ID = spec.ID(v); return o })
	m.mustSet(o, "type", func(v string) *goja.Object { e.Type = v; return o })
	m.mustSet(o, "appliesTo", func(v ...string) *goja.Object { e.AppliesTo = append(e.AppliesTo, v...); return o })
	m.mustSet(o, "targetState", func(v string) *goja.Object { e.TargetState = v; return o })
	return o
}
func (m *moduleRuntime) viewBuilder(e *spec.ViewSpec) *goja.Object {
	o := m.vm.NewObject()
	m.mustSet(o, "id", func(v string) *goja.Object { e.ID = spec.ID(v); return o })
	m.mustSet(o, "type", func(v string) *goja.Object { e.Type = v; return o })
	m.mustSet(o, "description", func(v string) *goja.Object { e.Description = v; return o })
	m.mustSet(o, "refs", func(v ...string) *goja.Object { e.Refs = append(e.Refs, ids(v)...); return o })
	return o
}
