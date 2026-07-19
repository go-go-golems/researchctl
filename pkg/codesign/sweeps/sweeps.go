package sweeps

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-go-golems/researchctl/pkg/codesign/artifacts"
	"github.com/go-go-golems/researchctl/pkg/codesign/builtin"
	"github.com/go-go-golems/researchctl/pkg/codesign/simulator"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
	"gopkg.in/yaml.v3"
)

const KindCodesignSweep = "CodesignSweep"

type SweepSpec struct {
	SchemaVersion int                  `json:"schemaVersion" yaml:"schemaVersion"`
	Kind          string               `json:"kind" yaml:"kind"`
	Name          string               `json:"name" yaml:"name"`
	SweepID       string               `json:"sweepId" yaml:"sweepId"`
	Base          codesignspec.RunSpec `json:"base" yaml:"base"`
	Axes          []AxisSpec           `json:"axes" yaml:"axes"`
}

type AxisSpec struct {
	Name   string `json:"name" yaml:"name"`
	Path   string `json:"path" yaml:"path"`
	Values []any  `json:"values" yaml:"values"`
}

type CaseSpec struct {
	ID     string               `json:"id" yaml:"id"`
	Name   string               `json:"name" yaml:"name"`
	Values map[string]any       `json:"values" yaml:"values"`
	Run    codesignspec.RunSpec `json:"run" yaml:"run"`
}

type RunSummary struct {
	CaseID   string                   `json:"caseId" yaml:"caseId"`
	RunID    string                   `json:"runId" yaml:"runId"`
	Values   map[string]any           `json:"values" yaml:"values"`
	Manifest artifacts.RunManifest    `json:"manifest" yaml:"manifest"`
	Metrics  []artifacts.MetricResult `json:"metrics" yaml:"metrics"`
}

type ExecuteOptions struct {
	OutDir      string
	WriteEvents bool
	StartedAt   time.Time
}

type ExecuteResult struct {
	SweepID   string                  `json:"sweepId" yaml:"sweepId"`
	Cases     []RunSummary            `json:"cases" yaml:"cases"`
	Artifacts []artifacts.ArtifactRef `json:"artifacts,omitempty" yaml:"artifacts,omitempty"`
}

func ReadSweep(path string) (*SweepSpec, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var sweep SweepSpec
	if strings.EqualFold(filepath.Ext(path), ".json") {
		if err := json.Unmarshal(b, &sweep); err != nil {
			return nil, err
		}
	} else if err := yaml.Unmarshal(b, &sweep); err != nil {
		return nil, err
	}
	return &sweep, nil
}

func Expand(spec *SweepSpec) ([]CaseSpec, error) {
	if spec == nil {
		return nil, fmt.Errorf("sweep spec is nil")
	}
	if spec.SweepID == "" {
		return nil, fmt.Errorf("sweepId is required")
	}
	if len(spec.Axes) == 0 {
		return nil, fmt.Errorf("at least one sweep axis is required")
	}
	for _, axis := range spec.Axes {
		if axis.Name == "" || axis.Path == "" || len(axis.Values) == 0 {
			return nil, fmt.Errorf("axis name, path, and values are required")
		}
	}
	cases := []CaseSpec{}
	var walk func(int, map[string]any, codesignspec.RunSpec) error
	walk = func(idx int, values map[string]any, run codesignspec.RunSpec) error {
		if idx == len(spec.Axes) {
			caseID := fmt.Sprintf("case-%03d", len(cases)+1)
			run.Name = strings.TrimSpace(spec.Base.Name + " " + caseID)
			if run.Name == caseID {
				run.Name = spec.Name + " " + caseID
			}
			cases = append(cases, CaseSpec{ID: caseID, Name: run.Name, Values: cloneMap(values), Run: run})
			return nil
		}
		axis := spec.Axes[idx]
		for _, value := range axis.Values {
			nextRun := cloneRun(run)
			if err := SetPath(&nextRun, axis.Path, value); err != nil {
				return err
			}
			nextValues := cloneMap(values)
			nextValues[axis.Name] = value
			if err := walk(idx+1, nextValues, nextRun); err != nil {
				return err
			}
		}
		return nil
	}
	return cases, walk(0, map[string]any{}, cloneRun(spec.Base))
}

func Execute(ctx context.Context, spec *SweepSpec, opts ExecuteOptions) (*ExecuteResult, error) {
	cases, err := Expand(spec)
	if err != nil {
		return nil, err
	}
	reg, err := builtin.NewRegistry()
	if err != nil {
		return nil, err
	}
	out := &ExecuteResult{SweepID: spec.SweepID}
	for _, c := range cases {
		if result := codesignspec.ValidateRun(&c.Run); !result.OK() {
			return nil, fmt.Errorf("case %s validation failed with %d issue(s)", c.ID, len(result.Issues))
		}
		runResult, err := simulator.New(reg, simulator.WithRunID(spec.SweepID+"-"+c.ID)).Run(ctx, &c.Run)
		if err != nil {
			return nil, err
		}
		write, err := artifacts.WriteRunArtifacts(filepath.Join(opts.OutDir, spec.SweepID), &c.Run, runResult, artifacts.WriteOptions{WriteEvents: opts.WriteEvents, StartedAt: opts.StartedAt})
		if err != nil {
			return nil, err
		}
		manifest := write.Manifest
		manifest.ParentSweepID = spec.SweepID
		manifest.SweptValues = cloneMap(c.Values)
		if err := artifacts.WriteManifest(filepath.Join(opts.OutDir, spec.SweepID, filepath.FromSlash(write.ManifestPath)), manifest); err != nil {
			return nil, err
		}
		out.Cases = append(out.Cases, RunSummary{CaseID: c.ID, RunID: runResult.RunID, Values: c.Values, Manifest: manifest, Metrics: runResult.Metrics})
	}
	return out, nil
}

func SetPath(run *codesignspec.RunSpec, path string, value any) error {
	parts := strings.Split(path, ".")
	if len(parts) == 0 {
		return fmt.Errorf("empty path")
	}
	switch parts[0] {
	case "backend":
		if len(parts) != 1 {
			return fmt.Errorf("unsupported backend path %q", path)
		}
		run.Backend = fmt.Sprint(value)
	case "workload":
		return setWorkloadPath(&run.Workload, parts[1:], value, path)
	case "policy":
		return setObjectPath(&run.Policy.Config, parts[1:], value, path)
	case "topology":
		return setTopologyPath(&run.Topology, parts[1:], value, path)
	default:
		return fmt.Errorf("unsupported sweep path %q", path)
	}
	return nil
}

func setWorkloadPath(workload *codesignspec.WorkloadSpec, parts []string, value any, original string) error {
	if len(parts) == 0 {
		return fmt.Errorf("unsupported workload path %q", original)
	}
	switch parts[0] {
	case "type":
		workload.Type = fmt.Sprint(value)
	case "count":
		workload.Count = int(asFloat(value))
	case "interarrivalNs":
		workload.InterarrivalNS = int64(asFloat(value))
	case "config":
		return setObjectPath(&workload.Config, parts[1:], value, original)
	case "stages":
		if len(parts) < 3 {
			return fmt.Errorf("stage path must be workload.stages.<id>.<field>")
		}
		stageID := parts[1]
		for i := range workload.Stages {
			if workload.Stages[i].ID == stageID {
				return setStagePath(&workload.Stages[i], parts[2:], value, original)
			}
		}
		return fmt.Errorf("stage %q not found", stageID)
	default:
		return fmt.Errorf("unsupported workload path %q", original)
	}
	return nil
}

func setStagePath(stage *codesignspec.StageSpec, parts []string, value any, original string) error {
	if len(parts) != 1 {
		return fmt.Errorf("unsupported stage path %q", original)
	}
	switch parts[0] {
	case "computeUnits":
		stage.ComputeUnits = asFloat(value)
	case "bytesIn":
		stage.BytesIn = int64(asFloat(value))
	case "bytesOut":
		stage.BytesOut = int64(asFloat(value))
	case "accessPattern":
		stage.AccessPattern = fmt.Sprint(value)
	case "stride":
		stage.Stride = asFloat(value)
	case "divergenceFactor":
		stage.DivergenceFactor = asFloat(value)
	case "mathCycles":
		stage.MathCycles = asFloat(value)
	case "memoryBytes":
		stage.MemoryBytes = int64(asFloat(value))
	default:
		return fmt.Errorf("unsupported stage path %q", original)
	}
	return nil
}

func setTopologyPath(topology *codesignspec.TopologySpec, parts []string, value any, original string) error {
	if len(parts) < 4 || parts[0] != "devices" || parts[2] != "config" {
		return fmt.Errorf("unsupported topology path %q", original)
	}
	deviceID := parts[1]
	for i := range topology.Devices {
		if topology.Devices[i].ID == deviceID {
			return setObjectPath(&topology.Devices[i].Config, parts[3:], value, original)
		}
	}
	return fmt.Errorf("device %q not found", deviceID)
}

func setObjectPath(obj *codesignspec.JsonObject, parts []string, value any, original string) error {
	if len(parts) == 0 {
		return fmt.Errorf("unsupported object path %q", original)
	}
	if *obj == nil {
		*obj = codesignspec.JsonObject{}
	}
	if len(parts) == 1 {
		(*obj)[parts[0]] = value
		return nil
	}
	child, _ := (*obj)[parts[0]].(map[string]any)
	if child == nil {
		child = map[string]any{}
	}
	jsonObj := codesignspec.JsonObject(child)
	if err := setObjectPath(&jsonObj, parts[1:], value, original); err != nil {
		return err
	}
	(*obj)[parts[0]] = map[string]any(jsonObj)
	return nil
}

func cloneRun(in codesignspec.RunSpec) codesignspec.RunSpec {
	b, _ := json.Marshal(in)
	var out codesignspec.RunSpec
	_ = json.Unmarshal(b, &out)
	return out
}

func cloneMap(in map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range in {
		out[k] = v
	}
	return out
}

func asFloat(v any) float64 {
	switch n := v.(type) {
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case float64:
		return n
	case float32:
		return float64(n)
	case uint64:
		return float64(n)
	case uint:
		return float64(n)
	default:
		return 0
	}
}
