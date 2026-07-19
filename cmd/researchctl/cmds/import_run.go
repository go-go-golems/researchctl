package cmds

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-go-golems/researchctl/internal/labsqlite"
	"github.com/go-go-golems/researchctl/pkg/lab"
	"github.com/spf13/cobra"
)

func NewImportRunCommand() *cobra.Command {
	var projectPath, databasePath, experimentID, output string
	var dryRun bool
	command := &cobra.Command{
		Use: "import-run RUN_EXPORT", Short: "Verify and atomically import a completed run export", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			project, err := loadValidProject(projectPath)
			if err != nil {
				return err
			}
			found := false
			for _, experiment := range project.Experiments {
				if string(experiment.ID) == experimentID {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("experiment %q does not exist in project %s", experimentID, project.ID)
			}
			exportFile, err := os.Open(args[0])
			if err != nil {
				return err
			}
			export, err := lab.DecodeRunExport(exportFile)
			_ = exportFile.Close()
			if err != nil {
				return fmt.Errorf("decode run export: %w", err)
			}
			baseDir, err := filepath.Abs(filepath.Dir(args[0]))
			if err != nil {
				return err
			}
			digest, _, err := lab.RunExportDigest(*export)
			if err != nil {
				return err
			}
			database, err := resolveLabDatabase(projectPath, databasePath)
			if err != nil {
				return err
			}
			store, err := labsqlite.Open(command.Context(), database, labsqlite.ModeReadWrite)
			if err != nil {
				return err
			}
			defer func() { _ = store.Close() }()
			var artifacts []lab.ArtifactCheck
			if dryRun {
				// Dry-run verifies the source bundle without copying anything.
				artifacts, err = lab.VerifyRunExportArtifacts(baseDir, *export)
				if err != nil {
					return fmt.Errorf("verify run export artifacts: %w", err)
				}
			} else {
				// Stage verified artifacts into the laboratory's own artifact root so
				// the imported run is self-contained and survives relocation/removal
				// of the source bundle. Relative URIs are unchanged.
				artifacts, err = lab.StageImportedArtifacts(store.ArtifactRoot(), baseDir, *export)
				if err != nil {
					return fmt.Errorf("stage run export artifacts: %w", err)
				}
			}
			var plan lab.ImportPlan
			if dryRun {
				plan, err = store.PlanImport(command.Context(), string(project.ID), experimentID, *export, digest, artifacts)
			} else {
				plan, err = store.Import(command.Context(), string(project.ID), experimentID, *export, digest, artifacts)
			}
			if err != nil {
				return err
			}
			return writeOutput(command.OutOrStdout(), output, plan)
		},
	}
	addLabPathFlags(command, &projectPath, &databasePath)
	command.Flags().StringVar(&experimentID, "experiment", "", "Project experiment ID to link to the imported run")
	_ = command.MarkFlagRequired("experiment")
	command.Flags().BoolVar(&dryRun, "dry-run", false, "Verify and print the exact import plan without writing")
	command.Flags().StringVarP(&output, "output", "o", "yaml", "Output format: yaml or json")
	return command
}
