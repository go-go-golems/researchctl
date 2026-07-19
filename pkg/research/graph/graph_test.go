package graph_test

import (
	"path/filepath"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/research/graph"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
)

func TestIndexFindsNodesAndReferences(t *testing.T) {
	project, err := spec.ReadProject(filepath.Join("..", "..", "..", "testdata", "fixtures", "valid_simulation_sprint", "project.yaml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	idx := graph.NewIndex(project)
	if _, ok := idx.Find("GOAL-001"); !ok {
		t.Fatalf("GOAL-001 not indexed")
	}
	if _, ok := idx.Find("VIEW-001"); !ok {
		t.Fatalf("VIEW-001 not indexed")
	}
	var found bool
	for _, ref := range idx.Refs {
		if ref.From == "H-001" && ref.To == "EXP-001" && ref.Kind == "testedBy" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected H-001 testedBy EXP-001 reference in %#v", idx.Refs)
	}
}

func TestIndexRecordsDuplicateIDs(t *testing.T) {
	project, err := spec.ReadProject(filepath.Join("..", "..", "..", "testdata", "fixtures", "invalid_duplicate_ids", "project.yaml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	idx := graph.NewIndex(project)
	if len(idx.Duplicates) != 1 {
		t.Fatalf("duplicates = %#v", idx.Duplicates)
	}
	if idx.Duplicates[0].ID != "DUP-001" {
		t.Fatalf("duplicate id = %s", idx.Duplicates[0].ID)
	}
}
