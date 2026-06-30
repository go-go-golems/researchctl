package cmds

import (
	"context"
	"fmt"
	"os"

	"github.com/go-go-golems/glazed/pkg/cmds/logging"
	"github.com/spf13/cobra"
)

func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "researchctl",
		Short: "Manage research projects as claim/evidence/decision graphs",
		Long:  "researchctl validates, exports, and summarizes ResearchProject project graph files.",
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
	root.AddCommand(NewApplyCommand())
	return root
}

func Execute(ctx context.Context) error { return NewRootCommand().ExecuteContext(ctx) }
