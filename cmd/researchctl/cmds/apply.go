package cmds

import (
	"fmt"

	"github.com/spf13/cobra"
)

func NewApplyCommand() *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{Use: "apply <project>", Short: "Apply a research project graph (dry-run placeholder)", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if !dryRun {
			return fmt.Errorf("apply writes are not implemented yet; rerun with --dry-run in Phase 5")
		}
		_, err := fmt.Fprintf(cmd.OutOrStdout(), "apply dry-run placeholder for %s\n", args[0])
		return err
	}}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview apply behavior without writing files")
	return cmd
}
