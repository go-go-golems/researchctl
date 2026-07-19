package cmds

import (
	"fmt"
	"strings"

	"github.com/go-go-golems/researchctl/pkg/research/projectio"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
	"github.com/spf13/cobra"
)

func NewExportCommand() *cobra.Command {
	var format string
	cmd := &cobra.Command{Use: "export <project>", Short: "Export a research project as YAML or JSON", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		p, err := projectio.LoadProject(cmd.Context(), args[0])
		if err != nil {
			return err
		}
		switch strings.ToLower(format) {
		case "yaml", "yml":
			return spec.WriteProjectYAML(cmd.OutOrStdout(), p)
		case "json":
			return spec.WriteProjectJSON(cmd.OutOrStdout(), p, true)
		default:
			return fmt.Errorf("unsupported export format %q: only yaml or json are supported", format)
		}
	}}
	cmd.Flags().StringVarP(&format, "format", "f", "yaml", "Export format: yaml or json")
	return cmd
}
