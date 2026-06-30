// Stand-in for what require("researchctl") + the Go core behind it would resolve
// to. Loads the same builders+engine validated in the researchctl-bench IDE.
const fs = require('fs');
const path = require('path');
function read(p) { return fs.readFileSync(path.join(__dirname, '..', p), 'utf8'); }

const src = read('researchctl-builders.js') + '\n\n' + read('researchctl-engine.js');
const factory = new Function(src + '\nreturn { ProjectBuilder, validateProject, checkDone, computeStatus, buildApplyPlan, renderReport, buildIndex };');
const built = factory();

module.exports = {
  project: function (name) { return new built.ProjectBuilder(name); },
  validate: function (spec) { return built.validateProject(spec); },
  checkDone: function (spec, id) { return built.checkDone(spec, id); },
  status: function (spec) { return built.computeStatus(spec); },
  applyPlan: function (spec) { return built.buildApplyPlan(spec); },
  render: function (spec, id) { return built.renderReport(spec, id); }
};
