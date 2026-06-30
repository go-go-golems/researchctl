package plugin

import (
	"context"
	"fmt"

	"github.com/go-go-golems/researchctl/pkg/research/graph"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
)

type ReviewContext struct {
	Project *spec.ResearchProjectSpec
	Index   *graph.Index
	Entity  graph.Node
}

type ReviewFinding struct {
	Severity string  `json:"severity" yaml:"severity"`
	RuleID   spec.ID `json:"ruleId,omitempty" yaml:"ruleId,omitempty"`
	RuleType string  `json:"ruleType" yaml:"ruleType"`
	EntityID spec.ID `json:"entityId" yaml:"entityId"`
	Path     string  `json:"path" yaml:"path"`
	Message  string  `json:"message" yaml:"message"`
	Hint     string  `json:"hint,omitempty" yaml:"hint,omitempty"`
}

type ReviewRule interface {
	Type() string
	Check(ctx ReviewContext, rule spec.ReviewRuleSpec) []ReviewFinding
}

type TemplateContext struct {
	Project *spec.ResearchProjectSpec
	Entity  graph.Node
}

type TemplateRenderer interface {
	Name() string
	RenderTemplate(ctx TemplateContext) ([]byte, error)
}

type ReportBlockContext struct {
	Project *spec.ResearchProjectSpec
	Index   *graph.Index
	Report  spec.ReportSpec
	Block   spec.ReportBlockSpec
}

type ReportBlockRenderer interface {
	Type() string
	RenderReportBlock(ctx ReportBlockContext) (string, error)
}

type SourceImporter interface {
	Name() string
	ImportSource(ctx context.Context, input any) ([]spec.SourceSpec, error)
}

type EvidenceValidator interface {
	Name() string
	ValidateEvidence(ctx context.Context, project *spec.ResearchProjectSpec, evidence spec.EvidenceSpec) []ReviewFinding
}

type ViewRenderer interface {
	Type() string
	RenderView(ctx context.Context, project *spec.ResearchProjectSpec, view spec.ViewSpec) ([]byte, error)
}

type Registry struct {
	templates          map[string]TemplateRenderer
	reviewRules        map[string]ReviewRule
	reportBlocks       map[string]ReportBlockRenderer
	sourceImporters    map[string]SourceImporter
	evidenceValidators map[string]EvidenceValidator
	viewRenderers      map[string]ViewRenderer
}

func NewRegistry() *Registry {
	return &Registry{
		templates:          map[string]TemplateRenderer{},
		reviewRules:        map[string]ReviewRule{},
		reportBlocks:       map[string]ReportBlockRenderer{},
		sourceImporters:    map[string]SourceImporter{},
		evidenceValidators: map[string]EvidenceValidator{},
		viewRenderers:      map[string]ViewRenderer{},
	}
}

func (r *Registry) RegisterTemplate(v TemplateRenderer) error {
	if v == nil || v.Name() == "" {
		return fmt.Errorf("template renderer name is required")
	}
	if _, ok := r.templates[v.Name()]; ok {
		return fmt.Errorf("template renderer %q already registered", v.Name())
	}
	r.templates[v.Name()] = v
	return nil
}
func (r *Registry) RegisterReviewRule(v ReviewRule) error {
	if v == nil || v.Type() == "" {
		return fmt.Errorf("review rule type is required")
	}
	if _, ok := r.reviewRules[v.Type()]; ok {
		return fmt.Errorf("review rule %q already registered", v.Type())
	}
	r.reviewRules[v.Type()] = v
	return nil
}
func (r *Registry) RegisterReportBlock(v ReportBlockRenderer) error {
	if v == nil || v.Type() == "" {
		return fmt.Errorf("report block type is required")
	}
	if _, ok := r.reportBlocks[v.Type()]; ok {
		return fmt.Errorf("report block %q already registered", v.Type())
	}
	r.reportBlocks[v.Type()] = v
	return nil
}
func (r *Registry) RegisterSourceImporter(v SourceImporter) error {
	if v == nil || v.Name() == "" {
		return fmt.Errorf("source importer name is required")
	}
	if _, ok := r.sourceImporters[v.Name()]; ok {
		return fmt.Errorf("source importer %q already registered", v.Name())
	}
	r.sourceImporters[v.Name()] = v
	return nil
}
func (r *Registry) RegisterEvidenceValidator(v EvidenceValidator) error {
	if v == nil || v.Name() == "" {
		return fmt.Errorf("evidence validator name is required")
	}
	if _, ok := r.evidenceValidators[v.Name()]; ok {
		return fmt.Errorf("evidence validator %q already registered", v.Name())
	}
	r.evidenceValidators[v.Name()] = v
	return nil
}
func (r *Registry) RegisterViewRenderer(v ViewRenderer) error {
	if v == nil || v.Type() == "" {
		return fmt.Errorf("view renderer type is required")
	}
	if _, ok := r.viewRenderers[v.Type()]; ok {
		return fmt.Errorf("view renderer %q already registered", v.Type())
	}
	r.viewRenderers[v.Type()] = v
	return nil
}

func (r *Registry) ReviewRule(t string) (ReviewRule, bool) {
	if r == nil {
		return nil, false
	}
	v, ok := r.reviewRules[t]
	return v, ok
}
func (r *Registry) ReportBlock(t string) (ReportBlockRenderer, bool) {
	if r == nil {
		return nil, false
	}
	v, ok := r.reportBlocks[t]
	return v, ok
}
func (r *Registry) Template(name string) (TemplateRenderer, bool) {
	if r == nil {
		return nil, false
	}
	v, ok := r.templates[name]
	return v, ok
}
func (r *Registry) SourceImporter(name string) (SourceImporter, bool) {
	if r == nil {
		return nil, false
	}
	v, ok := r.sourceImporters[name]
	return v, ok
}
func (r *Registry) EvidenceValidator(name string) (EvidenceValidator, bool) {
	if r == nil {
		return nil, false
	}
	v, ok := r.evidenceValidators[name]
	return v, ok
}
func (r *Registry) ViewRenderer(t string) (ViewRenderer, bool) {
	if r == nil {
		return nil, false
	}
	v, ok := r.viewRenderers[t]
	return v, ok
}
