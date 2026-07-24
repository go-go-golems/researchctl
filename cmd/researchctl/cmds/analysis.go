package cmds

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-go-golems/researchctl/internal/labsqlite"
	"github.com/go-go-golems/researchctl/pkg/experimentanalysis"
	"github.com/go-go-golems/researchctl/pkg/lab"
	"github.com/spf13/cobra"
)

func NewAnalysisCommand() *cobra.Command {
	root := &cobra.Command{Use: "analysis", Short: "Run reproducible analysis over immutable laboratory records"}
	root.AddCommand(newAnalysisValidateCommand(), newAnalysisRunCommand(), newAnalysisShowCommand(), newAnalysisRenderCommand())
	return root
}
func newAnalysisValidateCommand() *cobra.Command {
	var output string
	command := &cobra.Command{Use: "validate <analysis.js>", Short: "Validate a closed JavaScript analysis specification", Args: cobra.ExactArgs(1), RunE: func(command *cobra.Command, args []string) error {
		spec, digest, err := experimentanalysis.LoadSpec(command.Context(), args[0])
		if err != nil {
			return err
		}
		return writeOutput(command.OutOrStdout(), output, map[string]any{"valid": true, "analysisId": spec.ID, "sourceDigest": digest})
	}}
	command.Flags().StringVarP(&output, "output", "o", "yaml", "Output format: json or yaml")
	return command
}
func newAnalysisRunCommand() *cobra.Command {
	var projectPath, databasePath, experimentID, root, output string
	command := &cobra.Command{Use: "run <analysis.js>", Short: "Build an immutable dataset and publish deterministic analysis artifacts", Args: cobra.ExactArgs(1), RunE: func(command *cobra.Command, args []string) error {
		project, err := loadValidProject(projectPath)
		if err != nil {
			return err
		}
		database, err := resolveLabDatabase(projectPath, databasePath)
		if err != nil {
			return err
		}
		store, err := labsqlite.Open(command.Context(), database, labsqlite.ModeReadOnly)
		if err != nil {
			return err
		}
		defer func() { _ = store.Close() }()
		if err := store.RequireProject(command.Context(), string(project.ID)); err != nil {
			return err
		}
		exports, err := analysisExports(command, store, string(project.ID), experimentID)
		if err != nil {
			return err
		}
		dataset, err := experimentanalysis.BuildDataset(string(project.ID), experimentID, exports)
		if err != nil {
			return err
		}
		spec, sourceDigest, err := experimentanalysis.LoadSpec(command.Context(), args[0])
		if err != nil {
			return err
		}
		dataset, err = experimentanalysis.SelectMetrics(dataset, spec)
		if err != nil {
			return err
		}
		result, err := experimentanalysis.Analyze(dataset, spec, sourceDigest)
		if err != nil {
			return err
		}
		published, dir, err := experimentanalysis.Publish(root, dataset, result)
		if err != nil {
			return err
		}
		return writeOutput(command.OutOrStdout(), output, map[string]any{"analysisId": published.ID, "artifactId": filepath.Base(dir), "resultDigest": published.Digest, "datasetDigest": dataset.Digest, "sourceDigest": sourceDigest, "directory": dir, "rows": published.Rows, "files": published.Files})
	}}
	addLabPathFlags(command, &projectPath, &databasePath)
	command.Flags().StringVar(&experimentID, "experiment", "", "Exact experiment ID")
	command.Flags().StringVar(&root, "output-root", "analysis", "Immutable analysis artifact root")
	command.Flags().StringVarP(&output, "output", "o", "yaml", "Output format: json or yaml")
	_ = command.MarkFlagRequired("experiment")
	return command
}
func analysisExports(command *cobra.Command, store *labsqlite.Store, projectID, experimentID string) ([]lab.RunExport, error) {
	items, err := store.ListRuns(command.Context())
	if err != nil {
		return nil, err
	}
	exports := []lab.RunExport{}
	for _, item := range items {
		details, err := store.GetRunDetails(command.Context(), item.RunID)
		if err != nil {
			return nil, err
		}
		matched := false
		for _, link := range details.ProjectLinks {
			if link.ProjectID == projectID && link.ExperimentID == experimentID {
				matched = true
				break
			}
		}
		if matched {
			exports = append(exports, *details.Export)
		}
	}
	if len(exports) == 0 {
		return nil, fmt.Errorf("experiment %s has no terminal runs", experimentID)
	}
	return exports, nil
}
func newAnalysisShowCommand() *cobra.Command {
	var root, output string
	command := &cobra.Command{Use: "show <analysis-id> <artifact-id>", Short: "Show an immutable analysis result manifest", Args: cobra.ExactArgs(2), RunE: func(command *cobra.Command, args []string) error {
		body, err := os.ReadFile(filepath.Join(root, args[0], args[1], "result.json"))
		if err != nil {
			return err
		}
		var value any
		if err := json.Unmarshal(body, &value); err != nil {
			return err
		}
		return writeOutput(command.OutOrStdout(), output, value)
	}}
	command.Flags().StringVar(&root, "output-root", "analysis", "Immutable analysis artifact root")
	command.Flags().StringVarP(&output, "output", "o", "yaml", "Output format: json or yaml")
	return command
}
func newAnalysisRenderCommand() *cobra.Command {
	var root string
	command := &cobra.Command{Use: "render <analysis-id> <artifact-id>", Short: "Render the immutable Markdown report", Args: cobra.ExactArgs(2), RunE: func(command *cobra.Command, args []string) error {
		body, err := os.ReadFile(filepath.Join(root, args[0], args[1], "report.md"))
		if err != nil {
			return err
		}
		_, err = command.OutOrStdout().Write(body)
		return err
	}}
	command.Flags().StringVar(&root, "output-root", "analysis", "Immutable analysis artifact root")
	return command
}
