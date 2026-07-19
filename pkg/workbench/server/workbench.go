package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-go-golems/researchctl/pkg/codesign/artifacts"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
	"github.com/go-go-golems/researchctl/pkg/research/experimentrun"
	"github.com/go-go-golems/researchctl/pkg/research/filesystem"
	"github.com/go-go-golems/researchctl/pkg/research/graph"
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

type scaffoldRunRequest struct {
	Path         string `json:"path"`
	Source       string `json:"source"`
	SourceKind   string `json:"sourceKind"`
	ExperimentID string `json:"experimentId"`
	Out          string `json:"out"`
}

type scaffoldRunResponse struct {
	Path string                `json:"path"`
	Run  *codesignspec.RunSpec `json:"run"`
}

type importManifestRequest struct {
	Path         string `json:"path"`
	Source       string `json:"source"`
	SourceKind   string `json:"sourceKind"`
	ManifestPath string `json:"manifestPath"`
}

type eventsResponse struct {
	Path   string `json:"path"`
	Events any    `json:"events"`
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
	mux.HandleFunc("POST /api/workbench/experiments/scaffold-run", handleExperimentScaffoldRun(config))
	mux.HandleFunc("POST /api/workbench/experiments/import-manifest-plan", handleExperimentImportManifestPlan(config))
	mux.HandleFunc("GET /api/workbench/artifacts/events", handleArtifactEvents(config))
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

func handleExperimentScaffoldRun(config Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req scaffoldRunRequest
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
		experiment, err := findExperiment(project, spec.ID(req.ExperimentID))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err)
			return
		}
		runSpec := scaffoldRunSpec(experiment)
		out := req.Out
		if out == "" {
			out = "."
		}
		outPath, err := resolveWorkspacePath(config.Workspace, out, true)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err)
			return
		}
		rel := filepath.ToSlash(filepath.Join("experiments", safeSegment(string(experiment.ID)), "run.yaml"))
		path := filepath.Join(outPath, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			writeJSONError(w, http.StatusInternalServerError, err)
			return
		}
		f, err := os.Create(path)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, err)
			return
		}
		writeErr := codesignspec.WriteRunYAML(f, runSpec)
		closeErr := f.Close()
		if writeErr != nil {
			writeJSONError(w, http.StatusInternalServerError, writeErr)
			return
		}
		if closeErr != nil {
			writeJSONError(w, http.StatusInternalServerError, closeErr)
			return
		}
		writeJSON(w, http.StatusOK, scaffoldRunResponse{Path: filepath.ToSlash(filepath.Join(out, rel)), Run: runSpec})
	}
}

func handleExperimentImportManifestPlan(config Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req importManifestRequest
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
		manifestPath, err := resolveWorkspacePath(config.Workspace, req.ManifestPath, false)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err)
			return
		}
		manifest, err := artifacts.ReadManifest(manifestPath)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err)
			return
		}
		plan, err := experimentrun.PlanManifestImport(project, manifest, experimentrun.Options{ManifestPath: filepath.ToSlash(req.ManifestPath)})
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, plan)
	}
}

func handleArtifactEvents(config Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		requested := r.URL.Query().Get("path")
		path, err := resolveWorkspacePath(config.Workspace, requested, false)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err)
			return
		}
		events, err := artifacts.ReadEventsYAML(path)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, eventsResponse{Path: filepath.ToSlash(requested), Events: events})
	}
}

func findExperiment(project *spec.ResearchProjectSpec, id spec.ID) (*spec.ExperimentSpec, error) {
	idx := graph.NewIndex(project)
	node, ok := idx.Find(id)
	if !ok {
		return nil, fmt.Errorf("experiment %q not found", id)
	}
	experiment, ok := node.Source.(*spec.ExperimentSpec)
	if !ok {
		return nil, fmt.Errorf("entity %q is a %s, not an experiment", id, node.Kind)
	}
	return experiment, nil
}

func scaffoldRunSpec(experiment *spec.ExperimentSpec) *codesignspec.RunSpec {
	metrics := []codesignspec.MetricSpec{}
	for _, metric := range experiment.Metrics {
		if metric.Name == "" {
			continue
		}
		metrics = append(metrics, codesignspec.MetricSpec{ID: metric.Name, Type: metric.Name})
	}
	if len(metrics) == 0 {
		metrics = []codesignspec.MetricSpec{{ID: "latency_p95", Type: "latency_p95"}, {ID: "tasks_by_device", Type: "tasks_by_device"}}
	}
	return &codesignspec.RunSpec{
		SchemaVersion: codesignspec.SupportedSchemaVersion,
		Kind:          codesignspec.KindCodesignRun,
		Name:          experiment.Title,
		ExperimentID:  string(experiment.ID),
		Backend:       "cpu-sim",
		Topology: codesignspec.TopologySpec{Devices: []codesignspec.DeviceSpec{
			{ID: "cpu0", Type: "simple_device", Config: codesignspec.JsonObject{"speed": 1}},
			{ID: "accel0", Type: "simple_device", Config: codesignspec.JsonObject{"speed": 10, "setupNs": 500}},
		}},
		Workload: codesignspec.WorkloadSpec{Type: "fixed", Count: 100, InterarrivalNS: 100, Stages: []codesignspec.StageSpec{{ID: "infer", ComputeUnits: 10000, SupportedDevices: []string{"cpu0", "accel0"}}}},
		Policy:   codesignspec.PolicySpec{ID: "min_finish_time", Type: "min_finish_time"},
		Metrics:  metrics,
	}
}

func safeSegment(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, string(filepath.Separator), "-"))
	if s == "" {
		return "untitled"
	}
	return s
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
	ext, err := inlineProjectExtension(req.SourceKind)
	if err != nil {
		return nil, nil, err
	}
	tmpDir, err := os.MkdirTemp(config.Workspace, ".researchctl-inline-*")
	if err != nil {
		return nil, nil, err
	}
	cleanup := func() { _ = os.RemoveAll(tmpDir) }
	// codeql[go/path-injection] -- ext is selected from the fixed extension allowlist in inlineProjectExtension.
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

func inlineProjectExtension(sourceKind string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(sourceKind)) {
	case "", "inline", "js", "javascript":
		return ".js", nil
	case "json":
		return ".json", nil
	case "yaml", "yml":
		return ".yaml", nil
	default:
		return "", fmt.Errorf("unsupported inline project source kind %q", sourceKind)
	}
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
