package researchctl

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dop251/goja"
	"github.com/go-go-golems/go-go-goja/pkg/engine"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
)

func TestResearchctlModuleBuildsProject(t *testing.T) {
	ctx := context.Background()
	factory, err := engine.NewRuntimeFactoryBuilder().UseModuleMiddleware(engine.MiddlewareOnly("researchctl")).Build()
	if err != nil {
		t.Fatalf("build runtime: %v", err)
	}
	rt, err := factory.NewRuntime(engine.WithStartupContext(ctx), engine.WithLifetimeContext(ctx))
	if err != nil {
		t.Fatalf("new runtime: %v", err)
	}
	defer func() { _ = rt.Close(context.Background()) }()
	ret, err := rt.Owner.Call(ctx, "test", func(_ context.Context, vm *goja.Runtime) (any, error) {
		v, err := vm.RunString(`
			const research = require("researchctl");
			research.project("PRJ-JS-PROJECT", "JS Project")
			 .goal("Goal", g => g.id("GOAL-001").status("active").priority("P0"))
			 .question("Question", q => q.id("Q-001").hypothesize("H-001"))
			 .hypothesis("Claim", h => h.id("H-001").testedBy("EXP-001"))
			 .experiment("Experiment", e => e.id("EXP-001").tests("H-001"))
			 .toSpec();
		`)
		if err != nil {
			return nil, err
		}
		return v.Export(), nil
	})
	if err != nil {
		t.Fatalf("run JS: %v", err)
	}
	project, ok := ret.(*spec.ResearchProjectSpec)
	if !ok {
		t.Fatalf("expected *ResearchProjectSpec, got %T", ret)
	}
	if project.ID != "PRJ-JS-PROJECT" || project.Name != "JS Project" || len(project.Goals) != 1 || len(project.Experiments) != 1 {
		t.Fatalf("bad project: %#v", project)
	}
}

func TestTypeScriptDeclarationGolden(t *testing.T) {
	declaration := (module{}).TypeScriptModule()
	got := strings.Join(declaration.RawDTS, "\n") + "\n"
	want, err := os.ReadFile(filepath.Join("testdata", "researchctl.d.ts.golden"))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if got != string(want) {
		t.Fatalf("dts mismatch\nwant:\n%s\ngot:\n%s", want, got)
	}
	if len(declaration.Functions) == 0 || declaration.Functions[0].Name != "project" || len(declaration.Functions[0].Params) != 2 || declaration.Functions[0].Params[0].Name != "id" {
		t.Fatalf("project DTS must require id and name: %#v", declaration.Functions)
	}
}
