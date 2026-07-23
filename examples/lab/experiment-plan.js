const research = require("researchctl");

function echoSpecification(label) {
  return {
    canonicalIdentity: {
      schemaVersion: "researchctl-execution-spec/v1",
      identityScheme: "researchctl-execution-identity/v1",
      domain: "fixture",
      domainSchemaVersion: "fixture/v1",
      inputs: [],
      domainConfig: { operation: "echo", label },
      requestedMeasures: [
        { name: "echo.count", valueKind: "number", unit: "items", required: true }
      ],
      factors: {}
    },
    displayName: `echo ${label}`,
    provenance: { authoring: "examples/lab/experiment-plan.js" },
    labels: { fixture: "experiment-plan" }
  };
}

module.exports = research.experimentPlan("echo-matrix", plan => plan
  .experiment("EXP-ECHO-PLAN")
  .case("short", value => value
    .specification(echoSpecification("short"))
    .factors({ delayClass: "short" })
    .replicates(3))
  .case("long", value => value
    .specification(echoSpecification("long"))
    .factors({ delayClass: "long" })
    .replicates(3))
  .ordering({ strategy: "randomized", seed: 42 })
  .execution({ maxConcurrent: 2, failFast: false })
);
