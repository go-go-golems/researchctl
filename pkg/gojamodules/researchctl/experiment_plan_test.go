package researchctl

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/dop251/goja"
	"github.com/go-go-golems/go-go-goja/pkg/engine"
	"github.com/go-go-golems/researchctl/pkg/experimentplan"
)

func TestExperimentPlanBuilderIsPureAndCanonical(t *testing.T) {
	ctx := context.Background()
	factory, err := engine.NewRuntimeFactoryBuilder().UseModuleMiddleware(engine.MiddlewareOnly("researchctl")).Build()
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := factory.NewRuntime(engine.WithStartupContext(ctx), engine.WithLifetimeContext(ctx))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close(context.Background()) }()
	result, err := runtime.Owner.Call(ctx, "experiment-plan-test", func(_ context.Context, vm *goja.Runtime) (any, error) {
		value, runErr := vm.RunString(`
const research = require("researchctl");
const identity = (delay) => ({
  identityScheme: "researchctl-execution-identity/v1",
  canonicalIdentity: {
    schemaVersion: "researchctl-execution-spec/v1",
    identityScheme: "researchctl-execution-identity/v1",
    domain: "fixture",
    domainSchemaVersion: "fixture/v1",
    inputs: [],
    domainConfig: { operation: "sleep", delayMs: delay },
    requestedMeasures: [],
    factors: {}
  },
  displayName: "sleep " + delay
});
research.experimentPlan("js-plan", plan => plan
  .experiment("EXP-1")
  .case("short", value => value.specification(identity(10)).factors({delayMs: 10}).replicates(2))
  .case("long", value => value.specification(identity(20)).factors({delayMs: 20}).replicates(2))
  .ordering({strategy: "randomized", seed: 42})
  .execution({maxConcurrent: 2, failFast: false})
).toSpec();`)
		if runErr != nil {
			return nil, runErr
		}
		return value.Export(), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := experimentplan.DecodeBytes(payload)
	if err != nil {
		t.Fatalf("decode %T: %v", result, err)
	}
	if plan.ID != "js-plan" || len(plan.Cases) != 2 || plan.Cases[0].Replicates != 2 {
		t.Fatalf("unexpected plan: %+v", plan)
	}
	if _, _, err := experimentplan.Canonical(*plan); err != nil {
		t.Fatalf("canonicalize: %v", err)
	}
}

func TestExperimentPlanBuilderPreservesSpecificationFactorsWhenOmitted(t *testing.T) {
	ctx := context.Background()
	factory, err := engine.NewRuntimeFactoryBuilder().UseModuleMiddleware(engine.MiddlewareOnly("researchctl")).Build()
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := factory.NewRuntime(engine.WithStartupContext(ctx), engine.WithLifetimeContext(ctx))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close(context.Background()) }()
	result, err := runtime.Owner.Call(ctx, "experiment-plan-factors-test", func(_ context.Context, vm *goja.Runtime) (any, error) {
		value, runErr := vm.RunString(`
const research = require("researchctl");
const specification = {
  identityScheme: "researchctl-execution-identity/v1",
  canonicalIdentity: {
    schemaVersion: "researchctl-execution-spec/v1",
    identityScheme: "researchctl-execution-identity/v1",
    domain: "fixture",
    domainSchemaVersion: "fixture/v1",
    inputs: [],
    domainConfig: {operation: "echo"},
    requestedMeasures: [],
    factors: {model: "primary", topK: 10}
  },
  displayName: "factored specification"
};
research.experimentPlan("preserve-factors", plan => plan
  .experiment("EXP-1")
  .case("factored", value => value.specification(specification))
).toSpec();`)
		if runErr != nil {
			return nil, runErr
		}
		return value.Export(), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := experimentplan.DecodeBytes(payload)
	if err != nil {
		t.Fatal(err)
	}
	got := string(plan.Cases[0].Factors)
	if got != `{"model":"primary","topK":10}` {
		t.Fatalf("specification factors were not preserved: %s", got)
	}
}

func TestExperimentPlanBuilderRejectsExplicitZeroConcurrency(t *testing.T) {
	ctx := context.Background()
	factory, err := engine.NewRuntimeFactoryBuilder().UseModuleMiddleware(engine.MiddlewareOnly("researchctl")).Build()
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := factory.NewRuntime(engine.WithStartupContext(ctx), engine.WithLifetimeContext(ctx))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close(context.Background()) }()
	_, err = runtime.Owner.Call(ctx, "experiment-plan-zero-concurrency-test", func(_ context.Context, vm *goja.Runtime) (any, error) {
		_, runErr := vm.RunString(`require("researchctl").experimentPlan("invalid", p => p.execution({maxConcurrent: 0})).toSpec()`)
		return nil, runErr
	})
	if err == nil || !strings.Contains(err.Error(), "EXPERIMENT_PLAN_CONCURRENCY") {
		t.Fatalf("expected explicit zero concurrency error, got %v", err)
	}
}

func TestExperimentPlanBuilderRejectsUnknownPolicyFields(t *testing.T) {
	ctx := context.Background()
	factory, err := engine.NewRuntimeFactoryBuilder().UseModuleMiddleware(engine.MiddlewareOnly("researchctl")).Build()
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := factory.NewRuntime(engine.WithStartupContext(ctx), engine.WithLifetimeContext(ctx))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close(context.Background()) }()
	_, err = runtime.Owner.Call(ctx, "experiment-plan-strict-test", func(_ context.Context, vm *goja.Runtime) (any, error) {
		_, runErr := vm.RunString(`require("researchctl").experimentPlan("strict", p => p.ordering({strategy: "declared", typo: true}))`)
		return nil, runErr
	})
	if err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("expected strict policy error, got %v", err)
	}
}
