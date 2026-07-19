package artifacts_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/go-go-golems/researchctl/pkg/codesign/artifacts"
	"github.com/go-go-golems/researchctl/pkg/codesign/builtin"
	"github.com/go-go-golems/researchctl/pkg/codesign/simulator"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
	"gopkg.in/yaml.v3"
)

func runFixture(t *testing.T) (*codesignspec.RunSpec, *simulator.RunResult) {
	t.Helper()
	run, err := codesignspec.ReadRun(filepath.Join("..", "..", "..", "testdata", "codesign", "valid_two_device", "run.yaml"))
	if err != nil {
		t.Fatalf("read run: %v", err)
	}
	reg, err := builtin.NewRegistry()
	if err != nil {
		t.Fatalf("registry: %v", err)
	}
	result, err := simulator.New(reg, simulator.WithRunID("run-test")).Run(t.Context(), run)
	if err != nil {
		t.Fatalf("simulate: %v", err)
	}
	return run, result
}

func TestManifestRoundTrip(t *testing.T) {
	run, result := runFixture(t)
	manifest, err := artifacts.ManifestFromRun(run, result, artifacts.WriteOptions{StartedAt: time.Unix(100, 0).UTC(), ProjectID: "project-1"})
	if err != nil {
		t.Fatal(err)
	}
	if manifest.SchemaVersion != artifacts.ManifestSchemaVersion || manifest.RunID != "run-test" || manifest.ExperimentID != "EXP-001" || manifest.EventCount != 502 || manifest.ConfigHash == "" {
		t.Fatalf("bad manifest: %#v", manifest)
	}
	path := filepath.Join(t.TempDir(), "run_manifest.yaml")
	if err := artifacts.WriteManifest(path, manifest); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	decoded, err := artifacts.ReadManifest(path)
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	if decoded.RunID != manifest.RunID || decoded.ConfigHash != manifest.ConfigHash || len(decoded.Metrics) != len(manifest.Metrics) {
		t.Fatalf("bad manifest round trip: %#v", decoded)
	}
}

func TestEventsYAMLRoundTrip(t *testing.T) {
	_, result := runFixture(t)
	path := filepath.Join(t.TempDir(), "events.yaml")
	if err := artifacts.WriteEventsYAML(path, result.Events); err != nil {
		t.Fatalf("write events: %v", err)
	}
	decoded, err := artifacts.ReadEventsYAML(path)
	if err != nil {
		t.Fatalf("read events: %v", err)
	}
	if len(decoded) != len(result.Events) || decoded[0].EventType != "run_started" {
		t.Fatalf("bad events round trip: len=%d first=%#v", len(decoded), decoded[0])
	}
}

func TestWriteRunArtifacts(t *testing.T) {
	run, result := runFixture(t)
	root := t.TempDir()
	writeResult, err := artifacts.WriteRunArtifacts(root, run, result, artifacts.WriteOptions{StartedAt: time.Unix(100, 0).UTC(), WriteEvents: true})
	if err != nil {
		t.Fatalf("write artifacts: %v", err)
	}
	if filepath.Base(writeResult.ManifestPath) != "run_manifest.yaml" || filepath.Base(writeResult.EventsPath) != "events.yaml" {
		t.Fatalf("expected YAML artifacts, got manifest=%s events=%s", writeResult.ManifestPath, writeResult.EventsPath)
	}
	for _, rel := range []string{writeResult.RunSpecPath, writeResult.ManifestPath, writeResult.EventsPath} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			t.Fatalf("missing %s: %v", rel, err)
		}
	}
	manifest, err := artifacts.ReadManifest(filepath.Join(root, filepath.FromSlash(writeResult.ManifestPath)))
	if err != nil {
		t.Fatalf("read written manifest: %v", err)
	}
	if len(manifest.Artifacts) != 2 {
		t.Fatalf("expected run spec and events artifacts, got %#v", manifest.Artifacts)
	}
}

func TestGoldenManifestShape(t *testing.T) {
	run, result := runFixture(t)
	manifest, err := artifacts.ManifestFromRun(run, result, artifacts.WriteOptions{StartedAt: time.Unix(100, 0).UTC()})
	if err != nil {
		t.Fatal(err)
	}
	got, err := yaml.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	golden, err := os.ReadFile(filepath.Join("testdata", "offload_breakeven_manifest.golden.yaml"))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	var gotYAML, goldenYAML any
	if err := yaml.Unmarshal(got, &gotYAML); err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal(golden, &goldenYAML); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotYAML, goldenYAML) {
		t.Fatalf("manifest mismatch\nwant: %s\ngot: %s", string(golden), string(got))
	}
}
