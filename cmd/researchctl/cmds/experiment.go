package cmds

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-go-golems/researchctl/internal/labsqlite"
	"github.com/go-go-golems/researchctl/pkg/codesign/artifacts"
	"github.com/go-go-golems/researchctl/pkg/codesign/experimentjs"
	"github.com/go-go-golems/researchctl/pkg/codesign/labrunner"
	"github.com/go-go-golems/researchctl/pkg/lab"
	"github.com/go-go-golems/researchctl/pkg/research/experimentrun"
	"github.com/go-go-golems/researchctl/pkg/research/projectio"
	"github.com/spf13/cobra"
)

func NewExperimentCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "experiment", Short: "Run and import CPU/GPU codesign experiments"}
	cmd.AddCommand(NewExperimentRunCommand())
	cmd.AddCommand(NewExperimentRunRAGCommand())
	cmd.AddCommand(NewExperimentExecuteSpecCommand())
	cmd.AddCommand(NewExperimentImportManifestCommand())
	cmd.AddCommand(NewImportRunCommand())
	return cmd
}

func NewExperimentRunCommand() *cobra.Command {
	var projectPath, databasePath, output string
	var maxAttempts int
	var timeout time.Duration
	cmd := &cobra.Command{
		Use:   "run <experiment.js>",
		Short: "Execute one codesign specification through the project laboratory",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.ToLower(filepath.Ext(args[0])) != ".js" {
				return fmt.Errorf("codesign experiment loader only accepts .js files, got %q", filepath.Ext(args[0]))
			}
			project, err := loadValidProject(projectPath)
			if err != nil {
				return err
			}
			database, err := resolveLabDatabase(projectPath, databasePath)
			if err != nil {
				return err
			}
			store, err := labsqlite.Open(cmd.Context(), database, labsqlite.ModeExecute)
			if err != nil {
				return err
			}
			defer func() { _ = store.Close() }()
			if err := store.RequireProject(cmd.Context(), string(project.ID)); err != nil {
				return err
			}
			input, err := labrunner.StageProgramInput(store.ArtifactRoot(), args[0])
			if err != nil {
				return err
			}
			stagedProgram, err := lab.ResolveArtifactPath(store.ArtifactRoot(), input.URI)
			if err != nil {
				return err
			}
			runSpec, err := experimentjs.LoadSpec(cmd.Context(), stagedProgram)
			if err != nil {
				return err
			}
			found := false
			for _, experiment := range project.Experiments {
				if string(experiment.ID) == runSpec.ExperimentID {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("experiment %q does not exist in project %s", runSpec.ExperimentID, project.ID)
			}
			specification, err := labrunner.Specification(runSpec, input)
			if err != nil {
				return err
			}
			laboratory, err := labsqlite.NewLaboratory(store)
			if err != nil {
				return err
			}
			result, executeErr := laboratory.Execute(cmd.Context(), specification, string(project.ID), runSpec.ExperimentID, labrunner.New(), lab.ExecuteOptions{MaxAttempts: maxAttempts, Timeout: timeout, Environment: labrunner.Environment()})
			if result != nil {
				if err := writeOutput(cmd.OutOrStdout(), output, result); err != nil {
					return err
				}
			}
			return executeErr
		},
	}
	addLabPathFlags(cmd, &projectPath, &databasePath)
	cmd.Flags().IntVar(&maxAttempts, "max-attempts", 1, "Maximum attempts for retryable runner failures")
	cmd.Flags().DurationVar(&timeout, "timeout", 0, "Per-attempt execution timeout (zero disables timeout)")
	cmd.Flags().StringVarP(&output, "output", "o", "yaml", "Output format: json or yaml")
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
