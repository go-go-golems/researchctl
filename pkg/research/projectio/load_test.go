package projectio_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/research/projectio"
	"github.com/go-go-golems/researchctl/pkg/research/validate"
)

func TestLoadMinimalJavaScriptProject(t *testing.T) {
	project, err := projectio.LoadProject(context.Background(), filepath.Join("..", "..", "..", "examples", "projects", "minimal.js"))
	if err != nil {
		t.Fatalf("load js project: %v", err)
	}
	if project.ID != "PRJ-MINIMAL-JS" || project.Name != "Minimal JS project" || len(project.Goals) != 1 {
		t.Fatalf("bad project: %#v", project)
	}
}

func TestLoadSimulationSprintJavaScriptProjectValidates(t *testing.T) {
	project, err := projectio.LoadProject(context.Background(), filepath.Join("..", "..", "..", "examples", "projects", "simulation_sprint.js"))
	if err != nil {
		t.Fatalf("load js project: %v", err)
	}
	if project.Name != "CPU/GPU Scheduler Simulation Sprint" || len(project.Experiments) != 1 || len(project.ReviewRules) != 1 {
		t.Fatalf("bad project: %#v", project)
	}
	if result := validate.ValidateProject(project); !result.OK() {
		t.Fatalf("project should validate: %#v", result.Issues)
	}
}

func TestLoadJSONProject(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project.json")
	if err := os.WriteFile(path, []byte(`{"schemaVersion":2,"kind":"ResearchProject","id":"PRJ-JSON","name":"json project"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	project, err := projectio.LoadProject(context.Background(), path)
	if err != nil {
		t.Fatalf("load json project: %v", err)
	}
	if project.Name != "json project" {
		t.Fatalf("bad project: %#v", project)
	}
}

func TestLoadTypeScriptProjectRejectedClearly(t *testing.T) {
	_, err := projectio.LoadProject(context.Background(), "project.ts")
	if err == nil {
		t.Fatalf("expected TypeScript rejection")
	}
}
