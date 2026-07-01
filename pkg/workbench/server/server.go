package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/go-go-golems/go-go-goja/pkg/engine"
	"github.com/go-go-golems/go-go-goja/pkg/replapi"
	"github.com/go-go-golems/go-go-goja/pkg/repldb"
	"github.com/go-go-golems/go-go-goja/pkg/replhttp"
	_ "github.com/go-go-golems/researchctl/pkg/gojamodules/codesign"
	_ "github.com/go-go-golems/researchctl/pkg/gojamodules/researchctl"
	"github.com/rs/zerolog"
)

// Config describes the local workbench server environment.
type Config struct {
	Workspace     string
	ArtifactsDir  string
	SessionDBPath string
	Logger        zerolog.Logger
}

// Server owns the HTTP handler and long-lived resources used by the workbench.
type Server struct {
	config  Config
	store   *repldb.Store
	handler http.Handler
}

// HealthResponse is returned by /api/workbench/health.
type HealthResponse struct {
	OK            bool   `json:"ok"`
	Workspace     string `json:"workspace"`
	ArtifactsDir  string `json:"artifactsDir"`
	SessionDBPath string `json:"sessionDbPath"`
}

// New creates a local researchctl workbench server.
func New(ctx context.Context, config Config) (*Server, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	resolved, err := normalizeConfig(config)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(resolved.ArtifactsDir, 0o755); err != nil {
		return nil, fmt.Errorf("workbench: create artifacts dir: %w", err)
	}

	store, err := repldb.Open(ctx, resolved.SessionDBPath)
	if err != nil {
		return nil, err
	}
	closeStoreOnError := true
	defer func() {
		if closeStoreOnError {
			_ = store.Close()
		}
	}()

	factory, err := engine.NewRuntimeFactoryBuilder().
		UseModuleMiddleware(engine.MiddlewareOnly("researchctl", "codesign")).
		Build()
	if err != nil {
		return nil, err
	}

	app, err := replapi.New(factory, resolved.Logger, replapi.WithStore(store))
	if err != nil {
		return nil, err
	}
	replHandler, err := replhttp.NewHandler(app)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	mountREPL(mux, replHandler)
	mountWorkbench(mux, resolved)

	closeStoreOnError = false
	return &Server{config: resolved, store: store, handler: mux}, nil
}

func normalizeConfig(config Config) (Config, error) {
	workspace := config.Workspace
	if workspace == "" {
		workspace = "."
	}
	workspaceAbs, err := filepath.Abs(workspace)
	if err != nil {
		return Config{}, fmt.Errorf("workbench: resolve workspace: %w", err)
	}

	artifacts := config.ArtifactsDir
	if artifacts == "" {
		artifacts = filepath.Join(workspaceAbs, "artifacts")
	}
	artifactsAbs, err := filepath.Abs(artifacts)
	if err != nil {
		return Config{}, fmt.Errorf("workbench: resolve artifacts dir: %w", err)
	}

	sessionDB := config.SessionDBPath
	if sessionDB == "" {
		sessionDB = filepath.Join(workspaceAbs, ".researchctl", "workbench.sqlite")
	}
	sessionDBAbs, err := filepath.Abs(sessionDB)
	if err != nil {
		return Config{}, fmt.Errorf("workbench: resolve session db path: %w", err)
	}

	logger := config.Logger
	if logger.GetLevel() == zerolog.Disabled {
		logger = zerolog.Nop()
	}

	return Config{Workspace: workspaceAbs, ArtifactsDir: artifactsAbs, SessionDBPath: sessionDBAbs, Logger: logger}, nil
}

func mountREPL(mux *http.ServeMux, replHandler http.Handler) {
	mux.Handle("/api/sessions", replHandler)
	mux.Handle("/api/sessions/", replHandler)
}

func mountWorkbench(mux *http.ServeMux, config Config) {
	mux.HandleFunc("GET /api/workbench/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, HealthResponse{OK: true, Workspace: config.Workspace, ArtifactsDir: config.ArtifactsDir, SessionDBPath: config.SessionDBPath})
	})
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handler.ServeHTTP(w, r)
}

// Handler returns the server's HTTP handler.
func (s *Server) Handler() http.Handler { return s.handler }

// Config returns the normalized server config.
func (s *Server) Config() Config { return s.config }

// Close releases server-owned resources.
func (s *Server) Close() error {
	if s == nil || s.store == nil {
		return nil
	}
	return s.store.Close()
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
