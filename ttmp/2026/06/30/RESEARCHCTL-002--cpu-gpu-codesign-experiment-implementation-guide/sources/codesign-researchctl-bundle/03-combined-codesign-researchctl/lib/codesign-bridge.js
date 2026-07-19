const fs = require('fs');
const path = require('path');

function runExperimentSim(codesignApp) {
  const result = codesignApp.run();
  const metricIds = result.metrics.map(m => m.id);
  return {
    runResult: result,
    hasMetric: (id) => metricIds.includes(id),
    metricValue: (id) => (result.metrics.find(m => m.id === id) || {}).value,
    summary: () => result.metrics.map(m => `${m.id}=${JSON.stringify(m.value)}`).join(", ")
  };
}

// Persist just what a researchctl project script needs later -- not the full
// event stream, just metrics + a manifest a human (or check-done) can read.
function writeRunManifest(filePath, run) {
  fs.mkdirSync(path.dirname(filePath), { recursive: true });
  fs.writeFileSync(filePath, JSON.stringify({
    runId: run.runResult.runId,
    eventCount: run.runResult.events.length,
    metrics: run.runResult.metrics
  }, null, 2));
}

function readRunManifest(filePath) {
  if (!fs.existsSync(filePath)) return null;
  return JSON.parse(fs.readFileSync(filePath, 'utf8'));
}

module.exports = { runExperimentSim, writeRunManifest, readRunManifest };
