package researchctl_test

import (
	"context"
	"path/filepath"
	"testing"

	noderequire "github.com/dop251/goja_nodejs/require"
	"github.com/go-go-golems/glazed/pkg/cmds/runner"
	"github.com/go-go-golems/go-go-goja/pkg/engine"
	"github.com/go-go-golems/go-go-goja/pkg/jsverbs"
	_ "github.com/go-go-golems/researchctl/pkg/gojamodules/researchctl"
)

func jsverbsDir(t *testing.T) string {
	t.Helper()
	return filepath.Join("..", "..", "..", "examples", "jsverbs")
}

func TestResearchctlJsverbsScan(t *testing.T) {
	registry, err := jsverbs.ScanDir(jsverbsDir(t))
	if err != nil {
		t.Fatalf("scan jsverbs: %v", err)
	}
	for _, key := range []string{"research build-minimal-project", "research validate-fixture-project", "research render-status-summary"} {
		if _, ok := registry.Verb(key); !ok {
			t.Fatalf("missing jsverb %q", key)
		}
	}
}

func TestResearchctlJsverbInvokeThroughGoja(t *testing.T) {
	registry, err := jsverbs.ScanDir(jsverbsDir(t))
	if err != nil {
		t.Fatalf("scan jsverbs: %v", err)
	}
	registry.ModuleMiddleware = engine.MiddlewareOnly("researchctl")
	verb, ok := registry.Verb("research validate-fixture-project")
	if !ok {
		t.Fatalf("missing validate fixture verb")
	}
	factory, err := engine.NewRuntimeFactoryBuilder().
		WithRequireOptions(noderequire.WithLoader(registry.RequireLoader())).
		UseModuleMiddleware(engine.MiddlewareOnly("researchctl")).
		Build()
	if err != nil {
		t.Fatalf("runtime factory: %v", err)
	}
	rt, err := factory.NewRuntime(engine.WithStartupContext(context.Background()), engine.WithLifetimeContext(context.Background()))
	if err != nil {
		t.Fatalf("runtime: %v", err)
	}
	defer func() { _ = rt.Close(context.Background()) }()
	cmd, err := registry.CommandForVerb(verb)
	if err != nil {
		t.Fatalf("command: %v", err)
	}
	parsed, err := runner.ParseCommandValues(cmd)
	if err != nil {
		t.Fatalf("parse values: %v", err)
	}
	result, err := registry.InvokeInRuntime(context.Background(), rt, verb, parsed)
	if err != nil {
		t.Fatalf("invoke: %v", err)
	}
	m, ok := result.(map[string]any)
	if !ok {
		t.Fatalf("expected map result, got %#v", result)
	}
	if m["ok"] != true || m["issueCount"] != int64(0) && m["issueCount"] != 0 {
		t.Fatalf("unexpected result: %#v", m)
	}
}
