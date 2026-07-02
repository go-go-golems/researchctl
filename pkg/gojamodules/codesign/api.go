package codesign

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dop251/goja"
	"github.com/go-go-golems/researchctl/pkg/codesign/artifacts"
	"github.com/go-go-golems/researchctl/pkg/codesign/simulator"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
	"gopkg.in/yaml.v3"
)

func (m *moduleRuntime) validateRun(v goja.Value) (any, error) {
	runSpec, err := m.valueToRunSpec(v)
	if err != nil {
		return nil, err
	}
	return m.toJSExport(codesignspec.ValidateRun(runSpec))
}

func (m *moduleRuntime) toSpec(v goja.Value) (any, error) {
	runSpec, err := m.valueToRunSpec(v)
	if err != nil {
		return nil, err
	}
	return m.toJSExport(runSpec)
}

func (m *moduleRuntime) run(v goja.Value, opts ...goja.Value) (any, error) {
	runSpec, err := m.valueToRunSpec(v)
	if err != nil {
		return nil, err
	}
	options := runOptions{}
	if len(opts) > 0 {
		if err := m.decodeOptions(opts[0], &options); err != nil {
			return nil, err
		}
	}
	result, err := m.executeRun(context.Background(), runSpec, options)
	if err != nil {
		return nil, err
	}
	return m.toJSExport(result)
}

func (m *moduleRuntime) executeRun(ctx context.Context, runSpec *codesignspec.RunSpec, opts runOptions) (*simulator.RunResult, error) {
	if validation := codesignspec.ValidateRun(runSpec); !validation.OK() {
		return nil, fmt.Errorf("codesign run validation failed with %d issue(s)", len(validation.Issues))
	}
	reg, err := m.registry()
	if err != nil {
		return nil, err
	}
	simOpts := []simulator.Option{}
	if opts.RunID != "" {
		simOpts = append(simOpts, simulator.WithRunID(opts.RunID))
	}
	return simulator.New(reg, simOpts...).Run(ctx, runSpec)
}

func (m *moduleRuntime) manifest(specValue goja.Value, resultValue goja.Value, opts ...goja.Value) (any, error) {
	runSpec, err := m.valueToRunSpec(specValue)
	if err != nil {
		return nil, err
	}
	result, err := m.valueToRunResult(resultValue)
	if err != nil {
		return nil, err
	}
	options := manifestOptions{}
	if len(opts) > 0 {
		if err := m.decodeOptions(opts[0], &options); err != nil {
			return nil, err
		}
	}
	startedAt, err := startedAtOption(options.StartedAt)
	if err != nil {
		return nil, err
	}
	manifest, err := artifacts.ManifestFromRun(runSpec, result, artifacts.WriteOptions{StartedAt: startedAt, ProjectID: options.ProjectID})
	if err != nil {
		return nil, err
	}
	return m.toJSExport(manifest)
}

func (m *moduleRuntime) writeArtifacts(specValue goja.Value, resultValue goja.Value, opts ...goja.Value) (any, error) {
	runSpec, err := m.valueToRunSpec(specValue)
	if err != nil {
		return nil, err
	}
	result, err := m.valueToRunResult(resultValue)
	if err != nil {
		return nil, err
	}
	options := writeArtifactsOptions{Out: "."}
	if len(opts) > 0 {
		if err := m.decodeOptions(opts[0], &options); err != nil {
			return nil, err
		}
	}
	startedAt, err := startedAtOption(options.StartedAt)
	if err != nil {
		return nil, err
	}
	out := options.Out
	if strings.TrimSpace(out) == "" {
		out = "."
	}
	writeResult, err := artifacts.WriteRunArtifacts(filepath.Clean(out), runSpec, result, artifacts.WriteOptions{StartedAt: startedAt, WriteEvents: options.Events, ProjectID: options.ProjectID})
	if err != nil {
		return nil, err
	}
	return m.toJSExport(writeResult)
}

func (m *moduleRuntime) configHash(v goja.Value) (string, error) {
	runSpec, err := m.valueToRunSpec(v)
	if err != nil {
		return "", err
	}
	return artifacts.ConfigHash(runSpec)
}

func (m *moduleRuntime) summarize(v goja.Value) (string, error) {
	result, err := m.valueToRunResult(v)
	if err != nil {
		return "", err
	}
	parts := make([]string, 0, len(result.Metrics))
	for _, metric := range result.Metrics {
		b, err := json.Marshal(metric.Value)
		if err != nil {
			return "", err
		}
		parts = append(parts, fmt.Sprintf("%s=%s", metric.ID, string(b)))
	}
	return strings.Join(parts, ", "), nil
}

func (m *moduleRuntime) context() any {
	value := m.vm.Get("__codesignContext")
	if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return map[string]any{}
	}
	return value.Export()
}

func (m *moduleRuntime) toYaml(v goja.Value) (string, error) {
	b, err := yaml.Marshal(v.Export())
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (m *moduleRuntime) loadYaml(path string) (any, error) {
	b, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	var out any
	if err := yaml.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	return out, nil
}

type writeYamlArtifactOptions struct {
	Out  string `json:"out"`
	Path string `json:"path"`
}

func (m *moduleRuntime) writeYamlArtifact(kind string, value goja.Value, opts ...goja.Value) (any, error) {
	options := writeYamlArtifactOptions{Out: "."}
	if len(opts) > 0 {
		if err := m.decodeOptions(opts[0], &options); err != nil {
			return nil, err
		}
	}
	out := strings.TrimSpace(options.Out)
	if out == "" {
		out = "."
	}
	rel := strings.TrimSpace(options.Path)
	if rel == "" {
		name := strings.TrimSpace(kind)
		if name == "" {
			name = "artifact"
		}
		rel = safeArtifactSegment(name) + ".yaml"
	}
	if filepath.IsAbs(rel) {
		return nil, fmt.Errorf("artifact path must be relative: %s", rel)
	}
	path := filepath.Join(filepath.Clean(out), filepath.FromSlash(filepath.ToSlash(rel)))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	b, err := yaml.Marshal(value.Export())
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return nil, err
	}
	return m.toJSExport(artifacts.ArtifactRef{Type: kind, Path: filepath.ToSlash(rel), Description: "YAML artifact written by codesign JavaScript runtime"})
}

func (m *moduleRuntime) registerSource(path string) error {
	return appendGlobalArray(m.vm, "__codesignRegisteredSources", path)
}

func (m *moduleRuntime) registerCallbackSource(kind, id, source string) error {
	return appendGlobalArray(m.vm, "__codesignRegisteredCallbackSources", artifacts.CallbackSource{Kind: kind, ID: id, Source: source})
}

func appendGlobalArray(vm *goja.Runtime, name string, value any) error {
	current := vm.Get(name)
	var items []any
	if current != nil && !goja.IsUndefined(current) && !goja.IsNull(current) {
		if err := vm.ExportTo(current, &items); err != nil {
			return err
		}
	}
	items = append(items, value)
	return vm.Set(name, items)
}

func safeArtifactSegment(s string) string {
	s = strings.Trim(strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			return r
		}
		return '-'
	}, s), "-._")
	if s == "" {
		return "artifact"
	}
	return s
}
