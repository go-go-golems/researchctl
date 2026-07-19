package spec

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	SupportedSchemaVersion = 1
	KindCodesignRun        = "CodesignRun"
)

type JsonObject map[string]any

type RunSpec struct {
	SchemaVersion int          `json:"schemaVersion" yaml:"schemaVersion"`
	Kind          string       `json:"kind" yaml:"kind"`
	Name          string       `json:"name" yaml:"name"`
	ExperimentID  string       `json:"experimentId" yaml:"experimentId"`
	Backend       string       `json:"backend" yaml:"backend"`
	Topology      TopologySpec `json:"topology" yaml:"topology"`
	Workload      WorkloadSpec `json:"workload" yaml:"workload"`
	Policy        PolicySpec   `json:"policy" yaml:"policy"`
	Metrics       []MetricSpec `json:"metrics,omitempty" yaml:"metrics,omitempty"`
}

type TopologySpec struct {
	Devices []DeviceSpec `json:"devices" yaml:"devices"`
}

type DeviceSpec struct {
	ID     string     `json:"id" yaml:"id"`
	Type   string     `json:"type" yaml:"type"`
	Config JsonObject `json:"config,omitempty" yaml:"config,omitempty"`
}

type WorkloadSpec struct {
	Type           string      `json:"type" yaml:"type"`
	Count          int         `json:"count,omitempty" yaml:"count,omitempty"`
	InterarrivalNS int64       `json:"interarrivalNs,omitempty" yaml:"interarrivalNs,omitempty"`
	Config         JsonObject  `json:"config,omitempty" yaml:"config,omitempty"`
	Stages         []StageSpec `json:"stages" yaml:"stages"`
}

type StageSpec struct {
	ID               string     `json:"id" yaml:"id"`
	ComputeUnits     float64    `json:"computeUnits" yaml:"computeUnits"`
	BytesIn          int64      `json:"bytesIn,omitempty" yaml:"bytesIn,omitempty"`
	BytesOut         int64      `json:"bytesOut,omitempty" yaml:"bytesOut,omitempty"`
	SupportedDevices []string   `json:"supportedDevices,omitempty" yaml:"supportedDevices,omitempty"`
	AccessPattern    string     `json:"accessPattern,omitempty" yaml:"accessPattern,omitempty"`
	Stride           float64    `json:"stride,omitempty" yaml:"stride,omitempty"`
	DivergenceFactor float64    `json:"divergenceFactor,omitempty" yaml:"divergenceFactor,omitempty"`
	BranchCount      int        `json:"branchCount,omitempty" yaml:"branchCount,omitempty"`
	MathCycles       float64    `json:"mathCycles,omitempty" yaml:"mathCycles,omitempty"`
	MemoryBytes      int64      `json:"memoryBytes,omitempty" yaml:"memoryBytes,omitempty"`
	Config           JsonObject `json:"config,omitempty" yaml:"config,omitempty"`
}

type PolicySpec struct {
	ID     string     `json:"id" yaml:"id"`
	Type   string     `json:"type" yaml:"type"`
	Config JsonObject `json:"config,omitempty" yaml:"config,omitempty"`
}

type MetricSpec struct {
	ID     string     `json:"id" yaml:"id"`
	Type   string     `json:"type" yaml:"type"`
	Config JsonObject `json:"config,omitempty" yaml:"config,omitempty"`
}

type Issue struct {
	Code    string `json:"code" yaml:"code"`
	Path    string `json:"path" yaml:"path"`
	Message string `json:"message" yaml:"message"`
}

type ValidationResult struct {
	Issues []Issue `json:"issues" yaml:"issues"`
}

func (r ValidationResult) OK() bool { return len(r.Issues) == 0 }

func (r *ValidationResult) add(code, path, message string) {
	r.Issues = append(r.Issues, Issue{Code: code, Path: path, Message: message})
}

func ReadRun(path string) (*RunSpec, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json":
		return DecodeRunJSON(f)
	case ".yaml", ".yml", "":
		return DecodeRunYAML(f)
	default:
		return nil, fmt.Errorf("unsupported codesign run file extension %q", filepath.Ext(path))
	}
}

func DecodeRunYAML(r io.Reader) (*RunSpec, error) {
	var run RunSpec
	dec := yaml.NewDecoder(r)
	dec.KnownFields(true)
	if err := dec.Decode(&run); err != nil {
		return nil, err
	}
	return &run, nil
}

func DecodeRunJSON(r io.Reader) (*RunSpec, error) {
	var run RunSpec
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&run); err != nil {
		return nil, err
	}
	return &run, nil
}

func WriteRunYAML(w io.Writer, run *RunSpec) error {
	enc := yaml.NewEncoder(w)
	enc.SetIndent(2)
	if err := enc.Encode(run); err != nil {
		_ = enc.Close()
		return err
	}
	return enc.Close()
}

func WriteRunJSON(w io.Writer, run *RunSpec, pretty bool) error {
	enc := json.NewEncoder(w)
	if pretty {
		enc.SetIndent("", "  ")
	}
	return enc.Encode(run)
}

func ValidateRun(run *RunSpec) ValidationResult {
	var result ValidationResult
	if run == nil {
		result.add("nil_run", "$", "run spec is nil")
		return result
	}
	if run.SchemaVersion != SupportedSchemaVersion {
		result.add("unsupported_schema_version", "schemaVersion", fmt.Sprintf("schemaVersion must be %d", SupportedSchemaVersion))
	}
	if run.Kind != KindCodesignRun {
		result.add("invalid_kind", "kind", fmt.Sprintf("kind must be %q", KindCodesignRun))
	}
	required(&result, "name", run.Name, "run name is required")
	required(&result, "experimentId", run.ExperimentID, "experimentId is required")
	required(&result, "backend", run.Backend, "backend is required")
	validateTopology(&result, run)
	validateWorkload(&result, run)
	required(&result, "policy.type", run.Policy.Type, "policy type is required")
	for i, metric := range run.Metrics {
		required(&result, fmt.Sprintf("metrics[%d].id", i), metric.ID, "metric id is required")
		required(&result, fmt.Sprintf("metrics[%d].type", i), metric.Type, "metric type is required")
	}
	return result
}

func validateTopology(result *ValidationResult, run *RunSpec) {
	if len(run.Topology.Devices) == 0 {
		result.add("required", "topology.devices", "at least one device is required")
		return
	}
	seen := map[string]int{}
	for i, device := range run.Topology.Devices {
		path := fmt.Sprintf("topology.devices[%d]", i)
		required(result, path+".id", device.ID, "device id is required")
		required(result, path+".type", device.Type, "device type is required")
		if device.ID != "" {
			if first, ok := seen[device.ID]; ok {
				result.add("duplicate_device_id", path+".id", fmt.Sprintf("device id %q already used at topology.devices[%d]", device.ID, first))
			}
			seen[device.ID] = i
		}
	}
}

func validateWorkload(result *ValidationResult, run *RunSpec) {
	required(result, "workload.type", run.Workload.Type, "workload type is required")
	// closed_loop derives its request count from clients * requestsPerClient
	// (or an explicit "requests" config key) in the workload factory, so a
	// non-positive Count is valid for that type.
	if run.Workload.Type != "trace" && run.Workload.Type != "closed_loop" && run.Workload.Count <= 0 {
		result.add("invalid_count", "workload.count", "workload count must be positive")
	}
	if run.Workload.InterarrivalNS < 0 {
		result.add("invalid_interarrival", "workload.interarrivalNs", "workload interarrivalNs cannot be negative")
	}
	if len(run.Workload.Stages) == 0 {
		result.add("required", "workload.stages", "at least one workload stage is required")
		return
	}
	deviceIDs := map[string]bool{}
	for _, d := range run.Topology.Devices {
		deviceIDs[d.ID] = true
	}
	seen := map[string]int{}
	for i, stage := range run.Workload.Stages {
		path := fmt.Sprintf("workload.stages[%d]", i)
		required(result, path+".id", stage.ID, "stage id is required")
		if stage.ID != "" {
			if first, ok := seen[stage.ID]; ok {
				result.add("duplicate_stage_id", path+".id", fmt.Sprintf("stage id %q already used at workload.stages[%d]", stage.ID, first))
			}
			seen[stage.ID] = i
		}
		if stage.ComputeUnits <= 0 {
			result.add("invalid_compute_units", path+".computeUnits", "stage computeUnits must be positive")
		}
		if stage.BytesIn < 0 {
			result.add("invalid_bytes", path+".bytesIn", "stage bytesIn cannot be negative")
		}
		if stage.BytesOut < 0 {
			result.add("invalid_bytes", path+".bytesOut", "stage bytesOut cannot be negative")
		}
		for j, id := range stage.SupportedDevices {
			if !deviceIDs[id] {
				result.add("missing_device_reference", fmt.Sprintf("%s.supportedDevices[%d]", path, j), fmt.Sprintf("stage references missing device %q", id))
			}
		}
	}
}

func required(result *ValidationResult, path string, value string, message string) {
	if strings.TrimSpace(value) == "" {
		result.add("required", path, message)
	}
}
