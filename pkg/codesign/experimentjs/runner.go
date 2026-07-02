package experimentjs

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dop251/goja"
	"github.com/go-go-golems/go-go-goja/pkg/engine"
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
	Entry   string         `json:"entry" yaml:"entry"`
	Out     string         `json:"out" yaml:"out"`
	Context RuntimeContext `json:"context" yaml:"context"`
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

	_, err = rt.Owner.Call(ctx, "codesign.experiment.run", func(_ context.Context, vm *goja.Runtime) (any, error) {
		_ = vm
		return rt.Require.Require(entry)
	})
	if err != nil {
		return nil, fmt.Errorf("run experiment script %s: %w", entry, err)
	}
	return &Result{Entry: filepath.ToSlash(entry), Out: filepath.ToSlash(absOut), Context: runtimeCtx}, nil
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
