package cmds

import (
	"fmt"

	"github.com/go-go-golems/researchctl/pkg/research/projectio"
	"github.com/go-go-golems/researchctl/pkg/research/rules"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
	"github.com/spf13/cobra"
)

func NewCheckDoneCommand() *cobra.Command {
	var projectPath string
	var output string
	cmd := &cobra.Command{
		Use:   "check-done <entity-id>",
		Short: "Run completion review rules for one entity",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if projectPath == "" {
				return fmt.Errorf("--project is required")
			}
			project, err := projectio.LoadProject(cmd.Context(), projectPath)
			if err != nil {
				return err
			}
			result, err := rules.CheckEntity(project, spec.ID(args[0]), nil)
			if err != nil {
				return err
			}
			if err := writeOutput(cmd.OutOrStdout(), output, result); err != nil {
				return err
			}
			if !result.OK {
				return fmt.Errorf("completion check failed for %s with %d finding(s)", args[0], len(result.Findings))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&projectPath, "project", "", "Project file to inspect (.yaml, .json, .js, .cjs)")
	cmd.Flags().StringVarP(&output, "output", "o", "json", "Output format: json or yaml")
	_ = cmd.MarkFlagRequired("project")
	return cmd
}
