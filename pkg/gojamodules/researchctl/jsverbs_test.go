package researchctl_test

import (
	"context"
	"path/filepath"
	"testing"

	noderequire "github.com/dop251/goja_nodejs/require"
	"github.com/go-go-golems/glazed/pkg/cmds/runner"
	"github.com/go-go-golems/go-go-goja/pkg/engine"
	"github.com/go-go-golems/go-go-goja/pkg/jsverbs"
	_ "github.com/go-go-golems/researchctl/pkg/gojamodules/codesign"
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
	for _, key := range []string{
		"research build-minimal-project",
		"research validate-fixture-project",
		"research render-status-summary",
		"research build-fragmented-project",
		"research build-lifecycle-project",
		"research build-report-and-rules-project",
		"research validate-broken-project",
		"research wrap-plain-spec-with-from-spec",
		"research summarize-research-api-surface",
		"codesign build-run-spec",
		"codesign validate-run-spec",
		"codesign run-canonical",
		"codesign summarize-canonical",
		"codesign build-workload-variants",
		"codesign expand-speed-sweep",
		"codesign run-speed-sweep",
		"codesign compare-speed-sweep",
		"codesign device-family-run",
		"codesign callback-run",
		"codesign build-manifest-only",
		"codesign write-canonical-artifacts",
		"codesign summarize-codesign-api-surface",
	} {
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
	registry.ModuleMiddleware = engine.MiddlewareOnly("researchctl", "codesign")
	factory, err := engine.NewRuntimeFactoryBuilder().
		WithRequireOptions(noderequire.WithLoader(registry.RequireLoader())).
		UseModuleMiddleware(engine.MiddlewareOnly("researchctl", "codesign")).
		Build()
	if err != nil {
		t.Fatalf("runtime factory: %v", err)
	}
	rt, err := factory.NewRuntime(engine.WithStartupContext(context.Background()), engine.WithLifetimeContext(context.Background()))
	if err != nil {
		t.Fatalf("runtime: %v", err)
	}
	defer func() { _ = rt.Close(context.Background()) }()

	invoke := func(key string) map[string]any {
		t.Helper()
		verb, ok := registry.Verb(key)
		if !ok {
			t.Fatalf("missing jsverb %q", key)
		}
		cmd, err := registry.CommandForVerb(verb)
		if err != nil {
			t.Fatalf("command %s: %v", key, err)
		}
		parsed, err := runner.ParseCommandValues(cmd)
		if err != nil {
			t.Fatalf("parse values %s: %v", key, err)
		}
		result, err := registry.InvokeInRuntime(context.Background(), rt, verb, parsed)
		if err != nil {
			t.Fatalf("invoke %s: %v", key, err)
		}
		m, ok := result.(map[string]any)
		if !ok {
			t.Fatalf("%s: expected map result, got %#v", key, result)
		}
		return m
	}

	valid := invoke("research validate-fixture-project")
	if valid["ok"] != true || valid["issueCount"] != int64(0) && valid["issueCount"] != 0 {
		t.Fatalf("unexpected research validation result: %#v", valid)
	}
	broken := invoke("research validate-broken-project")
	if broken["ok"] == true || numeric(broken["issueCount"]) == 0 {
		t.Fatalf("expected broken project issues, got %#v", broken)
	}
	run := invoke("codesign run-canonical")
	if numeric(run["eventCount"]) != 502 || numeric(run["latencyP95"]) != 115100 {
		t.Fatalf("unexpected canonical run result: %#v", run)
	}
	sweep := invoke("codesign expand-speed-sweep")
	if numeric(sweep["caseCount"]) != 6 {
		t.Fatalf("unexpected sweep expansion: %#v", sweep)
	}
	callback := invoke("codesign callback-run")
	if numeric(callback["jsTasks"]) != 2 || numeric(callback["completedRequests"]) != 2 {
		t.Fatalf("unexpected callback result: %#v", callback)
	}
	summary := invoke("codesign summarize-codesign-api-surface")
	if numeric(summary["workloadVariants"]) != 6 || numeric(summary["sweepCases"]) != 6 {
		t.Fatalf("unexpected API surface summary: %#v", summary)
	}
}

func numeric(v any) int64 {
	switch n := v.(type) {
	case int:
		return int64(n)
	case int64:
		return n
	case int32:
		return int64(n)
	case float64:
		return int64(n)
	case float32:
		return int64(n)
	default:
		return 0
	}
}
