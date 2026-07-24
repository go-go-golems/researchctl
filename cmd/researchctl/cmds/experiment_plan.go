package cmds

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/go-go-golems/researchctl/internal/labsqlite"
	"github.com/go-go-golems/researchctl/pkg/experimentplan"
	"github.com/go-go-golems/researchctl/pkg/experimentplanjs"
	"github.com/go-go-golems/researchctl/pkg/experimentservice"
	"github.com/go-go-golems/researchctl/pkg/lab"
	"github.com/go-go-golems/researchctl/pkg/lab/processrunner"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
	"github.com/spf13/cobra"
)

func NewExperimentValidatePlanCommand() *cobra.Command {
	var output string
	command := &cobra.Command{Use: "validate-plan <plan.js>", Short: "Validate and canonicalize a pure JavaScript experiment plan", Args: cobra.ExactArgs(1), RunE: func(command *cobra.Command, args []string) error {
		plan, err := experimentplanjs.Load(command.Context(), args[0])
		if err != nil {
			return err
		}
		_, digest, err := experimentplan.Canonical(*plan)
		if err != nil {
			return err
		}
		return writeOutput(command.OutOrStdout(), output, map[string]any{"valid": true, "planId": plan.ID, "planDigest": digest, "caseCount": len(plan.Cases)})
	}}
	command.Flags().StringVarP(&output, "output", "o", "yaml", "Output format: json or yaml")
	return command
}

func NewExperimentExplainPlanCommand() *cobra.Command {
	var output string
	command := &cobra.Command{Use: "explain-plan <plan.js>", Short: "Explain canonical cases, factors, replicates, and execution order", Args: cobra.ExactArgs(1), RunE: func(command *cobra.Command, args []string) error {
		plan, err := experimentplanjs.Load(command.Context(), args[0])
		if err != nil {
			return err
		}
		explanation, err := experimentplan.Explain(*plan)
		if err != nil {
			return err
		}
		return writeOutput(command.OutOrStdout(), output, explanation)
	}}
	command.Flags().StringVarP(&output, "output", "o", "yaml", "Output format: json or yaml")
	return command
}

type planRunnerFlags struct {
	projectPath, databasePath                   string
	runnerExecutable, runnerName, runnerVersion string
	runnerArgs, secretEnvironmentVariables      []string
	maxAttempts                                 int
	timeout, runnerCancellationGrace            time.Duration
	output                                      string
}

func NewExperimentRunPlanCommand() *cobra.Command {
	var flags planRunnerFlags
	command := &cobra.Command{Use: "run-plan <plan.js>", Short: "Execute a generic experiment plan through the authoritative laboratory", Args: cobra.ExactArgs(1), RunE: func(command *cobra.Command, args []string) error {
		project, plan, err := loadProjectAndPlan(command, flags.projectPath, args[0])
		if err != nil {
			return err
		}
		database, err := resolveLabDatabase(flags.projectPath, flags.databasePath)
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
		laboratory, err := labsqlite.NewLaboratory(store)
		if err != nil {
			return err
		}
		runner, environment, err := buildPlanRunner(*plan, flags)
		if err != nil {
			return err
		}
		result, executeErr := experimentservice.Execute(command.Context(), laboratory, string(project.ID), *plan, runner, experimentservice.Options{MaxAttempts: flags.maxAttempts, Timeout: flags.timeout, Environment: environment})
		if result != nil {
			if err := writeOutput(command.OutOrStdout(), flags.output, result); err != nil {
				return err
			}
		}
		return executeErr
	}}
	addPlanRunnerFlags(command, &flags)
	return command
}

func NewExperimentPlanStatusCommand() *cobra.Command {
	var projectPath, databasePath, output string
	command := &cobra.Command{Use: "plan-status <plan.js>", Short: "Inspect desired, pending, active, and terminal plan runs", Args: cobra.ExactArgs(1), RunE: func(command *cobra.Command, args []string) error {
		project, plan, err := loadProjectAndPlan(command, projectPath, args[0])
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
		laboratory, err := labsqlite.NewLaboratory(store)
		if err != nil {
			return err
		}
		status, err := experimentservice.Inspect(command.Context(), laboratory, string(project.ID), *plan)
		if err != nil {
			return err
		}
		return writeOutput(command.OutOrStdout(), output, status)
	}}
	addLabPathFlags(command, &projectPath, &databasePath)
	command.Flags().StringVarP(&output, "output", "o", "yaml", "Output format: json or yaml")
	return command
}

func NewExperimentRerunCommand() *cobra.Command {
	var flags planRunnerFlags
	var reason string
	command := &cobra.Command{Use: "rerun <run-id>", Short: "Create an explicit child run from an existing terminal run", Args: cobra.ExactArgs(1), RunE: func(command *cobra.Command, args []string) error {
		if strings.TrimSpace(reason) == "" {
			return fmt.Errorf("--reason is required")
		}
		project, err := loadValidProject(flags.projectPath)
		if err != nil {
			return err
		}
		database, err := resolveLabDatabase(flags.projectPath, flags.databasePath)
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
		details, err := store.GetRunDetails(command.Context(), args[0])
		if err != nil {
			return err
		}
		if len(details.ProjectLinks) != 1 || details.ProjectLinks[0].ProjectID != string(project.ID) {
			return fmt.Errorf("run %s must have exactly one link to project %s", args[0], project.ID)
		}
		link := details.ProjectLinks[0]
		casePlan := experimentplan.ExperimentPlan{Cases: []experimentplan.ExperimentCase{{Specification: details.Export.Specification}}}
		runner, environment, err := buildPlanRunner(casePlan, flags)
		if err != nil {
			return err
		}
		environment, err = rerunEnvironment(environment, args[0], reason)
		if err != nil {
			return err
		}
		laboratory, err := labsqlite.NewLaboratory(store)
		if err != nil {
			return err
		}
		result, executeErr := laboratory.Execute(command.Context(), details.Export.Specification, string(project.ID), link.ExperimentID, runner, lab.ExecuteOptions{Run: lab.RunOptions{ParentRunID: args[0]}, MaxAttempts: flags.maxAttempts, Timeout: flags.timeout, Environment: environment})
		if result != nil {
			response := map[string]any{"reason": reason, "parentRunId": args[0], "execution": result}
			if err := writeOutput(command.OutOrStdout(), flags.output, response); err != nil {
				return err
			}
		}
		return executeErr
	}}
	addPlanRunnerFlags(command, &flags)
	command.Flags().StringVar(&reason, "reason", "", "Stable operator reason for creating the child run")
	_ = command.MarkFlagRequired("reason")
	return command
}

func rerunEnvironment(environment json.RawMessage, parentRunID, reason string) (json.RawMessage, error) {
	values := map[string]any{}
	if len(environment) > 0 {
		if err := json.Unmarshal(environment, &values); err != nil {
			return nil, err
		}
	}
	values["researchctlRerun"] = map[string]string{"parentRunId": parentRunID, "reason": reason}
	return json.Marshal(values)
}

func addPlanRunnerFlags(command *cobra.Command, flags *planRunnerFlags) {
	addLabPathFlags(command, &flags.projectPath, &flags.databasePath)
	command.Flags().StringVar(&flags.runnerExecutable, "runner-command", "", "External runner executable")
	command.Flags().StringSliceVar(&flags.runnerArgs, "runner-arg", nil, "Argument passed directly to the runner executable (repeatable)")
	command.Flags().StringSliceVar(&flags.secretEnvironmentVariables, "secret-env", nil, "Inherited secret environment variable whose value must never appear in worker output (repeatable)")
	command.Flags().StringVar(&flags.runnerName, "runner-name", "", "Expected runner name advertised by the worker")
	command.Flags().StringVar(&flags.runnerVersion, "runner-version", "", "Expected resolved runner version advertised by the worker")
	command.Flags().IntVar(&flags.maxAttempts, "max-attempts", 1, "Maximum attempts per scientific replicate")
	command.Flags().DurationVar(&flags.timeout, "timeout", 0, "Per-attempt timeout")
	command.Flags().DurationVar(&flags.runnerCancellationGrace, "runner-cancel-grace", 7*time.Second, "Grace period for an external runner to cancel subordinate work before forced termination")
	command.Flags().StringVarP(&flags.output, "output", "o", "yaml", "Output format: json or yaml")
	_ = command.MarkFlagRequired("runner-command")
	_ = command.MarkFlagRequired("runner-name")
	_ = command.MarkFlagRequired("runner-version")
}

func loadProjectAndPlan(command *cobra.Command, projectPath, planPath string) (*spec.ResearchProjectSpec, *experimentplan.ExperimentPlan, error) {
	project, err := loadValidProject(projectPath)
	if err != nil {
		return nil, nil, err
	}
	plan, err := experimentplanjs.Load(command.Context(), planPath)
	if err != nil {
		return nil, nil, err
	}
	for _, experiment := range project.Experiments {
		if string(experiment.ID) == plan.ExperimentID {
			return project, plan, nil
		}
	}
	return nil, nil, fmt.Errorf("experiment %q does not exist in project %s", plan.ExperimentID, project.ID)
}

func buildPlanRunner(plan experimentplan.ExperimentPlan, flags planRunnerFlags) (*processrunner.Runner, []byte, error) {
	secretCanaries := make([]string, 0, len(flags.secretEnvironmentVariables))
	for _, name := range flags.secretEnvironmentVariables {
		value, ok := os.LookupEnv(name)
		if !ok || value == "" {
			return nil, nil, fmt.Errorf("secret environment variable %q is unset or empty", name)
		}
		secretCanaries = append(secretCanaries, value)
	}
	versions := map[string]lab.DomainVersion{}
	for _, current := range plan.Cases {
		identity := current.Specification.CanonicalIdentity
		versions[identity.Domain+"\x00"+identity.DomainSchemaVersion] = lab.DomainVersion{Domain: identity.Domain, SchemaVersion: identity.DomainSchemaVersion}
	}
	keys := make([]string, 0, len(versions))
	for key := range versions {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	domains := make([]lab.DomainVersion, len(keys))
	for index, key := range keys {
		domains[index] = versions[key]
	}
	runner, err := processrunner.New(processrunner.Config{Command: append([]string{flags.runnerExecutable}, flags.runnerArgs...), SecretCanaries: secretCanaries, Runner: lab.RunnerRecord{Name: strings.TrimSpace(flags.runnerName), ResolvedVersion: strings.TrimSpace(flags.runnerVersion)}, Domains: domains, CancellationGracePeriod: flags.runnerCancellationGrace})
	if err != nil {
		return nil, nil, err
	}
	return runner, processrunner.Environment(flags.secretEnvironmentVariables...), nil
}
