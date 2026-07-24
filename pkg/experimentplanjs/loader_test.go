package experimentplanjs

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadPureJavaScriptPlan(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plan.js")
	source := `
const research = require("researchctl");
const specification = {
  canonicalIdentity: {
    schemaVersion: "researchctl-execution-spec/v1",
    identityScheme: "researchctl-execution-identity/v1",
    domain: "fixture",
    domainSchemaVersion: "fixture/v1",
    inputs: [],
    domainConfig: {operation: "echo"},
    requestedMeasures: [],
    factors: {}
  },
  displayName: "fixture"
};
module.exports = research.experimentPlan("loader-plan", plan => plan
  .experiment("EXP-1")
  .case("echo", value => value.specification(specification).factors({message: "hello"}).replicates(3))
  .ordering({strategy: "declared"})
  .execution({maxConcurrent: 2, failFast: false})
);
`
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	plan, err := Load(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if plan.ID != "loader-plan" || plan.ExperimentID != "EXP-1" || len(plan.Cases) != 1 || plan.Cases[0].Replicates != 3 {
		t.Fatalf("unexpected plan: %+v", plan)
	}
}

func TestLoadRejectsProcessAndFileGlobals(t *testing.T) {
	path := filepath.Join(t.TempDir(), "impure.js")
	if err := os.WriteFile(path, []byte(`module.exports = process.env;`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(context.Background(), path); err == nil {
		t.Fatal("expected process global to be unavailable")
	}
}
