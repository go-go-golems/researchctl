package cmds

import (
	"fmt"

	"github.com/go-go-golems/researchctl/pkg/research/filesystem"
	"github.com/go-go-golems/researchctl/pkg/research/projectio"
	"github.com/go-go-golems/researchctl/pkg/research/validate"
	"github.com/spf13/cobra"
)

func NewApplyCommand() *cobra.Command {
	var dryRun bool
	var force bool
	var outDir string
	var output string
	cmd := &cobra.Command{
		Use:   "apply <project>",
		Short: "Apply a research project graph to deterministic local files",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			project, err := projectio.LoadProject(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			validation := validate.ValidateProject(project)
			if !validation.OK() {
				_ = writeOutput(cmd.OutOrStdout(), output, validation)
				return fmt.Errorf("validation failed with %d issue(s)", len(validation.Issues))
			}
			plan, err := filesystem.BuildPlan(project, filesystem.Options{RootDir: outDir, Force: force})
			if err != nil {
				return err
			}
			if dryRun {
				return writeOutput(cmd.OutOrStdout(), output, plan)
			}
			result, err := filesystem.Execute(cmd.Context(), plan)
			if err != nil {
				return err
			}
			return writeOutput(cmd.OutOrStdout(), output, result)
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview planned filesystem changes without writing files")
	cmd.Flags().BoolVar(&force, "force", false, "Overwrite existing non-generated files")
	cmd.Flags().StringVar(&outDir, "out", ".", "Output root directory")
	cmd.Flags().StringVarP(&output, "output", "o", "json", "Output format: json or yaml")
	return cmd
}
