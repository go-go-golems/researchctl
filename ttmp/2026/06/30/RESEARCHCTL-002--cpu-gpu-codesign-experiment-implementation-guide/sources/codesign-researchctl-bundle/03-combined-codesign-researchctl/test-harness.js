const fs = require('fs');
const path = require('path');
function read(n) { return fs.readFileSync(path.join(__dirname, n), 'utf8'); }

const KERNEL = read('codesign-kernel.js') + '\n\n' + read('researchctl-builders.js') + '\n\n' + read('bridge.js');
const ENGINE = read('researchctl-engine.js');

const vm = require('vm');
const engineSandbox = {};
vm.createContext(engineSandbox);
vm.runInContext(ENGINE, engineSandbox);

function buildProject(scriptFile) {
  const moduleObj = { exports: {} };
  const fn = new Function('module', 'console', KERNEL + '\n\n' + read(scriptFile));
  fn(moduleObj, console);
  const exported = moduleObj.exports;
  if (exported && typeof exported.toSpec === 'function') return exported.toSpec();
  if (exported && exported.kind === 'ResearchProject') return exported;
  throw new Error('module.exports did not produce a builder or spec, got: ' + JSON.stringify(exported));
}

let failures = 0;
function assert(cond, msg) {
  if (!cond) { failures++; console.log('  [ASSERT FAIL] ' + msg); }
  else console.log('  [ok] ' + msg);
}

console.log('=== TIER 1: smoke ===');
{
  const spec = buildProject('tier1-smoke.js');
  console.log('  experiment status:', spec.experiments[0].status);
  console.log('  experiment success text:', spec.experiments[0].success);
  const v = engineSandbox.validateProject(spec);
  assert(v.ok === true, 'tier1 validates clean');

  const cd = engineSandbox.checkDone(spec, 'EXP-SMOKE-001');
  assert(cd.ok === false, 'tier1 check-done correctly FAILS -- no hypothesis attached, this is plumbing not science');
  const hypRule = cd.ruleResults.find(r => r.name === 'linked hypothesis or exploratory tag');
  assert(hypRule && hypRule.ok === false, 'specifically the hypothesis-link rule is what fails');
}

console.log('=== TIER 2: program (3 sim-backed experiments, 1 decision) ===');
{
  const spec = buildProject('tier2-program.js');
  assert(spec.experiments.length === 3, 'tier2 has 3 experiments, got ' + spec.experiments.length);
  assert(spec.evidence.length === 3, 'tier2 has 3 evidence items, got ' + spec.evidence.length);
  spec.experiments.forEach(e => console.log('  ' + e.id + ': ' + e.success));

  const v = engineSandbox.validateProject(spec);
  assert(v.ok === true, 'tier2 validates clean');

  const idx = engineSandbox.buildIndex(spec);
  ['EXP-001', 'EXP-002', 'EXP-003'].forEach(id => {
    const cd = engineSandbox.checkDone(spec, id);
    assert(cd.ok === true, id + ' check-done passes (owner+metric+success+evidence+decision all present)');
  });

  const dec = spec.decisions[0];
  assert(dec.basedOn.length === 3, 'decision is based on all 3 evidence items');
  assert(!!dec.reversalCondition, 'decision has a reversal condition this time (fixes the earlier open-thread flag)');
}

console.log('=== TIER 3: hardware ladder (5 tiers, loop-generated) ===');
{
  const spec = buildProject('tier3-ladder.js');
  assert(spec.experiments.length === 5, 'ladder has 5 experiments, got ' + spec.experiments.length);
  assert(spec.hypotheses[0].testedBy.length === 5, 'hypothesis testedBy has all 5 ids, got ' + spec.hypotheses[0].testedBy.length);
  assert(spec.decisions[0].basedOn.length === 5, 'decision based on all 5 evidence items');

  const v = engineSandbox.validateProject(spec);
  assert(v.ok === true, 'ladder validates clean -- no dangling refs despite the loop-generated ids');
  if (!v.ok) console.log('  issues:', JSON.stringify(v.issues, null, 2));

  spec.experiments.forEach(e => {
    const cd = engineSandbox.checkDone(spec, e.id);
    assert(cd.ok === true, e.id + ' check-done passes');
  });

  const status = engineSandbox.computeStatus(spec);
  console.log('  open threads:', JSON.stringify(status.openThreads));
}

console.log('');
if (failures > 0) { console.log(failures + ' FAILURE(S)'); process.exit(1); }
else console.log('ALL ASSERTIONS PASSED');
