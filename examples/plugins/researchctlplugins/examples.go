// Package researchctlplugins contains small in-process plugin examples.
package researchctlplugins

import (
	"fmt"

	"github.com/go-go-golems/researchctl/pkg/research/plugin"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
)

type HasTagRule struct{ Tag string }

func (r HasTagRule) Type() string { return "example-has-tag" }
func (r HasTagRule) Check(ctx plugin.ReviewContext, rule spec.ReviewRuleSpec) []plugin.ReviewFinding {
	if r.Tag == "" {
		r.Tag = "reviewed"
	}
	has := false
	switch v := ctx.Entity.Source.(type) {
	case *spec.ExperimentSpec:
		has = contains(v.Tags, r.Tag)
	case *spec.DecisionSpec:
		has = contains(v.Tags, r.Tag)
	case *spec.HypothesisSpec:
		has = contains(v.Tags, r.Tag)
	}
	if has {
		return nil
	}
	return []plugin.ReviewFinding{{Severity: "error", RuleID: rule.ID, RuleType: rule.Type, EntityID: ctx.Entity.ID, Path: ctx.Entity.Path, Message: fmt.Sprintf("entity is missing required tag %q", r.Tag), Hint: "Add the tag or configure the example rule with a different tag."}}
}

type OneLineSummaryBlock struct{}

func (OneLineSummaryBlock) Type() string { return "example-one-line-summary" }
func (OneLineSummaryBlock) RenderReportBlock(ctx plugin.ReportBlockContext) (string, error) {
	return fmt.Sprintf("## One-line Summary\n\nProject `%s` has %d graph entities.\n", ctx.Project.Name, len(ctx.Index.Nodes)), nil
}

func Register(registry *plugin.Registry) error {
	if err := registry.RegisterReviewRule(HasTagRule{Tag: "reviewed"}); err != nil {
		return err
	}
	return registry.RegisterReportBlock(OneLineSummaryBlock{})
}

func contains(xs []string, want string) bool {
	for _, x := range xs {
		if x == want {
			return true
		}
	}
	return false
}
