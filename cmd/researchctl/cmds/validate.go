package cmds

import (
	"fmt"

	"github.com/go-go-golems/researchctl/pkg/research/projectio"
	"github.com/go-go-golems/researchctl/pkg/research/validate"
	"github.com/spf13/cobra"
)

func NewValidateCommand() *cobra.Command {
	var output string
	cmd := &cobra.Command{Use: "validate <project>", Short: "Validate a research project graph", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		p, err := projectio.LoadProject(cmd.Context(), args[0])
		if err != nil {
			return err
		}
		res := validate.ValidateProject(p)
		if err := writeOutput(cmd.OutOrStdout(), output, res); err != nil {
			return err
		}
		if !res.OK() {
			return fmt.Errorf("validation failed with %d issue(s)", len(res.Issues))
		}
		return nil
	}}
	cmd.Flags().StringVarP(&output, "output", "o", "json", "Output format: json or yaml")
	return cmd
}
