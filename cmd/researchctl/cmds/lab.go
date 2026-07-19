package cmds

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-go-golems/researchctl/internal/labsqlite"
	"github.com/go-go-golems/researchctl/pkg/research/projectio"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
	"github.com/go-go-golems/researchctl/pkg/research/validate"
	"github.com/spf13/cobra"
)

func NewLabCommand() *cobra.Command {
	command := &cobra.Command{Use: "lab", Short: "Manage the project-local immutable research laboratory"}
	command.AddCommand(newLabInitCommand(), newLabMigrateCommand(), newLabStatusCommand(), newLabRunsCommand())
	return command
}

func newLabInitCommand() *cobra.Command {
	var projectPath, databasePath, output string
	command := &cobra.Command{
		Use: "init", Short: "Initialize a project-local laboratory",
		RunE: func(command *cobra.Command, _ []string) error {
			project, err := loadValidProject(projectPath)
			if err != nil {
				return err
			}
			database, err := resolveLabDatabase(projectPath, databasePath)
			if err != nil {
				return err
			}
			store, plan, err := labsqlite.Init(command.Context(), database, string(project.ID))
			if err != nil {
				return err
			}
			defer func() { _ = store.Close() }()
			return writeOutput(command.OutOrStdout(), output, plan)
		},
	}
	addLabPathFlags(command, &projectPath, &databasePath)
	command.Flags().StringVarP(&output, "output", "o", "yaml", "Output format: yaml or json")
	return command
}

func newLabMigrateCommand() *cobra.Command {
	var projectPath, databasePath, output string
	var dryRun bool
	command := &cobra.Command{
		Use: "migrate", Short: "Apply explicit laboratory schema migrations",
		RunE: func(command *cobra.Command, _ []string) error {
			project, err := loadValidProject(projectPath)
			if err != nil {
				return err
			}
			database, err := resolveLabDatabase(projectPath, databasePath)
			if err != nil {
				return err
			}
			plan, err := labsqlite.Migrate(command.Context(), database, string(project.ID), dryRun)
			if err != nil {
				return err
			}
			return writeOutput(command.OutOrStdout(), output, plan)
		},
	}
	addLabPathFlags(command, &projectPath, &databasePath)
	command.Flags().BoolVar(&dryRun, "dry-run", false, "Print pending migrations without mutating the database")
	command.Flags().StringVarP(&output, "output", "o", "yaml", "Output format: yaml or json")
	return command
}

func newLabStatusCommand() *cobra.Command {
	var projectPath, databasePath, output string
	command := &cobra.Command{
		Use: "status", Short: "Show laboratory ownership, schema, and row counts",
		RunE: func(command *cobra.Command, _ []string) error {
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
			status, err := store.Status(command.Context())
			if err != nil {
				return err
			}
			return writeOutput(command.OutOrStdout(), output, status)
		},
	}
	addLabPathFlags(command, &projectPath, &databasePath)
	command.Flags().StringVarP(&output, "output", "o", "yaml", "Output format: yaml or json")
	return command
}

func newLabRunsCommand() *cobra.Command {
	command := &cobra.Command{Use: "runs", Short: "Query immutable laboratory runs"}
	command.AddCommand(newLabRunsListCommand(), newLabRunsShowCommand(), newLabRunsFollowCommand())
	return command
}

func newLabRunsListCommand() *cobra.Command {
	var projectPath, databasePath, output string
	command := &cobra.Command{
		Use: "list", Short: "List laboratory runs",
		RunE: func(command *cobra.Command, _ []string) error {
			project, database, store, err := openProjectLab(command, projectPath, databasePath)
			if err != nil {
				return err
			}
			defer func() { _ = store.Close() }()
			if err := store.RequireProject(command.Context(), string(project.ID)); err != nil {
				return err
			}
			runs, err := store.ListRuns(command.Context())
			if err != nil {
				return err
			}
			_ = database
			return writeOutput(command.OutOrStdout(), output, runs)
		},
	}
	addLabPathFlags(command, &projectPath, &databasePath)
	command.Flags().StringVarP(&output, "output", "o", "yaml", "Output format: yaml or json")
	return command
}

func newLabRunsShowCommand() *cobra.Command {
	var projectPath, databasePath, output string
	command := &cobra.Command{
		Use: "show RUN_ID", Short: "Show a complete laboratory run", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			project, _, store, err := openProjectLab(command, projectPath, databasePath)
			if err != nil {
				return err
			}
			defer func() { _ = store.Close() }()
			if err := store.RequireProject(command.Context(), string(project.ID)); err != nil {
				return err
			}
			run, err := store.GetRunDetails(command.Context(), args[0])
			if err != nil {
				return err
			}
			return writeOutput(command.OutOrStdout(), output, run)
		},
	}
	addLabPathFlags(command, &projectPath, &databasePath)
	command.Flags().StringVarP(&output, "output", "o", "yaml", "Output format: yaml or json")
	return command
}

// newLabRunsFollowCommand emits newly persisted events as NDJSON until the run
// reaches a terminal summary. It deliberately reads the immutable laboratory
// rather than worker stderr, so it can reconnect after a CLI interruption.
func newLabRunsFollowCommand() *cobra.Command {
	var projectPath, databasePath, interval string
	command := &cobra.Command{
		Use: "follow RUN_ID", Short: "Follow newly persisted laboratory events as NDJSON", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			project, err := loadValidProject(projectPath)
			if err != nil {
				return err
			}
			database, err := resolveLabDatabase(projectPath, databasePath)
			if err != nil {
				return err
			}
			delay, err := time.ParseDuration(interval)
			if err != nil || delay <= 0 {
				return fmt.Errorf("interval must be a positive duration")
			}
			encoder := json.NewEncoder(command.OutOrStdout())
			seen := map[string]int64{}
			for {
				store, err := labsqlite.Open(command.Context(), database, labsqlite.ModeReadOnly)
				if err != nil {
					return err
				}
				if err = store.RequireProject(command.Context(), string(project.ID)); err != nil {
					_ = store.Close()
					return err
				}
				details, err := store.GetRunDetails(command.Context(), args[0])
				_ = store.Close()
				if err != nil {
					return err
				}
				for _, attempt := range details.Export.Attempts {
					for _, event := range attempt.Events {
						if event.Sequence <= seen[attempt.ID] {
							continue
						}
						if err := encoder.Encode(map[string]any{"schemaVersion": "researchctl-lab-follow/v1", "runId": args[0], "attemptId": attempt.ID, "event": event}); err != nil {
							return err
						}
						seen[attempt.ID] = event.Sequence
					}
				}
				if details.Export.RunSummary.Status == "succeeded" || details.Export.RunSummary.Status == "failed" || details.Export.RunSummary.Status == "cancelled" || details.Export.RunSummary.Status == "abandoned" {
					return nil
				}
				select {
				case <-command.Context().Done():
					return command.Context().Err()
				case <-time.After(delay):
				}
			}
		},
	}
	addLabPathFlags(command, &projectPath, &databasePath)
	command.Flags().StringVar(&interval, "interval", "1s", "Polling interval")
	return command
}

func addLabPathFlags(command *cobra.Command, projectPath, databasePath *string) {
	command.Flags().StringVarP(projectPath, "project", "p", "project.yaml", "Research project file")
	command.Flags().StringVar(databasePath, "database", "", "Laboratory SQLite path (default: <project>/.researchctl/lab.sqlite)")
}

func loadValidProject(path string) (*spec.ResearchProjectSpec, error) {
	project, err := projectio.LoadProject(context.Background(), path)
	if err != nil {
		return nil, err
	}
	if result := validate.ValidateProject(project); !result.OK() {
		return nil, fmt.Errorf("project validation failed with %d issue(s): %v", len(result.Issues), result.Issues)
	}
	return project, nil
}

func resolveLabDatabase(projectPath, databasePath string) (string, error) {
	if databasePath != "" {
		return databasePath, nil
	}
	return labsqlite.DefaultDatabasePath(projectPath)
}

func openProjectLab(command *cobra.Command, projectPath, databasePath string) (*spec.ResearchProjectSpec, string, *labsqlite.Store, error) {
	project, err := loadValidProject(projectPath)
	if err != nil {
		return nil, "", nil, err
	}
	database, err := resolveLabDatabase(projectPath, databasePath)
	if err != nil {
		return nil, "", nil, err
	}
	store, err := labsqlite.Open(command.Context(), database, labsqlite.ModeReadOnly)
	return project, database, store, err
}
