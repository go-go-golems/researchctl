package cmds

import (
	"context"
	"fmt"
	"os"

	"github.com/go-go-golems/glazed/pkg/cmds/logging"
	"github.com/go-go-golems/glazed/pkg/help"
	help_cmd "github.com/go-go-golems/glazed/pkg/help/cmd"
	"github.com/go-go-golems/researchctl/cmd/researchctl/doc"
	"github.com/spf13/cobra"
)

func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:          "researchctl",
		Short:        "Manage research projects as claim/evidence/decision graphs",
		Long:         "researchctl validates, exports, and summarizes ResearchProject project graph files.",
		SilenceUsage: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return logging.InitLoggerFromCobra(cmd)
		},
	}
	if err := logging.AddLoggingSectionToRootCommand(root, "researchctl"); err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to add logging flags: %v\n", err)
	}
	root.AddCommand(NewValidateCommand())
	root.AddCommand(NewExportCommand())
	root.AddCommand(NewStatusCommand())
	root.AddCommand(NewLabCommand())
	root.AddCommand(NewApplyCommand())
	root.AddCommand(NewCheckDoneCommand())
	root.AddCommand(NewRenderCommand())
	root.AddCommand(NewExperimentCommand())
	root.AddCommand(NewAnalysisCommand())
	root.AddCommand(NewServeCommand())
	helpSystem := help.NewHelpSystem()
	if err := doc.AddDocToHelpSystem(helpSystem); err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to load help docs: %v\n", err)
	} else if err := help_cmd.SetupCobraRootCommandE(helpSystem, root); err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to setup help command: %v\n", err)
	}
	return root
}

func Execute(ctx context.Context) error { return NewRootCommand().ExecuteContext(ctx) }
