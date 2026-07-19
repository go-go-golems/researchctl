package render_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/research/render"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
)

func TestRenderReportMarkdown(t *testing.T) {
	project, err := spec.ReadProject(filepath.Join("..", "..", "..", "testdata", "fixtures", "complete_done_project", "project.yaml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	md, err := render.RenderReport(project, "RPT-DONE", nil)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	golden, err := os.ReadFile(filepath.Join("testdata", "done_report.md.golden"))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if md != string(golden) {
		t.Fatalf("rendered markdown mismatch\nwant:\n%s\ngot:\n%s", string(golden), md)
	}
}

func TestRenderCodesignMetricsMarkdown(t *testing.T) {
	project, err := spec.ReadProject(filepath.Join("..", "..", "..", "testdata", "fixtures", "codesign_manifest_evidence_project", "project.yaml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	md, err := render.RenderReport(project, "RPT-CODESIGN", nil)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	golden, err := os.ReadFile(filepath.Join("testdata", "codesign_metrics_report.md.golden"))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if md != string(golden) {
		t.Fatalf("rendered markdown mismatch\nwant:\n%s\ngot:\n%s", string(golden), md)
	}
}
