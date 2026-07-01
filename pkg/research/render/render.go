package render

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/go-go-golems/researchctl/pkg/research/graph"
	"github.com/go-go-golems/researchctl/pkg/research/plugin"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
	"github.com/go-go-golems/researchctl/pkg/research/validate"
)

func DefaultRegistry() *plugin.Registry {
	r := plugin.NewRegistry()
	for _, rr := range []plugin.ReportBlockRenderer{summaryBlock{}, hypothesesBlock{}, experimentsBlock{}, evidenceBlock{}, decisionsBlock{}, sourceCardsBlock{}, codesignMetricsBlock{}, risksBlock{}} {
		if err := r.RegisterReportBlock(rr); err != nil {
			panic(err)
		}
	}
	return r
}

func RenderReport(project *spec.ResearchProjectSpec, reportID spec.ID, registry *plugin.Registry) (string, error) {
	if registry == nil {
		registry = DefaultRegistry()
	}
	if res := validate.ValidateProject(project); !res.OK() {
		return "", fmt.Errorf("project structural validation failed with %d issue(s)", len(res.Issues))
	}
	idx := graph.NewIndex(project)
	node, ok := idx.Find(reportID)
	if !ok {
		return "", fmt.Errorf("report %q not found", reportID)
	}
	report, ok := node.Source.(*spec.ReportSpec)
	if !ok {
		return "", fmt.Errorf("entity %q is a %s, not a report", reportID, node.Kind)
	}
	var b strings.Builder
	b.WriteString("# " + report.Title + "\n\n")
	if strings.TrimSpace(report.Description) != "" {
		b.WriteString(report.Description + "\n\n")
	}
	blocks := report.Blocks
	if len(blocks) == 0 {
		blocks = []spec.ReportBlockSpec{{Type: "summary", Refs: report.Includes}}
	}
	for _, block := range blocks {
		rr, ok := registry.ReportBlock(block.Type)
		if !ok {
			return "", fmt.Errorf("report block type %q is not registered", block.Type)
		}
		section, err := rr.RenderReportBlock(plugin.ReportBlockContext{Project: project, Index: idx, Report: *report, Block: block})
		if err != nil {
			return "", err
		}
		if strings.TrimSpace(section) == "" {
			continue
		}
		b.WriteString(strings.TrimRight(section, "\n") + "\n\n")
	}
	return b.String(), nil
}

func nodesFor(ctx plugin.ReportBlockContext, kinds ...graph.NodeKind) []graph.Node {
	kindSet := map[graph.NodeKind]bool{}
	for _, k := range kinds {
		kindSet[k] = true
	}
	var nodes []graph.Node
	if len(ctx.Block.Refs) > 0 {
		for _, id := range ctx.Block.Refs {
			if n, ok := ctx.Index.Find(id); ok && (len(kindSet) == 0 || kindSet[n.Kind]) {
				nodes = append(nodes, n)
			}
		}
		return nodes
	}
	for _, id := range ctx.Report.Includes {
		if n, ok := ctx.Index.Find(id); ok && (len(kindSet) == 0 || kindSet[n.Kind]) {
			nodes = append(nodes, n)
		}
	}
	if len(nodes) > 0 {
		return nodes
	}
	for _, n := range ctx.Index.Nodes {
		if len(kindSet) == 0 || kindSet[n.Kind] {
			nodes = append(nodes, n)
		}
	}
	return nodes
}

type summaryBlock struct{}

func (summaryBlock) Type() string { return "summary" }
func (summaryBlock) RenderReportBlock(ctx plugin.ReportBlockContext) (string, error) {
	var b strings.Builder
	b.WriteString("## Summary\n\n")
	if strings.TrimSpace(ctx.Project.Description) != "" {
		b.WriteString(ctx.Project.Description + "\n\n")
	}
	b.WriteString("| Kind | Count |\n| --- | ---: |\n")
	counts := map[graph.NodeKind]int{}
	for _, n := range ctx.Index.Nodes {
		counts[n.Kind]++
	}
	kinds := make([]graph.NodeKind, 0, len(counts))
	for k := range counts {
		kinds = append(kinds, k)
	}
	sort.Slice(kinds, func(i, j int) bool { return kinds[i] < kinds[j] })
	for _, k := range kinds {
		b.WriteString(fmt.Sprintf("| %s | %d |\n", k, counts[k]))
	}
	return b.String(), nil
}

type hypothesesBlock struct{}

func (hypothesesBlock) Type() string { return "hypotheses" }
func (hypothesesBlock) RenderReportBlock(ctx plugin.ReportBlockContext) (string, error) {
	var b strings.Builder
	b.WriteString("## Hypotheses\n\n")
	count := 0
	for _, n := range nodesFor(ctx, graph.KindHypothesis) {
		h := n.Source.(*spec.HypothesisSpec)
		b.WriteString(fmt.Sprintf("- **%s** (%s, %s): %s\n", h.ID, h.Status, h.Confidence, h.Claim))
		count++
	}
	if count == 0 {
		b.WriteString("- No hypotheses selected.\n")
	}
	return b.String(), nil
}

type experimentsBlock struct{}

func (experimentsBlock) Type() string { return "experiments" }
func (experimentsBlock) RenderReportBlock(ctx plugin.ReportBlockContext) (string, error) {
	var b strings.Builder
	b.WriteString("## Experiments\n\n")
	count := 0
	for _, n := range nodesFor(ctx, graph.KindExperiment) {
		e := n.Source.(*spec.ExperimentSpec)
		b.WriteString(fmt.Sprintf("- **%s** (%s): %s\n", e.ID, e.Status, e.Title))
		if len(e.Metrics) > 0 {
			b.WriteString("  - Metrics: ")
			parts := []string{}
			for _, m := range e.Metrics {
				parts = append(parts, m.Name)
			}
			b.WriteString(strings.Join(parts, ", ") + "\n")
		}
		count++
	}
	if count == 0 {
		b.WriteString("- No experiments selected.\n")
	}
	return b.String(), nil
}

type evidenceBlock struct{}

func (evidenceBlock) Type() string { return "evidence" }
func (evidenceBlock) RenderReportBlock(ctx plugin.ReportBlockContext) (string, error) {
	var b strings.Builder
	b.WriteString("## Evidence\n\n")
	count := 0
	for _, n := range nodesFor(ctx, graph.KindEvidence) {
		e := n.Source.(*spec.EvidenceSpec)
		b.WriteString(fmt.Sprintf("- **%s** (%s/%s): %s\n", e.ID, e.Kind, e.Status, e.Summary))
		count++
	}
	if count == 0 {
		b.WriteString("- No evidence selected.\n")
	}
	return b.String(), nil
}

type decisionsBlock struct{}

func (decisionsBlock) Type() string { return "decisions" }
func (decisionsBlock) RenderReportBlock(ctx plugin.ReportBlockContext) (string, error) {
	var b strings.Builder
	b.WriteString("## Decisions\n\n")
	count := 0
	for _, n := range nodesFor(ctx, graph.KindDecision) {
		d := n.Source.(*spec.DecisionSpec)
		conclusion := strings.TrimSpace(d.Conclusion)
		if conclusion == "" {
			conclusion = "TBD"
		}
		b.WriteString(fmt.Sprintf("- **%s** (%s, %s): %s\n", d.ID, d.Status, d.Confidence, conclusion))
		count++
	}
	if count == 0 {
		b.WriteString("- No decisions selected.\n")
	}
	return b.String(), nil
}

type sourceCardsBlock struct{}

func (sourceCardsBlock) Type() string { return "source-cards" }
func (sourceCardsBlock) RenderReportBlock(ctx plugin.ReportBlockContext) (string, error) {
	var b strings.Builder
	b.WriteString("## Source Cards\n\n")
	count := 0
	for _, n := range nodesFor(ctx, graph.KindSource) {
		s := n.Source.(*spec.SourceSpec)
		loc := s.URL
		if loc == "" {
			loc = s.LocalPath
		}
		b.WriteString(fmt.Sprintf("### %s\n\n- ID: `%s`\n- Kind: `%s`\n- Status: `%s`\n- Location: `%s`\n\n", s.Title, s.ID, s.Kind, s.Status, loc))
		for _, c := range s.Claims {
			b.WriteString(fmt.Sprintf("- Claim `%s` (%s): %s\n", c.ID, c.Confidence, c.Text))
		}
		b.WriteString("\n")
		count++
	}
	if count == 0 {
		b.WriteString("- No sources selected.\n")
	}
	return b.String(), nil
}

type codesignMetricsBlock struct{}

func (codesignMetricsBlock) Type() string { return "codesign-metrics" }
func (codesignMetricsBlock) RenderReportBlock(ctx plugin.ReportBlockContext) (string, error) {
	var b strings.Builder
	b.WriteString("## Codesign Metrics\n\n")
	b.WriteString("| Evidence | Backend | Metric | Value | Unit |\n")
	b.WriteString("| --- | --- | --- | --- | --- |\n")
	count := 0
	for _, n := range nodesFor(ctx, graph.KindEvidence) {
		e := n.Source.(*spec.EvidenceSpec)
		if e.Kind != "codesign_run_manifest" {
			continue
		}
		backend, _ := e.Metadata["backend"].(string)
		for _, metric := range metadataMetrics(e.Metadata["metrics"]) {
			b.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s |\n", e.ID, backend, metric.ID, formatMetricValue(metric.Value), metric.Unit))
			count++
		}
	}
	if count == 0 {
		return "## Codesign Metrics\n\n- No codesign metric evidence selected.\n", nil
	}
	return b.String(), nil
}

type metricRow struct {
	ID    string
	Value any
	Unit  string
}

func metadataMetrics(v any) []metricRow {
	items, ok := v.([]any)
	if !ok {
		return nil
	}
	out := []metricRow{}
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
		unit, _ := m["unit"].(string)
		out = append(out, metricRow{ID: id, Value: m["value"], Unit: unit})
	}
	return out
}

func formatMetricValue(v any) string {
	switch x := v.(type) {
	case spec.JsonObject:
		b, err := json.Marshal(map[string]any(x))
		if err == nil {
			return string(b)
		}
	case map[string]any:
		b, err := json.Marshal(x)
		if err == nil {
			return string(b)
		}
	}
	return fmt.Sprint(v)
}

type risksBlock struct{}

func (risksBlock) Type() string { return "risks" }
func (risksBlock) RenderReportBlock(ctx plugin.ReportBlockContext) (string, error) {
	var b strings.Builder
	b.WriteString("## Risks and Reversal Conditions\n\n")
	count := 0
	for _, n := range nodesFor(ctx) {
		switch v := n.Source.(type) {
		case *spec.DecisionSpec:
			if strings.TrimSpace(v.ReversalCondition) != "" {
				b.WriteString(fmt.Sprintf("- **%s**: %s\n", v.ID, v.ReversalCondition))
				count++
			}
		case *spec.HypothesisSpec:
			if strings.TrimSpace(v.ReversalCondition) != "" {
				b.WriteString(fmt.Sprintf("- **%s**: %s\n", v.ID, v.ReversalCondition))
				count++
			}
		case *spec.WorkPackageSpec:
			if v.Status == spec.StatusBlocked {
				b.WriteString(fmt.Sprintf("- **%s** is blocked: %s\n", v.ID, v.Title))
				count++
			}
		}
	}
	if count == 0 {
		b.WriteString("- No explicit risks or reversal conditions selected.\n")
	}
	return b.String(), nil
}
