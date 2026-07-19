package cmds

import (
	"github.com/go-go-golems/researchctl/pkg/research/projectio"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
	"github.com/spf13/cobra"
)

type statusSummary struct {
	ID       spec.ID        `json:"id" yaml:"id"`
	Name     string         `json:"name" yaml:"name"`
	Counts   map[string]int `json:"counts" yaml:"counts"`
	Statuses map[string]int `json:"statuses" yaml:"statuses"`
}

func NewStatusCommand() *cobra.Command {
	var projectPath, output string
	cmd := &cobra.Command{Use: "status", Short: "Summarize a research project graph", RunE: func(cmd *cobra.Command, args []string) error {
		p, err := projectio.LoadProject(cmd.Context(), projectPath)
		if err != nil {
			return err
		}
		return writeOutput(cmd.OutOrStdout(), output, summarize(p))
	}}
	cmd.Flags().StringVar(&projectPath, "project", "project.yaml", "Project file path")
	cmd.Flags().StringVarP(&output, "output", "o", "json", "Output format: json or yaml")
	return cmd
}

func summarize(p *spec.ResearchProjectSpec) statusSummary {
	s := statusSummary{ID: p.ID, Name: p.Name, Counts: map[string]int{}, Statuses: map[string]int{}}
	s.Counts["goals"] = len(p.Goals)
	s.Counts["questions"] = len(p.Questions)
	s.Counts["hypotheses"] = len(p.Hypotheses)
	s.Counts["workPackages"] = len(p.WorkPackages)
	s.Counts["experiments"] = len(p.Experiments)
	s.Counts["sources"] = len(p.Sources)
	s.Counts["evidence"] = len(p.Evidence)
	s.Counts["decisions"] = len(p.Decisions)
	s.Counts["reports"] = len(p.Reports)
	s.Counts["reviewRules"] = len(p.ReviewRules)
	s.Counts["views"] = len(p.Views)
	for _, g := range p.Goals {
		s.Statuses[string(g.Status)]++
	}
	for _, q := range p.Questions {
		s.Statuses[string(q.Status)]++
	}
	for _, wp := range p.WorkPackages {
		s.Statuses[string(wp.Status)]++
	}
	for _, e := range p.Experiments {
		s.Statuses[string(e.Status)]++
	}
	for _, r := range p.Reports {
		s.Statuses[string(r.Status)]++
	}
	return s
}
