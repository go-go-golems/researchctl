package spec_test

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/research/spec"
)

func TestYAMLRoundTripMinimalProject(t *testing.T) {
	path := filepath.Join("..", "..", "..", "testdata", "fixtures", "valid_minimal_project", "project.yaml")
	project, err := spec.ReadProject(path)
	if err != nil {
		t.Fatalf("read project: %v", err)
	}
	if project.SchemaVersion != spec.SupportedSchemaVersion {
		t.Fatalf("schema version = %d", project.SchemaVersion)
	}
	if project.Kind != spec.KindResearchProject {
		t.Fatalf("kind = %q", project.Kind)
	}
	var buf bytes.Buffer
	if err := spec.WriteProjectYAML(&buf, project); err != nil {
		t.Fatalf("write yaml: %v", err)
	}
	roundTrip, err := spec.DecodeProjectYAML(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("decode yaml round trip: %v", err)
	}
	if roundTrip.Name != project.Name || len(roundTrip.Goals) != 1 || len(roundTrip.Experiments) != 1 {
		t.Fatalf("round trip lost entities: %#v", roundTrip)
	}
}

func TestJSONRoundTripMinimalProject(t *testing.T) {
	path := filepath.Join("..", "..", "..", "testdata", "fixtures", "valid_minimal_project", "project.yaml")
	project, err := spec.ReadProject(path)
	if err != nil {
		t.Fatalf("read project: %v", err)
	}
	var buf bytes.Buffer
	if err := spec.WriteProjectJSON(&buf, project, true); err != nil {
		t.Fatalf("write json: %v", err)
	}
	if !json.Valid(buf.Bytes()) {
		t.Fatalf("invalid json: %s", buf.String())
	}
	roundTrip, err := spec.DecodeProjectJSON(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("decode json round trip: %v", err)
	}
	if roundTrip.SchemaVersion != spec.SupportedSchemaVersion || roundTrip.Kind != spec.KindResearchProject {
		t.Fatalf("schema/kind lost: %#v", roundTrip)
	}
	if len(roundTrip.Goals) != len(project.Goals) || len(roundTrip.Questions) != len(project.Questions) || len(roundTrip.Hypotheses) != len(project.Hypotheses) || len(roundTrip.Experiments) != len(project.Experiments) {
		t.Fatalf("entity arrays lost: %#v", roundTrip)
	}
}

func TestSimulationSprintFixtureLoadsAllEntityArrays(t *testing.T) {
	path := filepath.Join("..", "..", "..", "testdata", "fixtures", "valid_simulation_sprint", "project.yaml")
	project, err := spec.ReadProject(path)
	if err != nil {
		t.Fatalf("read project: %v", err)
	}
	checks := map[string]int{
		"goals":        len(project.Goals),
		"questions":    len(project.Questions),
		"hypotheses":   len(project.Hypotheses),
		"workPackages": len(project.WorkPackages),
		"experiments":  len(project.Experiments),
		"sources":      len(project.Sources),
		"evidence":     len(project.Evidence),
		"decisions":    len(project.Decisions),
		"reports":      len(project.Reports),
		"reviewRules":  len(project.ReviewRules),
		"views":        len(project.Views),
	}
	for name, got := range checks {
		if got == 0 {
			t.Fatalf("expected %s to survive load", name)
		}
	}
}
