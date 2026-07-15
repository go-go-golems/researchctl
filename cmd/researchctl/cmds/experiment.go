package cmds

import (
	"fmt"

	"github.com/go-go-golems/researchctl/pkg/codesign/artifacts"
	"github.com/go-go-golems/researchctl/pkg/codesign/experimentjs"
	"github.com/go-go-golems/researchctl/pkg/research/experimentrun"
	"github.com/go-go-golems/researchctl/pkg/research/projectio"
	"github.com/spf13/cobra"
)

func NewExperimentCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "experiment", Short: "Run and import CPU/GPU codesign experiments"}
	cmd.AddCommand(NewExperimentRunCommand())
	cmd.AddCommand(NewExperimentImportManifestCommand())
	cmd.AddCommand(NewImportRunCommand())
	return cmd
}

func NewExperimentRunCommand() *cobra.Command {
	var outDir string
	var output string
	var writeEvents bool
	var runID string
	var projectID string
	var strict bool
	cmd := &cobra.Command{
		Use:   "run <experiment.js>",
		Short: "Run a JavaScript codesign experiment program",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := experimentjs.RunFile(cmd.Context(), experimentjs.Options{
				EntryPath: args[0],
				OutDir:    outDir,
				Events:    writeEvents,
				ProjectID: projectID,
				RunID:     runID,
				Strict:    strict,
			})
			if err != nil {
				return err
			}
			return writeOutput(cmd.OutOrStdout(), output, result)
		},
	}
	cmd.Flags().StringVar(&outDir, "out", ".", "Output root directory for experiment artifacts")
	cmd.Flags().StringVarP(&output, "output", "o", "yaml", "Output format: json or yaml")
	cmd.Flags().BoolVar(&writeEvents, "events", false, "Write full events trace")
	cmd.Flags().StringVar(&runID, "run-id", "", "Optional run ID hint exposed to the JavaScript runtime context")
	cmd.Flags().StringVar(&projectID, "project-id", "", "Optional project ID recorded by experiment scripts when writing artifacts")
	cmd.Flags().BoolVar(&strict, "strict", false, "Expose strict mode in the JavaScript runtime context")
	return cmd
}

func NewExperimentImportManifestCommand() *cobra.Command {
	var output string
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "import-manifest <project> <manifest>",
		Short: "Plan research graph patches from a generated codesign run manifest",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !dryRun {
				return fmt.Errorf("import-manifest only supports --dry-run in this phase")
			}
			project, err := projectio.LoadProject(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			manifest, err := artifacts.ReadManifest(args[1])
			if err != nil {
				return err
			}
			plan, err := experimentrun.PlanManifestImport(project, manifest, experimentrun.Options{ManifestPath: args[1]})
			if err != nil {
				return err
			}
			return writeOutput(cmd.OutOrStdout(), output, plan)
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview graph patches without mutating the project")
	cmd.Flags().StringVarP(&output, "output", "o", "json", "Output format: json or yaml")
	return cmd
}
