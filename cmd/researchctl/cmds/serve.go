package cmds

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-go-golems/researchctl/pkg/workbench/server"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

func NewServeCommand() *cobra.Command {
	var addr string
	var workspace string
	var artifactsDir string
	var sessionDBPath string

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve the local researchctl web workbench",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			if ctx == nil {
				ctx = context.Background()
			}
			workbench, err := server.New(ctx, server.Config{
				Workspace:     workspace,
				ArtifactsDir:  artifactsDir,
				SessionDBPath: sessionDBPath,
				Logger:        log.Logger,
			})
			if err != nil {
				return err
			}
			defer func() { _ = workbench.Close() }()

			fmt.Fprintf(cmd.ErrOrStderr(), "researchctl workbench listening on http://%s\n", addr)
			return (&http.Server{
				Addr:              addr,
				Handler:           workbench,
				ReadHeaderTimeout: 5 * time.Second,
				IdleTimeout:       60 * time.Second,
			}).ListenAndServe()
		},
	}

	cmd.Flags().StringVar(&addr, "addr", "127.0.0.1:8080", "Address for the local workbench server")
	cmd.Flags().StringVar(&workspace, "workspace", ".", "Workspace root for project files")
	cmd.Flags().StringVar(&artifactsDir, "artifacts", "", "Artifact root directory (default: <workspace>/artifacts)")
	cmd.Flags().StringVar(&sessionDBPath, "session-db", "", "SQLite database path for persistent REPL sessions (default: <workspace>/.researchctl/workbench.sqlite)")
	return cmd
}
