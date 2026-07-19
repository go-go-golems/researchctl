const fs = require('fs');
const path = require('path');

function read(name) { return fs.readFileSync(path.join(__dirname, name), 'utf8'); }

const CORE = read('builders.js') + '\n\n' + read('engine.js');

function loadProject(scriptFile) {
  const moduleObj = { exports: {} };
  const fn = new Function('module', 'console', CORE + '\n\n' + read(scriptFile));
  fn(moduleObj, console);
  const exported = moduleObj.exports;
  if (exported && typeof exported.toSpec === 'function') return exported.toSpec();
  if (exported && exported.kind === 'ResearchProject') return exported;
  throw new Error('module.exports did not produce a builder or spec');
}

// need direct access to engine functions for assertions -- re-eval CORE into this scope
const vm = require('vm');
const sandbox = {};
vm.createContext(sandbox);
vm.runInContext(CORE, sandbox);

let failures = 0;
function assert(cond, msg) {
  if (!cond) { failures++; console.log('  [ASSERT FAIL] ' + msg); }
  else console.log('  [ok] ' + msg);
}

console.log('=== fullchain ===');
{
  const spec = loadProject('project-fullchain.js');
  const v = sandbox.validateProject(spec);
  assert(v.ok === true, 'fullchain validates clean');
  assert(v.steps.length === 8, 'validate runs 8 structural steps, got ' + v.steps.length);

  const cd = sandbox.checkDone(spec, 'EXP-001');
  assert(cd.ok === false, 'EXP-001 check-done FAILS (no owner) -- matches prediction');
  const ownerRule = cd.ruleResults.find(r => r.name === 'owner assigned');
  assert(ownerRule && ownerRule.ok === false, 'owner assigned rule is the failing one');

  const status = sandbox.computeStatus(spec);
  assert(status.openThreads.length === 2, 'status flags 2 open threads, got ' + status.openThreads.length);

  const plan = sandbox.buildApplyPlan(spec);
  assert(plan.files.some(f => f.path === 'research/project.yaml'), 'apply plan includes project.yaml');
  assert(plan.files.some(f => f.path.includes('DEC-001')), 'apply plan includes the decision file');

  const rpt = sandbox.renderReport(spec, 'RPT-001');
  assert(rpt.found === true, 'RPT-001 renders');
  assert(rpt.markdown.includes('GOAL-001'), 'rendered report mentions GOAL-001');
  assert(rpt.markdown.includes('EXP-001'), 'rendered report mentions EXP-001');

  const rptMissing = sandbox.renderReport(spec, 'RPT-404');
  assert(rptMissing.found === false, 'rendering a nonexistent report id fails cleanly');
}

console.log('=== broken ===');
{
  const spec = loadProject('project-broken.js');
  const v = sandbox.validateProject(spec);
  assert(v.ok === false, 'broken project fails validation');
  const dup = v.issues.find(i => i.code === 'duplicate-id');
  const missingRef = v.issues.find(i => i.code === 'missing-reference');
  assert(!!dup, 'duplicate-id issue present');
  assert(!!missingRef && missingRef.message.includes('EXP-404'), 'missing-reference issue mentions EXP-404');
  assert(v.issues.filter(i => i.severity === 'error').length === 2, 'exactly 2 error-level issues, got ' + v.issues.filter(i => i.severity === 'error').length);

  const cd = sandbox.checkDone(spec, 'H-001');
  assert(cd.structuralOk === false, 'check-done short-circuits on structural failure');
  assert(cd.steps.filter(s => s.phase === 'review' && s.skipped).length === 7, 'all 7 review steps marked skipped');
}

console.log('=== checkdone before/after ===');
{
  const before = loadProject('project-checkdone-before.js');
  const vBefore = sandbox.validateProject(before);
  assert(vBefore.ok === true, 'before-state is structurally valid (just sparse, not broken)');

  const cdBefore = sandbox.checkDone(before, 'EXP-002');
  assert(cdBefore.ok === false, 'before-state check-done fails');
  const failingNames = cdBefore.ruleResults.filter(r => !r.ok).map(r => r.name);
  assert(failingNames.length === 6, 'exactly 6 of 7 rules fail before, got ' + failingNames.length + ': ' + failingNames.join(' | '));
  const artifactsRule = cdBefore.ruleResults.find(r => r.name === 'required artifacts satisfied');
  assert(artifactsRule && artifactsRule.ok === true, 'required-artifacts rule passes even before (declared, not produced)');

  const after = loadProject('project-checkdone-after.js');
  const cdAfter = sandbox.checkDone(after, 'EXP-002');
  assert(cdAfter.ok === true, 'after-state check-done passes');
  assert(cdAfter.ruleResults.every(r => r.ok), 'all 7 rules pass after');
}

console.log('');
if (failures > 0) {
  console.log(failures + ' FAILURE(S)');
  process.exit(1);
} else {
  console.log('ALL ASSERTIONS PASSED');
}
