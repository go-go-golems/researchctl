package projectio_test

import (
	"context"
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
	if project.Name != "Minimal JS project" || len(project.Goals) != 1 {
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
