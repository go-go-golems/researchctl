package cmds

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/go-go-golems/researchctl/internal/labsqlite"
	"github.com/go-go-golems/researchctl/pkg/lab"
	"github.com/go-go-golems/researchctl/pkg/lab/processrunner"
	"github.com/spf13/cobra"
)

func NewExperimentExecuteSpecCommand() *cobra.Command {
	var projectPath, databasePath, experimentID, runnerExecutable, runnerName, runnerVersion, output string
	var runnerArgs, secretEnvironmentVariables []string
	var maxAttempts int
	var timeout, runnerCancellationGrace time.Duration
	command := &cobra.Command{
		Use:   "execute-spec <specification.json>",
		Short: "Execute one domain-neutral laboratory specification through an external runner",
		Args:  cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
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
			specification, err := lab.ReadSpecificationRecord(args[0])
			if err != nil {
				return fmt.Errorf("read execution specification: %w", err)
			}
			database, err := resolveLabDatabase(projectPath, databasePath)
			if err != nil {
				return err
			}
			store, err := labsqlite.Open(command.Context(), database, labsqlite.ModeExecute)
			if err != nil {
				return err
			}
			defer func() { _ = store.Close() }()
			if err := store.RequireProject(command.Context(), string(project.ID)); err != nil {
				return err
			}
			secretCanaries := make([]string, 0, len(secretEnvironmentVariables))
			for _, name := range secretEnvironmentVariables {
				value, ok := os.LookupEnv(name)
				if !ok || value == "" {
					return fmt.Errorf("secret environment variable %q is unset or empty", name)
				}
				secretCanaries = append(secretCanaries, value)
			}
			runner, err := processrunner.New(processrunner.Config{
				Command:        append([]string{runnerExecutable}, runnerArgs...),
				SecretCanaries: secretCanaries,
				Runner:         lab.RunnerRecord{Name: runnerName, ResolvedVersion: runnerVersion},
				Domains: []lab.DomainVersion{{
					Domain: specification.CanonicalIdentity.Domain, SchemaVersion: specification.CanonicalIdentity.DomainSchemaVersion,
				}},
				CancellationGracePeriod: runnerCancellationGrace,
			})
			if err != nil {
				return err
			}
			laboratory, err := labsqlite.NewLaboratory(store)
			if err != nil {
				return err
			}
			result, executeErr := laboratory.Execute(command.Context(), *specification, string(project.ID), experimentID, runner, lab.ExecuteOptions{
				MaxAttempts: maxAttempts,
				Timeout:     timeout,
				Environment: processrunner.Environment(secretEnvironmentVariables...),
			})
			if result != nil {
				if err := writeOutput(command.OutOrStdout(), output, result); err != nil {
					return err
				}
			}
			return executeErr
		},
	}
	addLabPathFlags(command, &projectPath, &databasePath)
	command.Flags().StringVar(&experimentID, "experiment-id", "", "Project experiment ID receiving the run evidence")
	command.Flags().StringVar(&runnerExecutable, "runner-command", "", "External runner executable")
	command.Flags().StringSliceVar(&runnerArgs, "runner-arg", nil, "Argument passed directly to the runner executable (repeatable)")
	command.Flags().StringSliceVar(&secretEnvironmentVariables, "secret-env", nil, "Inherited secret environment variable whose value must never appear in worker output (repeatable)")
	command.Flags().StringVar(&runnerName, "runner-name", "", "Expected runner name advertised by the worker")
	command.Flags().StringVar(&runnerVersion, "runner-version", "", "Expected resolved runner version advertised by the worker")
	command.Flags().IntVar(&maxAttempts, "max-attempts", 1, "Maximum attempts")
	command.Flags().DurationVar(&timeout, "timeout", 0, "Per-attempt timeout")
	command.Flags().DurationVar(&runnerCancellationGrace, "runner-cancel-grace", 7*time.Second, "Grace period for an external runner to cancel subordinate work before forced termination")
	command.Flags().StringVarP(&output, "output", "o", "yaml", "Output format: json or yaml")
	_ = command.MarkFlagRequired("experiment-id")
	_ = command.MarkFlagRequired("runner-command")
	_ = command.MarkFlagRequired("runner-name")
	_ = command.MarkFlagRequired("runner-version")
	return command
}
