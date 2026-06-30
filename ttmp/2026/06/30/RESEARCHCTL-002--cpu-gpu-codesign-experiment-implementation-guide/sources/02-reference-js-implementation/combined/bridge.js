// Overrides the single-module require() from researchctl-builders.js (last
// function declaration in a scope wins). This is the hand-merged equivalent of
// composing two RuntimeModuleRegistrars in go-go-goja's NewRuntimeFactoryBuilder.
function require(name) {
  if (name === 'researchctl') {
    return { project: function (n) { return new ProjectBuilder(n); } };
  }
  if (name === '@codesign/core') {
    return {
      createResearch: createResearch,
      simpleSimPlugin: simpleSimPlugin,
      defaultMetricsPlugin: defaultMetricsPlugin,
      bandwidthAwareDevicePlugin: bandwidthAwareDevicePlugin,
      roundRobinPolicyPlugin: roundRobinPolicyPlugin,
      preferAcceleratorUnlessSmallPlugin: preferAcceleratorUnlessSmallPlugin
    };
  }
  throw new Error('Unknown module: "' + name + '". Only "researchctl" and "@codesign/core" are available in this sandbox.');
}

// bridge.js -- glue code that lives alongside project scripts, not inside either
// core. Runs a codesign-core experiment and turns the RunResult into the pieces
// a researchctl Experiment/Evidence pair needs.
function runExperimentSim(codesignApp) {
  var result = codesignApp.run();
  var metricIds = result.metrics.map(function (m) { return m.id; });
  return {
    runResult: result,
    hasMetric: function (id) { return metricIds.indexOf(id) !== -1; },
    metricValue: function (id) {
      var m = result.metrics.filter(function (m) { return m.id === id; })[0];
      return m ? m.value : undefined;
    },
    summary: function () {
      return result.metrics.map(function (m) { return m.id + '=' + JSON.stringify(m.value); }).join(', ');
    }
  };
}
