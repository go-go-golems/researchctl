package experimentjs

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dop251/goja"
	"github.com/go-go-golems/go-go-goja/pkg/engine"
	"github.com/go-go-golems/researchctl/pkg/codesign/artifacts"
	_ "github.com/go-go-golems/researchctl/pkg/gojamodules/codesign"
)

type Options struct {
	EntryPath string
	OutDir    string
	Events    bool
	ProjectID string
	RunID     string
	Strict    bool
}

type RuntimeContext struct {
	Entry     string `json:"entry" yaml:"entry"`
	Out       string `json:"out" yaml:"out"`
	Events    bool   `json:"events" yaml:"events"`
	ProjectID string `json:"projectId,omitempty" yaml:"projectId,omitempty"`
	RunID     string `json:"runId,omitempty" yaml:"runId,omitempty"`
	Strict    bool   `json:"strict,omitempty" yaml:"strict,omitempty"`
}

type Result struct {
	Entry               string         `json:"entry" yaml:"entry"`
	Out                 string         `json:"out" yaml:"out"`
	ProgramManifestPath string         `json:"programManifestPath,omitempty" yaml:"programManifestPath,omitempty"`
	Context             RuntimeContext `json:"context" yaml:"context"`
}

func RunFile(ctx context.Context, opts Options) (*Result, error) {
	entry, err := filepath.Abs(opts.EntryPath)
	if err != nil {
		return nil, fmt.Errorf("resolve experiment path: %w", err)
	}
	if strings.ToLower(filepath.Ext(entry)) != ".js" {
		return nil, fmt.Errorf("codesign experiment runner only accepts .js files, got %q", filepath.Ext(entry))
	}
	if _, err := os.Stat(entry); err != nil {
		return nil, fmt.Errorf("experiment script not found %q: %w", entry, err)
	}
	out := strings.TrimSpace(opts.OutDir)
	if out == "" {
		out = "."
	}
	absOut, err := filepath.Abs(out)
	if err != nil {
		return nil, fmt.Errorf("resolve output directory: %w", err)
	}
	runtimeCtx := RuntimeContext{Entry: filepath.ToSlash(entry), Out: filepath.ToSlash(absOut), Events: opts.Events, ProjectID: opts.ProjectID, RunID: opts.RunID, Strict: opts.Strict}

	requireOpt, err := engine.RequireOptionWithModuleRootsFromScript(entry, engine.DefaultModuleRootsOptions())
	if err != nil {
		return nil, fmt.Errorf("resolve module roots from experiment %q: %w", entry, err)
	}
	factory, err := engine.NewRuntimeFactoryBuilder().
		WithRequireOptions(requireOpt).
		UseModuleMiddleware(engine.MiddlewareOnly("codesign")).
		WithRuntimeInitializers(contextInitializer{ctx: runtimeCtx}).
		Build()
	if err != nil {
		return nil, fmt.Errorf("build experiment runtime: %w", err)
	}
	rt, err := factory.NewRuntime(engine.WithStartupContext(ctx), engine.WithLifetimeContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("create experiment runtime: %w", err)
	}
	defer func() { _ = rt.Close(context.Background()) }()

	var registeredSources []string
	var registeredCallbacks []artifacts.CallbackSource
	_, err = rt.Owner.Call(ctx, "codesign.experiment.run", func(_ context.Context, vm *goja.Runtime) (any, error) {
		if _, err := rt.Require.Require(entry); err != nil {
			return nil, err
		}
		registeredSources = exportStringSlice(vm, "__codesignRegisteredSources")
		registeredCallbacks = exportCallbackSources(vm, "__codesignRegisteredCallbackSources")
		return nil, nil
	})
	if err != nil {
		return nil, fmt.Errorf("run experiment script %s: %w", entry, err)
	}
	programManifestPath, err := writeProgramManifest(absOut, entry, registeredSources, registeredCallbacks)
	if err != nil {
		return nil, err
	}
	return &Result{Entry: filepath.ToSlash(entry), Out: filepath.ToSlash(absOut), ProgramManifestPath: programManifestPath, Context: runtimeCtx}, nil
}

func writeProgramManifest(outDir, entry string, registeredSources []string, callbacks []artifacts.CallbackSource) (string, error) {
	entryRef, err := artifacts.SourceRefForPath(entry)
	if err != nil {
		return "", err
	}
	sources := make([]artifacts.SourceRef, 0, len(registeredSources))
	seen := map[string]struct{}{entryRef.Path: {}}
	for _, source := range registeredSources {
		resolved, err := resolveSourcePath(entry, source)
		if err != nil {
			return "", err
		}
		ref, err := artifacts.SourceRefForPath(resolved)
		if err != nil {
			return "", err
		}
		if _, ok := seen[ref.Path]; ok {
			continue
		}
		seen[ref.Path] = struct{}{}
		sources = append(sources, ref)
	}
	manifest := artifacts.ProgramManifest{
		SchemaVersion: artifacts.ManifestSchemaVersion,
		Kind:          artifacts.ProgramManifestKind,
		Entry:         entryRef,
		LocalSources:  sources,
		Runtime:       artifacts.RuntimeRef{Command: "researchctl experiment run", SelectedModules: []string{"codesign"}},
		Callbacks:     dedupeCallbacks(callbacks),
	}
	rel := filepath.ToSlash(filepath.Join("program", "program_manifest.yaml"))
	path := filepath.Join(outDir, filepath.FromSlash(rel))
	if err := artifacts.WriteProgramManifest(path, manifest); err != nil {
		return "", err
	}
	return rel, nil
}

func resolveSourcePath(entry, source string) (string, error) {
	if strings.TrimSpace(source) == "" {
		return "", fmt.Errorf("registered source path is empty")
	}
	if filepath.IsAbs(source) {
		return filepath.Clean(source), nil
	}
	cwdCandidate, err := filepath.Abs(source)
	if err == nil {
		if _, statErr := os.Stat(cwdCandidate); statErr == nil {
			return cwdCandidate, nil
		}
	}
	entryCandidate := filepath.Join(filepath.Dir(entry), source)
	if _, err := os.Stat(entryCandidate); err != nil {
		return "", fmt.Errorf("registered source %q not found relative to cwd or entry dir: %w", source, err)
	}
	return filepath.Clean(entryCandidate), nil
}

func dedupeCallbacks(in []artifacts.CallbackSource) []artifacts.CallbackSource {
	out := make([]artifacts.CallbackSource, 0, len(in))
	seen := map[string]struct{}{}
	for _, cb := range in {
		key := cb.Kind + "\x00" + cb.ID + "\x00" + cb.Source
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, cb)
	}
	return out
}

func exportStringSlice(vm *goja.Runtime, name string) []string {
	value := vm.Get(name)
	if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return nil
	}
	var out []string
	if err := vm.ExportTo(value, &out); err != nil {
		return nil
	}
	return out
}

func exportCallbackSources(vm *goja.Runtime, name string) []artifacts.CallbackSource {
	value := vm.Get(name)
	if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return nil
	}
	var out []artifacts.CallbackSource
	if err := vm.ExportTo(value, &out); err != nil {
		return nil
	}
	return out
}

type contextInitializer struct {
	ctx RuntimeContext
}

func (i contextInitializer) ID() string { return "codesign-experiment-context" }

func (i contextInitializer) InitRuntime(ctx *engine.RuntimeInitializationContext) error {
	if ctx == nil || ctx.VM == nil {
		return fmt.Errorf("runtime initialization context is nil")
	}
	value := map[string]any{
		"entry":  i.ctx.Entry,
		"out":    i.ctx.Out,
		"events": i.ctx.Events,
		"strict": i.ctx.Strict,
	}
	if i.ctx.ProjectID != "" {
		value["projectId"] = i.ctx.ProjectID
	}
	if i.ctx.RunID != "" {
		value["runId"] = i.ctx.RunID
	}
	return ctx.VM.Set("__codesignContext", value)
}
