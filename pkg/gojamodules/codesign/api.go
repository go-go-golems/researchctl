package codesign

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/dop251/goja"
	"github.com/go-go-golems/researchctl/pkg/codesign/artifacts"
	"github.com/go-go-golems/researchctl/pkg/codesign/simulator"
	codesignspec "github.com/go-go-golems/researchctl/pkg/codesign/spec"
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
