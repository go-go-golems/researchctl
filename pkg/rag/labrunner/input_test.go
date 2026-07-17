package labrunner_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/lab"
	"github.com/go-go-golems/researchctl/pkg/rag/labrunner"
	ragspec "github.com/go-go-golems/researchctl/pkg/rag/spec"
)

func TestStageInputIsContentAddressedAndIdempotent(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(t.TempDir(), "manifest.json")
	data := []byte("{\"schemaVersion\":\"fixture/v1\"}\n")
	if err := os.WriteFile(source, data, 0o644); err != nil {
		t.Fatal(err)
	}
	first, err := labrunner.StageInput(root, source, ragspec.InputRoleCorpusSnapshot, ragspec.InputKindCorpusSnapshot, "fixture/v1", "application/json")
	if err != nil {
		t.Fatal(err)
	}
	second, err := labrunner.StageInput(root, source, ragspec.InputRoleCorpusSnapshot, ragspec.InputKindCorpusSnapshot, "fixture/v1", "application/json")
	if err != nil {
		t.Fatal(err)
	}
	if first.URI != second.URI || first.Digest != lab.DigestBytes(data) || first.SizeBytes == nil || *first.SizeBytes != int64(len(data)) {
		t.Fatalf("first=%#v second=%#v", first, second)
	}
	path, err := lab.ResolveArtifactPath(root, first.URI)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := os.ReadFile(path)
	if err != nil || string(stored) != string(data) {
		t.Fatalf("stored=%q err=%v", stored, err)
	}
}
