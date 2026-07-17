package server

import (
	"bytes"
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

	app, err := replapi.New(ctx, factory, resolved.Logger, replapi.WithStore(store))
	if err != nil {
		return nil, err
	}
	replHandler, err := replhttp.NewHandler(app)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	mountREPL(mux, withSchemaVersion(replHandler))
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

type bufferedResponseWriter struct {
	header      http.Header
	body        bytes.Buffer
	status      int
	wroteHeader bool
}

func newBufferedResponseWriter() *bufferedResponseWriter {
	return &bufferedResponseWriter{header: make(http.Header)}
}

func (w *bufferedResponseWriter) Header() http.Header { return w.header }

func (w *bufferedResponseWriter) WriteHeader(status int) {
	if w.wroteHeader {
		return
	}
	w.status = status
	w.wroteHeader = true
}

func (w *bufferedResponseWriter) Write(p []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.body.Write(p)
}

// withSchemaVersion preserves researchctl's versioned workbench JSON contract
// around go-go-goja's generic REPL HTTP handler. Upstream replhttp returns
// plain JSON objects such as {"session": ...}; workbench clients expect the
// same payloads with a top-level schemaVersion field.
func withSchemaVersion(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buffered := newBufferedResponseWriter()
		next.ServeHTTP(buffered, r)

		for key, values := range buffered.header {
			if key == "Content-Length" {
				continue
			}
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}

		body := addSchemaVersion(buffered.body.Bytes())
		if len(body) != buffered.body.Len() || !bytes.Equal(body, buffered.body.Bytes()) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
		}

		status := buffered.status
		if status == 0 {
			status = http.StatusOK
		}
		w.WriteHeader(status)
		_, _ = w.Write(body)
	})
}

func addSchemaVersion(body []byte) []byte {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return body
	}

	var object map[string]json.RawMessage
	if err := json.Unmarshal(body, &object); err != nil {
		return body
	}
	if _, ok := object["schemaVersion"]; ok {
		return body
	}
	object["schemaVersion"] = json.RawMessage("1")
	versioned, err := json.Marshal(object)
	if err != nil {
		return body
	}
	return append(versioned, '\n')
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

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		writeJSONError(w, http.StatusBadRequest, fmt.Errorf("invalid JSON body: %w", err))
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeJSONError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]any{"error": err.Error()})
}
