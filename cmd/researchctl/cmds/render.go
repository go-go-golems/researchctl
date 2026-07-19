package cmds

import (
	"fmt"

	"github.com/go-go-golems/researchctl/pkg/research/projectio"
	"github.com/go-go-golems/researchctl/pkg/research/render"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
	"github.com/spf13/cobra"
)

func NewRenderCommand() *cobra.Command {
	var projectPath string
	cmd := &cobra.Command{
		Use:   "render <report-id>",
		Short: "Render a project report to Markdown",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if projectPath == "" {
				return fmt.Errorf("--project is required")
			}
			project, err := projectio.LoadProject(cmd.Context(), projectPath)
			if err != nil {
				return err
			}
			markdown, err := render.RenderReport(project, spec.ID(args[0]), nil)
			if err != nil {
				return err
			}
			_, err = fmt.Fprint(cmd.OutOrStdout(), markdown)
			return err
		},
	}
	cmd.Flags().StringVar(&projectPath, "project", "", "Project file to render (.yaml, .json, .js, .cjs)")
	_ = cmd.MarkFlagRequired("project")
	return cmd
}
