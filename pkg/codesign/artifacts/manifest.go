package artifacts

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/go-go-golems/researchctl/pkg/codesign/events"
	"github.com/go-go-golems/researchctl/pkg/codesign/registry"
	"github.com/go-go-golems/researchctl/pkg/codesign/simulator"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
)

const ManifestSchemaVersion = 1

type MetricResult = registry.MetricResult

type ArtifactRef struct {
	Type        string `json:"type" yaml:"type"`
	Path        string `json:"path" yaml:"path"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

type RunManifest struct {
	SchemaVersion int               `json:"schemaVersion" yaml:"schemaVersion"`
	RunID         string            `json:"runId" yaml:"runId"`
	ExperimentID  string            `json:"experimentId" yaml:"experimentId"`
	ProjectID     string            `json:"projectId,omitempty" yaml:"projectId,omitempty"`
	Backend       string            `json:"backend" yaml:"backend"`
	WorkloadType  string            `json:"workloadType,omitempty" yaml:"workloadType,omitempty"`
	DeviceTypes   map[string]string `json:"deviceTypes,omitempty" yaml:"deviceTypes,omitempty"`
	ParentSweepID string            `json:"parentSweepId,omitempty" yaml:"parentSweepId,omitempty"`
	SweptValues   map[string]any    `json:"sweptValues,omitempty" yaml:"sweptValues,omitempty"`
	StartedAt     time.Time         `json:"startedAt" yaml:"startedAt"`
	EventCount    int               `json:"eventCount" yaml:"eventCount"`
	Metrics       []MetricResult    `json:"metrics" yaml:"metrics"`
	Artifacts     []ArtifactRef     `json:"artifacts,omitempty" yaml:"artifacts,omitempty"`
	ConfigHash    string            `json:"configHash,omitempty" yaml:"configHash,omitempty"`
}

type WriteOptions struct {
	StartedAt   time.Time
	WriteEvents bool
	ProjectID   string
}

type WriteResult struct {
	RootDir      string      `json:"rootDir" yaml:"rootDir"`
	RunDir       string      `json:"runDir" yaml:"runDir"`
	RunSpecPath  string      `json:"runSpecPath" yaml:"runSpecPath"`
	ManifestPath string      `json:"manifestPath" yaml:"manifestPath"`
	EventsPath   string      `json:"eventsPath,omitempty" yaml:"eventsPath,omitempty"`
	Manifest     RunManifest `json:"manifest" yaml:"manifest"`
}

func ManifestFromRun(runSpec *codesignspec.RunSpec, result *simulator.RunResult, opts WriteOptions) (RunManifest, error) {
	if runSpec == nil {
		return RunManifest{}, fmt.Errorf("run spec is nil")
	}
	if result == nil {
		return RunManifest{}, fmt.Errorf("run result is nil")
	}
	startedAt := opts.StartedAt
	if startedAt.IsZero() {
		startedAt = time.Now().UTC()
	}
	hash, err := ConfigHash(runSpec)
	if err != nil {
		return RunManifest{}, err
	}
	deviceTypes := map[string]string{}
	for _, device := range runSpec.Topology.Devices {
		deviceTypes[device.ID] = device.Type
	}
	return RunManifest{SchemaVersion: ManifestSchemaVersion, RunID: result.RunID, ExperimentID: runSpec.ExperimentID, ProjectID: opts.ProjectID, Backend: runSpec.Backend, WorkloadType: runSpec.Workload.Type, DeviceTypes: deviceTypes, StartedAt: startedAt, EventCount: len(result.Events), Metrics: append([]MetricResult(nil), result.Metrics...), ConfigHash: hash}, nil
}

func WriteManifest(path string, manifest RunManifest) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(manifest)
}

func ReadManifest(path string) (*RunManifest, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var manifest RunManifest
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&manifest); err != nil {
		return nil, err
	}
	return &manifest, nil
}

func WriteEventsJSONL(path string, stream events.Stream) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	w := bufio.NewWriter(f)
	enc := json.NewEncoder(w)
	for _, event := range stream {
		if err := enc.Encode(event); err != nil {
			return err
		}
	}
	return w.Flush()
}

func ReadEventsJSONL(path string) (events.Stream, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	dec := json.NewDecoder(f)
	var out events.Stream
	for {
		var event events.Event
		err := dec.Decode(&event)
		if err == nil {
			out = append(out, event)
			continue
		}
		if err == io.EOF {
			return out, nil
		}
		return nil, err
	}
}

func WriteRunArtifacts(root string, runSpec *codesignspec.RunSpec, result *simulator.RunResult, opts WriteOptions) (WriteResult, error) {
	manifest, err := ManifestFromRun(runSpec, result, opts)
	if err != nil {
		return WriteResult{}, err
	}
	runDir := filepath.ToSlash(filepath.Join("experiments", safeSegment(runSpec.ExperimentID), "runs", safeSegment(result.RunID+"_"+runSpec.Backend)))
	absRunDir := filepath.Join(root, filepath.FromSlash(runDir))
	if err := os.MkdirAll(absRunDir, 0o755); err != nil {
		return WriteResult{}, err
	}
	runSpecRel := filepath.ToSlash(filepath.Join(runDir, "run.yaml"))
	manifestRel := filepath.ToSlash(filepath.Join(runDir, "run_manifest.json"))
	if err := writeRunSpec(filepath.Join(root, filepath.FromSlash(runSpecRel)), runSpec); err != nil {
		return WriteResult{}, err
	}
	manifest.Artifacts = append(manifest.Artifacts, ArtifactRef{Type: "run_spec", Path: runSpecRel, Description: "Codesign run specification"})
	eventsRel := ""
	if opts.WriteEvents {
		eventsRel = filepath.ToSlash(filepath.Join(runDir, "events.jsonl"))
		if err := WriteEventsJSONL(filepath.Join(root, filepath.FromSlash(eventsRel)), result.Events); err != nil {
			return WriteResult{}, err
		}
		manifest.Artifacts = append(manifest.Artifacts, ArtifactRef{Type: "events_jsonl", Path: eventsRel, Description: "Full codesign event stream"})
	}
	if err := WriteManifest(filepath.Join(root, filepath.FromSlash(manifestRel)), manifest); err != nil {
		return WriteResult{}, err
	}
	return WriteResult{RootDir: root, RunDir: runDir, RunSpecPath: runSpecRel, ManifestPath: manifestRel, EventsPath: eventsRel, Manifest: manifest}, nil
}

func ConfigHash(runSpec *codesignspec.RunSpec) (string, error) {
	b, err := json.Marshal(runSpec)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func writeRunSpec(path string, runSpec *codesignspec.RunSpec) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	return codesignspec.WriteRunYAML(f, runSpec)
}

var unsafeSegment = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func safeSegment(s string) string {
	s = strings.Trim(unsafeSegment.ReplaceAllString(s, "-"), "-._")
	if s == "" {
		return "untitled"
	}
	return s
}
