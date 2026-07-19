package projectio

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dop251/goja"
	"github.com/dop251/goja_nodejs/require"
	"github.com/go-go-golems/go-go-goja/pkg/engine"
	_ "github.com/go-go-golems/researchctl/pkg/gojamodules/researchctl"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
)

func LoadProject(ctx context.Context, path string) (*spec.ResearchProjectSpec, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".yaml", ".yml", ".json", "":
		// codeql[go/path-injection] -- this is the explicit local file argument of the CLI/library API; HTTP callers must resolve it inside their workspace first.
		return spec.ReadProject(path)
	case ".js", ".cjs":
		return LoadProjectJS(ctx, path)
	case ".ts":
		return nil, fmt.Errorf("TypeScript project files are not supported yet; compile to JavaScript first")
	default:
		return nil, fmt.Errorf("unsupported project file extension %q", filepath.Ext(path))
	}
}

func LoadProjectJS(ctx context.Context, path string) (*spec.ResearchProjectSpec, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	factory, err := engine.NewRuntimeFactoryBuilder(
		engine.WithRequireOptions(require.WithGlobalFolders(filepath.Dir(abs))),
	).
		UseModuleMiddleware(engine.MiddlewareOnly("researchctl")).
		Build()
	if err != nil {
		return nil, err
	}
	rt, err := factory.NewRuntime(engine.WithStartupContext(ctx), engine.WithLifetimeContext(ctx))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rt.Close(context.Background()) }()
	b, err := os.ReadFile(abs)
	if err != nil {
		return nil, err
	}
	var project spec.ResearchProjectSpec
	_, err = rt.Owner.Call(ctx, "researchctl.loadProjectJS", func(_ context.Context, vm *goja.Runtime) (any, error) {
		wrapped := "var module = { exports: {} }; var exports = module.exports;\n" + string(b) + "\n;globalThis.__researchctlProject = module.exports;"
		_, runErr := vm.RunScript(abs, wrapped)
		if runErr != nil {
			return nil, runErr
		}
		v := vm.Get("__researchctlProject")
		if v == nil || goja.IsUndefined(v) || goja.IsNull(v) {
			return nil, fmt.Errorf("project script did not export a project spec or builder")
		}
		obj := v.ToObject(vm)
		if fn, ok := goja.AssertFunction(obj.Get("toSpec")); ok {
			v2, callErr := fn(v)
			if callErr != nil {
				return nil, callErr
			}
			v = v2
		}
		if err := vm.ExportTo(v, &project); err != nil {
			return nil, err
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	return &project, nil
}
