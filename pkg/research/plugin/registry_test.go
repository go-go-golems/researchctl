package plugin_test

import (
	"context"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/research/plugin"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
)

type reviewRule string

func (r reviewRule) Type() string { return string(r) }
func (r reviewRule) Check(plugin.ReviewContext, spec.ReviewRuleSpec) []plugin.ReviewFinding {
	return nil
}

type reportBlock string

func (r reportBlock) Type() string                                                { return string(r) }
func (r reportBlock) RenderReportBlock(plugin.ReportBlockContext) (string, error) { return "", nil }

type template string

func (t template) Name() string                                          { return string(t) }
func (t template) RenderTemplate(plugin.TemplateContext) ([]byte, error) { return nil, nil }

type sourceImporter string

func (s sourceImporter) Name() string { return string(s) }
func (s sourceImporter) ImportSource(context.Context, any) ([]spec.SourceSpec, error) {
	return nil, nil
}

type evidenceValidator string

func (e evidenceValidator) Name() string { return string(e) }
func (e evidenceValidator) ValidateEvidence(context.Context, *spec.ResearchProjectSpec, spec.EvidenceSpec) []plugin.ReviewFinding {
	return nil
}

type viewRenderer string

func (v viewRenderer) Type() string { return string(v) }
func (v viewRenderer) RenderView(context.Context, *spec.ResearchProjectSpec, spec.ViewSpec) ([]byte, error) {
	return nil, nil
}

func TestRegistryContractsAndDuplicates(t *testing.T) {
	r := plugin.NewRegistry()
	registrations := []struct {
		name string
		fn   func() error
	}{
		{"template", func() error { return r.RegisterTemplate(template("card")) }},
		{"review", func() error { return r.RegisterReviewRule(reviewRule("custom-review")) }},
		{"report", func() error { return r.RegisterReportBlock(reportBlock("custom-block")) }},
		{"source", func() error { return r.RegisterSourceImporter(sourceImporter("importer")) }},
		{"evidence", func() error { return r.RegisterEvidenceValidator(evidenceValidator("validator")) }},
		{"view", func() error { return r.RegisterViewRenderer(viewRenderer("board")) }},
	}
	for _, reg := range registrations {
		if err := reg.fn(); err != nil {
			t.Fatalf("%s registration failed: %v", reg.name, err)
		}
		if err := reg.fn(); err == nil {
			t.Fatalf("expected duplicate %s registration error", reg.name)
		}
	}
}
