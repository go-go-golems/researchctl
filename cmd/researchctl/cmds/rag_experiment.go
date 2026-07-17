package cmds

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/go-go-golems/researchctl/internal/labsqlite"
	"github.com/go-go-golems/researchctl/pkg/lab"
	"github.com/go-go-golems/researchctl/pkg/rag/experimentjs"
	ragrunner "github.com/go-go-golems/researchctl/pkg/rag/labrunner"
	ragspec "github.com/go-go-golems/researchctl/pkg/rag/spec"
	"github.com/spf13/cobra"
)

func NewExperimentRunRAGCommand() *cobra.Command {
	var projectPath, databasePath, inputsPath, ttcDatabase, experimentID, runnerExecutable, output string
	var runnerArgs []string
	var maxAttempts int
	var timeout time.Duration
	var embedder, reranker bool
	cmd := &cobra.Command{
		Use:   "run-rag <exported-specification.js>",
		Short: "Execute one exported RAG specification through an external observation runner",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			project, err := loadValidProject(projectPath)
			if err != nil {
				return err
			}
			if strings.TrimSpace(experimentID) == "" {
				return fmt.Errorf("--experiment-id is required")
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
			domain, err := experimentjs.LoadSpec(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			inputs, err := readRAGInputs(inputsPath)
			if err != nil {
				return err
			}
			provenance, err := lab.CanonicalJSON(map[string]any{"adapter": ragrunner.RunnerVersion, "source": args[0]})
			if err != nil {
				return err
			}
			specification, err := ragspec.BuildSpecification(*domain, inputs, provenance)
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
			var catalog *ragrunner.TTCSQLiteCatalog
			if ttcDatabase != "" {
				catalog, err = ragrunner.OpenTTCSQLiteCatalog(cmd.Context(), ttcDatabase)
				if err != nil {
					return err
				}
				defer func() { _ = catalog.Close() }()
			}
			resolver := &ragrunner.VerifiedInputResolver{ArtifactRoot: store.ArtifactRoot(), Catalog: catalog}
			process := &ragrunner.ProcessExecutor{Command: append([]string{runnerExecutable}, runnerArgs...), CapabilitiesValue: ragrunner.Capabilities{EmbedderConfigured: embedder, RerankerConfigured: reranker}}
			laboratory, err := labsqlite.NewLaboratory(store)
			if err != nil {
				return err
			}
			result, executeErr := laboratory.Execute(cmd.Context(), specification, string(project.ID), experimentID, ragrunner.New(resolver, process), lab.ExecuteOptions{MaxAttempts: maxAttempts, Timeout: timeout, Environment: ragrunner.Environment()})
			if result != nil {
				if err := writeOutput(cmd.OutOrStdout(), output, result); err != nil {
					return err
				}
			}
			return executeErr
		},
	}
	addLabPathFlags(cmd, &projectPath, &databasePath)
	cmd.Flags().StringVar(&inputsPath, "inputs", "", "JSON file containing the immutable RAG input references")
	cmd.Flags().StringVar(&ttcDatabase, "ttc-database", "", "Read-only TTC catalog database for catalog-backed inputs")
	cmd.Flags().StringVar(&experimentID, "experiment-id", "", "Project experiment ID receiving the run evidence")
	cmd.Flags().StringVar(&runnerExecutable, "runner", "", "RAG stdio runner executable (required)")
	cmd.Flags().StringSliceVar(&runnerArgs, "runner-arg", nil, "Argument passed directly to the runner executable (repeatable)")
	cmd.Flags().BoolVar(&embedder, "runner-has-embedder", false, "Declare that the runner has a compatible query embedder")
	cmd.Flags().BoolVar(&reranker, "runner-has-reranker", false, "Declare that the runner has a compatible reranker")
	cmd.Flags().IntVar(&maxAttempts, "max-attempts", 1, "Maximum attempts for retryable runner failures")
	cmd.Flags().DurationVar(&timeout, "timeout", 0, "Per-attempt execution timeout")
	cmd.Flags().StringVarP(&output, "output", "o", "yaml", "Output format: json or yaml")
	_ = cmd.MarkFlagRequired("inputs")
	_ = cmd.MarkFlagRequired("runner")
	return cmd
}

func readRAGInputs(path string) ([]lab.ArtifactRef, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("RAG inputs path is required")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var inputs []lab.ArtifactRef
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&inputs); err != nil {
		return nil, fmt.Errorf("decode RAG inputs: %w", err)
	}
	return inputs, nil
}
