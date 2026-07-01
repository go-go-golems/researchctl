package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-go-golems/researchctl/pkg/research/filesystem"
	"github.com/go-go-golems/researchctl/pkg/research/projectio"
	"github.com/go-go-golems/researchctl/pkg/research/render"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
	"github.com/go-go-golems/researchctl/pkg/research/validate"
)

type pathRequest struct {
	Path string `json:"path"`
}

type fileReadResponse struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type fileWriteRequest struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type fileWriteResponse struct {
	Path  string `json:"path"`
	Bytes int    `json:"bytes"`
}

type projectRequest struct {
	Path       string `json:"path"`
	Source     string `json:"source"`
	SourceKind string `json:"sourceKind"`
}

type projectRenderRequest struct {
	Path       string `json:"path"`
	Source     string `json:"source"`
	SourceKind string `json:"sourceKind"`
	ReportID   string `json:"reportId"`
}

type applyPlanRequest struct {
	Path       string `json:"path"`
	Source     string `json:"source"`
	SourceKind string `json:"sourceKind"`
	Out        string `json:"out"`
	Force      bool   `json:"force"`
}

type statusSummary struct {
	Name     string         `json:"name"`
	Counts   map[string]int `json:"counts"`
	Statuses map[string]int `json:"statuses"`
}

type renderResponse struct {
	ReportID string `json:"reportId"`
	Markdown string `json:"markdown"`
}

func mountWorkbench(mux *http.ServeMux, config Config) {
	mux.HandleFunc("GET /api/workbench/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, HealthResponse{OK: true, Workspace: config.Workspace, ArtifactsDir: config.ArtifactsDir, SessionDBPath: config.SessionDBPath})
	})
	mux.HandleFunc("POST /api/workbench/files/read", handleFileRead(config))
	mux.HandleFunc("POST /api/workbench/files/write", handleFileWrite(config))
	mux.HandleFunc("POST /api/workbench/projects/validate", handleProjectValidate(config))
	mux.HandleFunc("POST /api/workbench/projects/status", handleProjectStatus(config))
	mux.HandleFunc("POST /api/workbench/projects/render", handleProjectRender(config))
	mux.HandleFunc("POST /api/workbench/projects/apply-plan", handleProjectApplyPlan(config))
}

func handleFileRead(config Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req pathRequest
		if !decodeJSON(w, r, &req) {
			return
		}
		path, err := resolveWorkspacePath(config.Workspace, req.Path, false)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err)
			return
		}
		content, err := os.ReadFile(path)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, fileReadResponse{Path: filepath.ToSlash(req.Path), Content: string(content)})
	}
}

func handleFileWrite(config Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req fileWriteRequest
		if !decodeJSON(w, r, &req) {
			return
		}
		path, err := resolveWorkspacePath(config.Workspace, req.Path, true)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err)
			return
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			writeJSONError(w, http.StatusInternalServerError, err)
			return
		}
		if err := os.WriteFile(path, []byte(req.Content), 0o644); err != nil {
			writeJSONError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, fileWriteResponse{Path: filepath.ToSlash(req.Path), Bytes: len(req.Content)})
	}
}

func handleProjectValidate(config Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req projectRequest
		if !decodeJSON(w, r, &req) {
			return
		}
		project, cleanup, err := loadProjectFromRequest(r.Context(), config, req)
		if cleanup != nil {
			defer cleanup()
		}
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, validate.ValidateProject(project))
	}
}

func handleProjectStatus(config Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req projectRequest
		if !decodeJSON(w, r, &req) {
			return
		}
		project, cleanup, err := loadProjectFromRequest(r.Context(), config, req)
		if cleanup != nil {
			defer cleanup()
		}
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, summarize(project))
	}
}

func handleProjectRender(config Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req projectRenderRequest
		if !decodeJSON(w, r, &req) {
			return
		}
		project, cleanup, err := loadProjectFromRequest(r.Context(), config, projectRequest{Path: req.Path, Source: req.Source, SourceKind: req.SourceKind})
		if cleanup != nil {
			defer cleanup()
		}
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err)
			return
		}
		markdown, err := render.RenderReport(project, spec.ID(req.ReportID), nil)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, renderResponse{ReportID: req.ReportID, Markdown: markdown})
	}
}

func handleProjectApplyPlan(config Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req applyPlanRequest
		if !decodeJSON(w, r, &req) {
			return
		}
		project, cleanup, err := loadProjectFromRequest(r.Context(), config, projectRequest{Path: req.Path, Source: req.Source, SourceKind: req.SourceKind})
		if cleanup != nil {
			defer cleanup()
		}
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err)
			return
		}
		if validation := validate.ValidateProject(project); !validation.OK() {
			writeJSON(w, http.StatusUnprocessableEntity, validation)
			return
		}
		out := req.Out
		if out == "" {
			out = "."
		}
		outPath, err := resolveWorkspacePath(config.Workspace, out, true)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err)
			return
		}
		plan, err := filesystem.BuildPlan(project, filesystem.Options{RootDir: outPath, Force: req.Force})
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, plan)
	}
}

func loadProjectFromRequest(ctx context.Context, config Config, req projectRequest) (*spec.ResearchProjectSpec, func(), error) {
	if strings.TrimSpace(req.Source) != "" {
		return loadInlineProject(ctx, config, req)
	}
	if strings.TrimSpace(req.Path) == "" {
		return nil, nil, fmt.Errorf("project path or source is required")
	}
	path, err := resolveWorkspacePath(config.Workspace, req.Path, false)
	if err != nil {
		return nil, nil, err
	}
	project, err := projectio.LoadProject(ctx, path)
	return project, nil, err
}

func loadInlineProject(ctx context.Context, config Config, req projectRequest) (*spec.ResearchProjectSpec, func(), error) {
	ext := strings.TrimSpace(req.SourceKind)
	if ext == "" {
		ext = ".js"
	}
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	tmpDir, err := os.MkdirTemp(config.Workspace, ".researchctl-inline-*")
	if err != nil {
		return nil, nil, err
	}
	cleanup := func() { _ = os.RemoveAll(tmpDir) }
	path := filepath.Join(tmpDir, "project"+ext)
	if err := os.WriteFile(path, []byte(req.Source), 0o600); err != nil {
		cleanup()
		return nil, nil, err
	}
	project, err := projectio.LoadProject(ctx, path)
	if err != nil {
		cleanup()
		return nil, nil, err
	}
	return project, cleanup, nil
}

func summarize(p *spec.ResearchProjectSpec) statusSummary {
	s := statusSummary{Name: p.Name, Counts: map[string]int{}, Statuses: map[string]int{}}
	s.Counts["goals"] = len(p.Goals)
	s.Counts["questions"] = len(p.Questions)
	s.Counts["hypotheses"] = len(p.Hypotheses)
	s.Counts["workPackages"] = len(p.WorkPackages)
	s.Counts["experiments"] = len(p.Experiments)
	s.Counts["sources"] = len(p.Sources)
	s.Counts["evidence"] = len(p.Evidence)
	s.Counts["decisions"] = len(p.Decisions)
	s.Counts["reports"] = len(p.Reports)
	s.Counts["reviewRules"] = len(p.ReviewRules)
	s.Counts["views"] = len(p.Views)
	for _, g := range p.Goals {
		s.Statuses[string(g.Status)]++
	}
	for _, q := range p.Questions {
		s.Statuses[string(q.Status)]++
	}
	for _, wp := range p.WorkPackages {
		s.Statuses[string(wp.Status)]++
	}
	for _, e := range p.Experiments {
		s.Statuses[string(e.Status)]++
	}
	for _, r := range p.Reports {
		s.Statuses[string(r.Status)]++
	}
	return s
}
